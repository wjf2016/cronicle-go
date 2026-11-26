package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"cronicle-go/internal/model"
	"cronicle-go/internal/monitor"
	"cronicle-go/internal/notify"
	"cronicle-go/internal/plugin"
)

func (e *Engine) startJobExecution(job *model.Job) {
	if job.Detached {
		e.launchDetachedJob(job)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	if job.Timeout > 0 {
		var timeoutCancel context.CancelFunc
		ctx, timeoutCancel = context.WithTimeout(ctx, time.Duration(job.Timeout)*time.Second)
		defer timeoutCancel()
	}

	e.mu.Lock()
	e.jobCancels[job.ID] = cancel
	e.mu.Unlock()

	defer func() {
		cancel()
		e.mu.Lock()
		delete(e.jobCancels, job.ID)
		e.mu.Unlock()
	}()

	lw, err := plugin.NewLogWriter(job.LogFile, func(chunk string) {
		e.mu.RLock()
		ws := e.ws
		e.mu.RUnlock()
		if ws != nil {
			ws.BroadcastJobLog(job.ID, chunk)
		}
	})
	if err != nil {
		job.Code = 1
		job.Description = fmt.Sprintf("Failed to open job log file: %v", err)
		e.finishJob(job)
		return
	}

	header := fmt.Sprintf("# Job ID: %s\n# Event Title: %s\n# Hostname: %s\n# Started: %s\n\n",
		job.ID, job.EventTitle, job.Hostname, time.Now().Format("2006-01-02 15:04:05 MST"))
	lw.WriteString(header)

	// 写入临时作业元文件（用于异常崩溃恢复检测）
	jobMetaPath := strings.TrimSuffix(job.LogFile, ".log") + ".json"
	if metaBytes, merr := json.Marshal(job); merr == nil {
		_ = os.WriteFile(jobMetaPath, metaBytes, 0644)
	}

	code, desc := plugin.ExecuteJob(ctx, job, e.cfg.JobEnv, lw, plugin.RunCallbacks{
		OnPID: func(pid int) {
			e.mu.Lock()
			job.PID = pid
			e.mu.Unlock()
			if metaBytes, merr := json.Marshal(job); merr == nil {
				_ = os.WriteFile(jobMetaPath, metaBytes, 0644)
			}
		},
		OnUpdate: func(msg plugin.UpdateMessage) {
			e.applyPluginUpdate(job, msg)
		},
	})

	if ctx.Err() == context.DeadlineExceeded && job.AbortReason == "" {
		job.AbortReason = fmt.Sprintf("Exceeded timeout of %d seconds", job.Timeout)
		if job.PID > 0 {
			_ = monitor.KillProcessTree(job.PID, e.cfg.ChildKillTimeout)
		}
	}

	lw.Close()
	_ = os.Remove(jobMetaPath)

	e.mu.Lock()
	if job.AbortReason != "" {
		job.Code = 1
		job.Description = "Job Aborted: " + job.AbortReason
		job.Retries = 0
	} else {
		job.Code = code
		job.Description = desc
	}
	e.mu.Unlock()

	e.finishJob(job)
}

func (e *Engine) applyPluginUpdate(job *model.Job, msg plugin.UpdateMessage) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if msg.Progress != nil {
		job.Progress = *msg.Progress
	}
	if msg.Perf != nil {
		job.Perf = msg.Perf
	}
	if msg.Table != nil {
		job.Table = msg.Table
	}
	if msg.HTML != nil {
		job.HTML = msg.HTML
	}
	if msg.Chain != "" {
		job.Chain = msg.Chain
	}
	if msg.ChainError != "" {
		job.ChainError = msg.ChainError
	}
	if msg.ChainData != nil {
		job.ChainData = msg.ChainData
	}
	if msg.ChainParams != nil {
		job.ChainParams = msg.ChainParams
	}
	if msg.NotifySuccess != "" {
		job.NotifySuccess = msg.NotifySuccess
	}
	if msg.NotifyFail != "" {
		job.NotifyFail = msg.NotifyFail
	}
	if msg.Label != "" {
		job.Label = msg.Label
	}
}

func (e *Engine) finishJob(job *model.Job) {
	e.mu.Lock()
	if _, exists := e.activeJobs[job.ID]; !exists {
		e.mu.Unlock()
		return
	}

	// 自动重试判断
	if job.Code != 0 && job.Retries > 0 && job.AbortReason == "" && !e.shuttingDown {
		job.Retries--
		delay := job.RetryDelay
		delete(e.activeJobs, job.ID)

		// 追加重试记录到日志文件
		if f, err := os.OpenFile(job.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
			_, _ = fmt.Fprintf(f, "\n# Job failed with error %d: %s\n# %d retries remain (delay %ds)\n\n",
				job.Code, job.Description, job.Retries+1, delay)
			_ = f.Close()
		}

		// 重置运行时状态以便下一轮重试
		job.PID = 0
		job.Code = 0
		job.Description = ""
		job.Progress = 0
		job.Perf = nil
		job.CPU = model.ResourceMetric{}
		job.Mem = model.ResourceMetric{}

		if delay > 0 {
			job.Pending = true
			job.When = time.Now().Unix() + int64(delay)
			e.pendingJobs[job.ID] = job
			e.mu.Unlock()
			return
		}
		e.activeJobs[job.ID] = job
		e.mu.Unlock()
		go e.startJobExecution(job)
		return
	}

	if job.Code != 0 && strings.TrimSpace(job.Description) == "" {
		job.Description = "Unknown Error (no description provided)"
	}

	job.Complete = true
	job.TimeEnd = float64(time.Now().UnixMilli()) / 1000.0
	job.Elapsed = maxFloat(0, job.TimeEnd-job.TimeStart)

	// 写入日志尾标
	if f, err := os.OpenFile(job.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
		ts := time.Now().Format("2006-01-02 15:04:05 MST")
		if job.Code != 0 {
			_, _ = fmt.Fprintf(f, "\n# Job failed at %s.\n# Error %d: %s\n# End of log.\n", ts, job.Code, strings.TrimSpace(job.Description))
		} else {
			_, _ = fmt.Fprintf(f, "\n# Job completed successfully at %s.\n", ts)
			if job.Description != "" {
				_, _ = fmt.Fprintf(f, "# Description: %s\n", strings.TrimSpace(job.Description))
			}
			_, _ = fmt.Fprint(f, "# End of log.\n")
		}
		_ = f.Close()
	}

	if st, err := os.Stat(job.LogFile); err == nil {
		job.LogFileSize = st.Size()
	}

	// 从活动列表移除并更新统计
	delete(e.activeJobs, job.ID)
	if e.state.FlaggedJobs != nil {
		delete(e.state.FlaggedJobs, job.ID)
	}
	e.state.JobCodes[job.Event] = job.Code
	e.state.Stats.JobsCompleted++
	e.state.Stats.TotalElapsed += job.Elapsed
	e.state.Stats.TotalLogSize += job.LogFileSize
	if job.Code != 0 {
		e.state.Stats.JobsFailed++
	}
	stateSnapshot := e.copyStateLocked()
	ws := e.ws
	e.mu.Unlock()

	_ = e.store.SaveJob(job)
	_ = e.store.SaveSchedulerState(&stateSnapshot)

	if job.Code != 0 {
		_ = e.store.AddActivity(&model.Activity{
			Action:      "job_failed",
			Description: fmt.Sprintf("Job #%s (%s) failed: %s", job.ID, job.EventTitle, job.Description),
			Data: map[string]any{
				"id":          job.ID,
				"event":       job.Event,
				"event_title": job.EventTitle,
				"code":        job.Code,
				"description": job.Description,
			},
		})
	}

	if ws != nil {
		ws.BroadcastEvent("job_complete", map[string]any{
			"job":   job,
			"state": stateSnapshot,
		})
	}

	// 邮件通知 & Webhook
	e.dispatchNotifications(job)

	// 链式反应
	if job.Code == 0 && job.Chain != "" {
		go e.chainReaction(job, job.Chain)
	} else if job.Code != 0 && job.ChainError != "" && (job.AbortReason == "" || strings.HasPrefix(job.AbortReason, "Exceeded ")) {
		go e.chainReaction(job, job.ChainError)
	}

	// 检查等待队列
	go e.CheckEventQueue(job.Event)
}

func (e *Engine) dispatchNotifications(job *model.Job) {
	if job.Code == 0 && job.NotifySuccess != "" {
		go e.sendJobEmail(job, job.NotifySuccess, fmt.Sprintf("Cronicle Job Succeeded: %s", job.EventTitle))
	} else if job.Code != 0 && job.NotifyFail != "" {
		if strings.HasPrefix(job.AbortReason, "Manually ") && !e.cfg.EmailOnManualAbort {
			// 手动中止默认不发送失败告警邮件
		} else {
			go e.sendJobEmail(job, job.NotifyFail, fmt.Sprintf("Cronicle Job Failed: %s", job.EventTitle))
		}
	}

	action := "job_complete"
	if job.Code != 0 {
		action = "job_failure"
	}
	if job.WebHook != "" || e.cfg.UniversalWebHook != "" {
		go func() {
			_ = notify.FireWebhook(e.cfg, action, job.WebHook, map[string]any{
				"id":          job.ID,
				"event":       job.Event,
				"event_title": job.EventTitle,
				"hostname":    job.Hostname,
				"code":        job.Code,
				"description": job.Description,
				"elapsed":     job.Elapsed,
			})
		}()
	}
}

func (e *Engine) sendJobEmail(job *model.Job, to, subject string) {
	e.mu.Lock()
	maxPerDay := e.cfg.SMTP.MaxEmailsPerDay
	if maxPerDay > 0 && e.state.Stats.EmailsSent >= int64(maxPerDay) {
		e.mu.Unlock()
		return
	}
	e.mu.Unlock()

	body := fmt.Sprintf(
		"Event: %s (%s)\nJob ID: %s\nCategory: %s\nPlugin: %s\nCode: %d\nElapsed: %.2fs\nDescription: %s\nDetails: %s/#/jobs/%s\n",
		job.EventTitle, job.Event, job.ID, job.CategoryTitle, job.PluginTitle, job.Code, job.Elapsed, job.Description, e.cfg.BaseAppURL, job.ID,
	)
	if err := notify.SendEmail(e.cfg.SMTP, to, subject, body); err != nil {
		slog.Error("failed to send email", "job", job.ID, "err", err)
		_ = e.store.AddActivity(&model.Activity{
			Action:      "error",
			Description: fmt.Sprintf("Failed to send email for job %s: %v", job.ID, err),
		})
		return
	}
	e.mu.Lock()
	e.state.Stats.EmailsSent++
	e.mu.Unlock()
}

func (e *Engine) chainReaction(oldJob *model.Job, targetEventID string) {
	ev, err := e.store.GetEvent(targetEventID)
	if err != nil {
		msg := fmt.Sprintf("Failed to launch chain reaction: Event ID not found: %s", targetEventID)
		_ = e.store.AddActivity(&model.Activity{Action: "warning", Description: msg})
		return
	}
	if _, err := e.LaunchOrQueueEvent(ev, time.Now().Unix(), "Chain Reaction ("+oldJob.EventTitle+")", "", "", nil, oldJob); err != nil {
		msg := fmt.Sprintf("Failed to launch chain reaction %s: %v", ev.Title, err)
		_ = e.store.AddActivity(&model.Activity{Action: "warning", Description: msg})
	}
}

// monitorActiveJobs 每秒采样活动子进程树资源、检测超时与超限中止
func (e *Engine) monitorActiveJobs(now time.Time) {
	nowSec := float64(now.UnixMilli()) / 1000.0
	nowUnix := now.Unix()

	type abortTarget struct {
		id     string
		reason string
	}
	var toAbort []abortTarget

	e.mu.Lock()
	if e.state.FlaggedJobs == nil {
		e.state.FlaggedJobs = map[string]model.FlaggedJob{}
	}
	for id, job := range e.activeJobs {
		elapsed := nowSec - job.TimeStart
		if job.Timeout > 0 && elapsed > float64(job.Timeout) && job.AbortReason == "" {
			toAbort = append(toAbort, abortTarget{
				id:     id,
				reason: fmt.Sprintf("Exceeded timeout of %d seconds", job.Timeout),
			})
			continue
		}

		if job.PID > 0 {
			usage := monitor.SampleProcessTree(job.PID)
			// 更新 CPU
			job.CPU.Current = usage.CPUPercent
			if job.CPU.Count == 0 || usage.CPUPercent < job.CPU.Min {
				job.CPU.Min = usage.CPUPercent
			}
			if usage.CPUPercent > job.CPU.Max {
				job.CPU.Max = usage.CPUPercent
			}
			job.CPU.Total += usage.CPUPercent
			job.CPU.Count++

			// 更新 Memory
			memF := float64(usage.MemBytes)
			job.Mem.Current = memF
			if job.Mem.Count == 0 || memF < job.Mem.Min {
				job.Mem.Min = memF
			}
			if memF > job.Mem.Max {
				job.Mem.Max = memF
			}
			job.Mem.Total += memF
			job.Mem.Count++

			flag := e.state.FlaggedJobs[id]
			if job.MemoryLimit > 0 && int64(usage.MemBytes) > job.MemoryLimit {
				if flag.MemExceededSince == 0 {
					flag.MemExceededSince = nowUnix
				}
				if nowUnix-flag.MemExceededSince >= int64(job.MemorySustain) {
					toAbort = append(toAbort, abortTarget{
						id:     id,
						reason: fmt.Sprintf("Exceeded memory limit of %d bytes", job.MemoryLimit),
					})
				}
			} else {
				flag.MemExceededSince = 0
			}

			if job.CPULimit > 0 && usage.CPUPercent > float64(job.CPULimit) {
				if flag.CPUExceededSince == 0 {
					flag.CPUExceededSince = nowUnix
				}
				if nowUnix-flag.CPUExceededSince >= int64(job.CPUSustain) {
					toAbort = append(toAbort, abortTarget{
						id:     id,
						reason: fmt.Sprintf("Exceeded CPU limit of %d%%", job.CPULimit),
					})
				}
			} else {
				flag.CPUExceededSince = 0
			}
			e.state.FlaggedJobs[id] = flag
		}

		if job.LogMaxSize > 0 && job.LogFile != "" {
			if st, err := os.Stat(job.LogFile); err == nil {
				job.LogFileSize = st.Size()
				if st.Size() > job.LogMaxSize {
					toAbort = append(toAbort, abortTarget{
						id:     id,
						reason: fmt.Sprintf("Exceeded log file size limit of %d bytes", job.LogMaxSize),
					})
				}
			}
		}
	}
	e.mu.Unlock()

	for _, t := range toAbort {
		e.AbortJob(t.id, t.reason, false)
	}
}

// --- Detached 分离式作业自举执行与恢复 ---

type detachedResult struct {
	ID          string                `json:"id"`
	Code        int                   `json:"code"`
	Description string                `json:"description"`
	Perf        any                   `json:"perf,omitempty"`
	Table       *model.JobTableReport `json:"table,omitempty"`
	HTML        *model.JobHTMLReport  `json:"html,omitempty"`
	ChainData   map[string]any        `json:"chain_data,omitempty"`
	ChainParams map[string]any        `json:"chain_params,omitempty"`
	TimeEnd     float64               `json:"time_end"`
}

func (e *Engine) launchDetachedJob(job *model.Job) {
	jobMetaPath := filepath.Join(e.cfg.LogDir, "jobs", job.ID+"-detached.json")
	raw, err := json.Marshal(job)
	if err != nil {
		job.Code = 1
		job.Description = err.Error()
		e.finishJob(job)
		return
	}
	if err := os.WriteFile(jobMetaPath, raw, 0644); err != nil {
		job.Code = 1
		job.Description = err.Error()
		e.finishJob(job)
		return
	}

	exePath, err := os.Executable()
	if err != nil {
		job.Code = 1
		job.Description = err.Error()
		e.finishJob(job)
		return
	}

	cmd := exec.Command(exePath, "__runner", "--job", jobMetaPath, "--queue-dir", e.cfg.QueueDir)
	monitor.ConfigureCmdDetached(cmd)
	if err := cmd.Start(); err != nil {
		job.Code = 1
		job.Description = fmt.Sprintf("Failed to spawn detached runner: %v", err)
		_ = os.Remove(jobMetaPath)
		e.finishJob(job)
		return
	}

	e.mu.Lock()
	job.PID = cmd.Process.Pid
	e.mu.Unlock()

	if updated, merr := json.Marshal(job); merr == nil {
		_ = os.WriteFile(jobMetaPath, updated, 0644)
	}
	// 释放子进程句柄避免僵尸等待，结果通过 queue 文件回收
	go func() {
		_ = cmd.Wait()
	}()
}

// RunDetachedWorker 由 `cronicle __runner` 隐藏子命令调用，独立于主服务生命周期运行
func RunDetachedWorker(jobMetaPath, queueDir string) error {
	raw, err := os.ReadFile(jobMetaPath)
	if err != nil {
		return err
	}
	var job model.Job
	if err := json.Unmarshal(raw, &job); err != nil {
		return err
	}

	lw, err := plugin.NewLogWriter(job.LogFile, nil)
	if err != nil {
		return err
	}
	lw.WriteString(fmt.Sprintf("# Detached Job ID: %s\n# Event Title: %s\n# Started: %s\n\n",
		job.ID, job.EventTitle, time.Now().Format("2006-01-02 15:04:05 MST")))

	ctx := context.Background()
	var cancel context.CancelFunc
	if job.Timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, time.Duration(job.Timeout)*time.Second)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()

	var latest plugin.UpdateMessage
	code, desc := plugin.ExecuteJob(ctx, &job, nil, lw, plugin.RunCallbacks{
		OnUpdate: func(msg plugin.UpdateMessage) {
			if msg.Perf != nil {
				latest.Perf = msg.Perf
			}
			if msg.Table != nil {
				latest.Table = msg.Table
			}
			if msg.HTML != nil {
				latest.HTML = msg.HTML
			}
			if msg.ChainData != nil {
				latest.ChainData = msg.ChainData
			}
			if msg.ChainParams != nil {
				latest.ChainParams = msg.ChainParams
			}
		},
	})
	lw.Close()

	res := detachedResult{
		ID:          job.ID,
		Code:        code,
		Description: desc,
		Perf:        latest.Perf,
		Table:       latest.Table,
		HTML:        latest.HTML,
		ChainData:   latest.ChainData,
		ChainParams: latest.ChainParams,
		TimeEnd:     float64(time.Now().UnixMilli()) / 1000.0,
	}

	if err := os.MkdirAll(queueDir, 0755); err != nil {
		return err
	}
	tmpOut := filepath.Join(queueDir, job.ID+"-complete.json.tmp")
	finalOut := filepath.Join(queueDir, job.ID+"-complete.json")
	b, _ := json.Marshal(res)
	if err := os.WriteFile(tmpOut, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmpOut, finalOut)
}

func (e *Engine) checkDetachedCompletions() {
	matches, err := filepath.Glob(filepath.Join(e.cfg.QueueDir, "*-complete.json"))
	if err != nil || len(matches) == 0 {
		return
	}
	for _, path := range matches {
		raw, rerr := os.ReadFile(path)
		_ = os.Remove(path)
		if rerr != nil {
			continue
		}
		var res detachedResult
		if json.Unmarshal(raw, &res) != nil || res.ID == "" {
			continue
		}

		e.mu.Lock()
		job, ok := e.activeJobs[res.ID]
		e.mu.Unlock()
		if !ok {
			continue
		}

		job.Code = res.Code
		job.Description = res.Description
		job.Perf = res.Perf
		job.Table = res.Table
		job.HTML = res.HTML
		job.ChainData = res.ChainData
		job.ChainParams = res.ChainParams
		job.TimeEnd = res.TimeEnd

		_ = os.Remove(filepath.Join(e.cfg.LogDir, "jobs", job.ID+"-detached.json"))
		e.finishJob(job)
	}
}

func (e *Engine) recoverLeftoverJobs() {
	matches, err := filepath.Glob(filepath.Join(e.cfg.LogDir, "jobs", "*.json"))
	if err != nil || len(matches) == 0 {
		return
	}
	for _, metaPath := range matches {
		raw, rerr := os.ReadFile(metaPath)
		if rerr != nil {
			continue
		}
		var job model.Job
		if json.Unmarshal(raw, &job) != nil || job.ID == "" {
			_ = os.Remove(metaPath)
			continue
		}

		completeFile := filepath.Join(e.cfg.QueueDir, job.ID+"-complete.json")
		_, hasComplete := os.Stat(completeFile)

		if job.Detached && (hasComplete == nil || (job.PID > 0 && monitor.IsProcessAlive(job.PID))) {
			slog.Info("resuming detached job after restart", "job", job.ID, "pid", job.PID)
			e.mu.Lock()
			e.activeJobs[job.ID] = &job
			e.mu.Unlock()
			continue
		}

		// 非 detached 作业或已死掉的作业标记异常中止并入库
		_ = os.Remove(metaPath)
		job.Code = 1
		job.Description = fmt.Sprintf("Aborted Job: Server '%s' shut down unexpectedly.", e.hostname)
		job.Retries = 0
		e.mu.Lock()
		e.activeJobs[job.ID] = &job
		e.mu.Unlock()
		e.finishJob(&job)
	}
}
