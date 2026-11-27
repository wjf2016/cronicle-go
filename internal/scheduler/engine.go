package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"cronicle-go/internal/config"
	"cronicle-go/internal/model"
	"cronicle-go/internal/monitor"
	"cronicle-go/internal/notify"
	"cronicle-go/internal/storage"
)

// Broadcaster 定义引擎向 WebSocket 客户端广播事件的能力
type Broadcaster interface {
	BroadcastEvent(eventType string, payload any)
	BroadcastJobLog(jobID string, chunk string)
}

// Engine 是 Cronicle Go 单机版的核心调度与作业管理引擎
type Engine struct {
	cfg      *config.Config
	store    *storage.Store
	ws       Broadcaster
	hostname string
	started  int64

	mu           sync.RWMutex
	state        *model.SchedulerState
	activeJobs   map[string]*model.Job
	jobCancels   map[string]context.CancelFunc
	pendingJobs  map[string]*model.Job // 等待重试延迟的作业
	queueCounts  map[string]int
	shuttingDown bool
	ticking      bool
	lastMaintDay string

	stopCh chan struct{}
	wg     sync.WaitGroup
}

func NewEngine(cfg *config.Config, store *storage.Store, ws Broadcaster) *Engine {
	hn, err := os.Hostname()
	if err != nil || hn == "" {
		hn = "localhost"
	}
	return &Engine{
		cfg:         cfg,
		store:       store,
		ws:          ws,
		hostname:    hn,
		started:     time.Now().Unix(),
		activeJobs:  map[string]*model.Job{},
		jobCancels:  map[string]context.CancelFunc{},
		pendingJobs: map[string]*model.Job{},
		queueCounts: map[string]int{},
		stopCh:      make(chan struct{}),
	}
}

func (e *Engine) SetBroadcaster(ws Broadcaster) {
	e.mu.Lock()
	e.ws = ws
	e.mu.Unlock()
}

func (e *Engine) Hostname() string {
	return e.hostname
}

func (e *Engine) StartedAt() int64 {
	return e.started
}

// Start 初始化调度器状态、恢复 Detached 作业并启动后台调度循环
func (e *Engine) Start() error {
	if err := os.MkdirAll(filepath.Join(e.cfg.LogDir, "jobs"), 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(e.cfg.QueueDir, 0755); err != nil {
		return err
	}

	state, err := e.store.GetSchedulerState()
	if err != nil {
		return err
	}
	qCounts, err := e.store.GetEventQueueCounts()
	if err != nil {
		qCounts = map[string]int{}
	}

	nowMin := time.Now().Truncate(time.Minute).Unix()
	events, _ := e.store.ListEvents()
	for _, ev := range events {
		if !ev.CatchUp || state.Cursors[ev.ID] == 0 {
			state.Cursors[ev.ID] = nowMin
		}
	}
	today := time.Now().Format("2006-01-02")
	if state.Stats.StatsDay != today {
		state.Stats = model.DailyStats{StatsDay: today}
	}

	e.mu.Lock()
	e.state = state
	e.queueCounts = qCounts
	e.mu.Unlock()

	// 恢复重启前遗留的作业与 Detached 作业
	e.recoverLeftoverJobs()

	// 启动主循环
	e.wg.Add(1)
	go e.loop()

	return nil
}

// Shutdown 优雅停止调度器，等待非 Detached 作业结束并持久化状态
func (e *Engine) Shutdown(ctx context.Context) {
	e.mu.Lock()
	if e.shuttingDown {
		e.mu.Unlock()
		return
	}
	e.shuttingDown = true
	// 通知所有非 detached 作业取消
	for id, job := range e.activeJobs {
		if !job.Detached {
			job.AbortReason = "Server shutting down"
			if cancel, ok := e.jobCancels[id]; ok {
				cancel()
			}
		}
	}
	close(e.stopCh)
	e.mu.Unlock()

	done := make(chan struct{})
	go func() {
		e.wg.Wait()
		// 等待非 detached 活动作业清零
		for {
			e.mu.RLock()
			remaining := 0
			for _, j := range e.activeJobs {
				if !j.Detached {
					remaining++
				}
			}
			e.mu.RUnlock()
			if remaining == 0 {
				break
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(150 * time.Millisecond):
			}
		}
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
	}

	e.mu.RLock()
	st := e.copyStateLocked()
	e.mu.RUnlock()
	_ = e.store.SaveSchedulerState(&st)
}

func (e *Engine) loop() {
	defer e.wg.Done()

	grace := time.Duration(e.cfg.SchedulerStartupGrace) * time.Second
	if grace > 0 {
		select {
		case <-time.After(grace):
		case <-e.stopCh:
			return
		}
	}

	secTicker := time.NewTicker(1 * time.Second)
	defer secTicker.Stop()

	lastMinute := time.Now().Truncate(time.Minute).Unix()

	for {
		select {
		case <-e.stopCh:
			return
		case now := <-secTicker.C:
			e.onSecondTick(now)
			curMin := now.Truncate(time.Minute).Unix()
			if curMin > lastMinute {
				lastMinute = curMin
				e.onMinuteTick(now.Truncate(time.Minute))
			}
		}
	}
}

func (e *Engine) onSecondTick(now time.Time) {
	nowUnix := now.Unix()

	// 1. 跨天重置每日统计 & 触发每日维护任务
	today := now.Format("2006-01-02")
	hhmm := now.Format("15:04")
	e.mu.Lock()
	if e.state.Stats.StatsDay != today {
		e.state.Stats = model.DailyStats{StatsDay: today}
	}
	shouldMaint := e.cfg.MaintenanceTime != "" && hhmm == e.cfg.MaintenanceTime && e.lastMaintDay != today
	if shouldMaint {
		e.lastMaintDay = today
	}
	e.mu.Unlock()

	if shouldMaint {
		go func() {
			n, err := e.store.RunMaintenance(e.cfg.ListRowMax)
			if err != nil {
				slog.Error("maintenance failed", "err", err)
			} else {
				slog.Info("daily maintenance completed", "deleted_jobs", n)
			}
		}()
	}

	// 2. 处理到期的延迟重试任务
	var readyRetries []*model.Job
	e.mu.Lock()
	for id, pj := range e.pendingJobs {
		if pj.When <= nowUnix {
			pj.Pending = false
			pj.When = 0
			e.activeJobs[id] = pj
			readyRetries = append(readyRetries, pj)
			delete(e.pendingJobs, id)
		}
	}
	e.mu.Unlock()
	for _, rj := range readyRetries {
		go e.startJobExecution(rj)
	}

	// 3. 轮询 Detached 完成文件 & 采样活动作业资源（CPU/Mem/LogSize/Timeout）
	e.checkDetachedCompletions()
	e.monitorActiveJobs(now)

	// 4. 广播实时状态给前端 WebSocket
	e.broadcastSnapshot()
}

func (e *Engine) onMinuteTick(minuteTime time.Time) {
	e.SchedulerMinuteTick(minuteTime, false)
	e.CheckAllEventQueues()
}

// SchedulerMinuteTick 推进事件时间游标并拉起到期事件（catchUpOnly=true 仅补跑已启用 CatchUp 事件）
func (e *Engine) SchedulerMinuteTick(minuteTime time.Time, catchUpOnly bool) {
	e.mu.Lock()
	if e.shuttingDown || e.ticking || !e.state.Enabled {
		e.mu.Unlock()
		return
	}
	e.ticking = true
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		e.ticking = false
		st := e.copyStateLocked()
		e.mu.Unlock()
		_ = e.store.SaveSchedulerState(&st)
		e.broadcastState()
	}()

	nowMin := minuteTime.Truncate(time.Minute).Unix()
	events, err := e.store.ListEvents()
	if err != nil {
		slog.Error("failed to list events in scheduler tick", "err", err)
		return
	}

	for idx := range events {
		ev := events[idx]
		if !ev.Enabled {
			continue
		}

		e.mu.Lock()
		cursor := e.state.Cursors[ev.ID]
		if !ev.CatchUp {
			if catchUpOnly {
				e.mu.Unlock()
				continue
			}
			cursor = nowMin - 60
		} else if cursor == 0 {
			cursor = nowMin - 60
		}
		e.mu.Unlock()

		loc := loadLocationOrLocal(ev.Timezone)
		launchedInTick := false

		for cursor < nowMin {
			cursor += 60
			t := time.Unix(cursor, 0).In(loc)
			if ev.Timing != nil && MatchesTiming(ev.Timing, t) {
				jobCopy := ev
				if _, err := e.LaunchOrQueueEvent(&jobCopy, cursor, "Scheduler", "", "", nil, nil); err != nil {
					slog.Warn("scheduled event launch failed", "event", ev.ID, "title", ev.Title, "err", err)
					if !catchUpOnly && (time.Now().Unix()-cursor <= 90) && !launchedInTick {
						e.handleLaunchFailure(&ev, err.Error())
					}
					cursor -= 60
					break
				}
				launchedInTick = true
			}
		}

		e.mu.Lock()
		e.state.Cursors[ev.ID] = cursor
		e.mu.Unlock()
	}
}

func (e *Engine) handleLaunchFailure(ev *model.Event, errMsg string) {
	fullMsg := fmt.Sprintf("Failed to launch scheduled event: %s: %s", ev.Title, errMsg)
	_ = e.store.AddActivity(&model.Activity{
		Action:      "warning",
		Description: fullMsg,
		Data:        map[string]any{"event": ev.ID, "title": ev.Title},
	})
	e.mu.Lock()
	e.state.Stats.JobsFailed++
	e.mu.Unlock()

	if ev.WebHook != "" || e.cfg.UniversalWebHook != "" {
		go func() {
			_ = notify.FireWebhook(e.cfg, "job_launch_failure", ev.WebHook, map[string]any{
				"event":       ev.ID,
				"event_title": ev.Title,
				"hostname":    e.hostname,
				"code":        1,
				"description": errMsg,
			})
		}()
	}
	if ev.NotifyFail != "" {
		go func() {
			_ = notify.SendEmail(e.cfg.SMTP, ev.NotifyFail,
				"Cronicle Launch Failure: "+ev.Title,
				fmt.Sprintf("Event: %s (%s)\nError: %s\n", ev.Title, ev.ID, errMsg),
			)
		}()
	}
	if ev.ChainError != "" {
		fake := &model.Job{
			Event:      ev.ID,
			EventTitle: ev.Title,
			Code:       1,
			Description: errMsg,
		}
		go e.chainReaction(fake, ev.ChainError)
	}
}

// LaunchOrQueueEvent 尝试立即启动作业；若达到并发限制且事件允许排队则进入事件队列
func (e *Engine) LaunchOrQueueEvent(ev *model.Event, scheduledUnix int64, source, username, apiKey string, overrides map[string]any, chainCtx *model.Job) ([]string, error) {
	jobID, err := e.LaunchEvent(ev, scheduledUnix, source, username, apiKey, overrides, chainCtx)
	if err == nil {
		return []string{jobID}, nil
	}
	if ev.Queue {
		e.mu.Lock()
		curQ := e.queueCounts[ev.ID]
		if ev.QueueMax == 0 || curQ < ev.QueueMax {
			payload := map[string]any{
				"event_id":  ev.ID,
				"now":       scheduledUnix,
				"source":    source,
				"username":  username,
				"api_key":   apiKey,
				"overrides": overrides,
			}
			if chainCtx != nil {
				payload["chain_data"] = chainCtx.ChainData
				payload["chain_params"] = chainCtx.ChainParams
				payload["chain_code"] = chainCtx.Code
				payload["chain_description"] = chainCtx.Description
				payload["source_event"] = chainCtx.Event
				payload["source_job"] = chainCtx.ID
			}
			if qerr := e.store.EnqueueEvent(ev.ID, payload); qerr == nil {
				e.queueCounts[ev.ID] = curQ + 1
				e.mu.Unlock()
				e.broadcastQueueCounts()
				return []string{}, nil
			}
		}
		e.mu.Unlock()
		return nil, fmt.Errorf("事件队列已满 (上限 %d): %w", ev.QueueMax, err)
	}
	return nil, err
}

// LaunchEvent 检查并发与依赖状态并异步拉起单机作业
func (e *Engine) LaunchEvent(ev *model.Event, scheduledUnix int64, source, username, apiKey string, overrides map[string]any, chainCtx *model.Job) (string, error) {
	effEv := applyEventRunOverrides(ev, overrides)
	cat, err := e.store.GetCategory(effEv.Category)
	if err != nil {
		return "", fmt.Errorf("未找到所属分类: %s", effEv.Category)
	}
	if !cat.Enabled {
		return "", fmt.Errorf("分类 %q 已禁用", cat.Title)
	}
	plug, err := e.store.GetPlugin(effEv.Plugin)
	if err != nil {
		return "", fmt.Errorf("未找到执行插件: %s", effEv.Plugin)
	}
	if !plug.Enabled {
		return "", fmt.Errorf("插件 %q 已禁用", plug.Title)
	}

	e.mu.Lock()
	if e.shuttingDown {
		e.mu.Unlock()
		return "", errors.New("服务正在关闭")
	}

	totalActive := len(e.activeJobs) + len(e.pendingJobs)
	if e.cfg.MaxJobs > 0 && totalActive >= e.cfg.MaxJobs {
		e.mu.Unlock()
		return "", fmt.Errorf("已达到全局最大并发作业数 (%d)", e.cfg.MaxJobs)
	}

	eventActive := 0
	catActive := 0
	for _, j := range e.activeJobs {
		if j.Event == ev.ID {
			eventActive++
		}
		if j.Category == ev.Category {
			catActive++
		}
	}
	for _, j := range e.pendingJobs {
		if j.Event == ev.ID {
			eventActive++
		}
		if j.Category == ev.Category {
			catActive++
		}
	}

	if ev.MaxChildren > 0 && eventActive >= ev.MaxChildren {
		e.mu.Unlock()
		return "", fmt.Errorf("事件 %q 已达到最大并发数 (%d)", ev.Title, ev.MaxChildren)
	}
	if cat.MaxChildren > 0 && catActive >= cat.MaxChildren {
		e.mu.Unlock()
		return "", fmt.Errorf("分类 %q 已达到最大并发数 (%d)", cat.Title, cat.MaxChildren)
	}

	jobID := e.store.NextID("j")
	if scheduledUnix == 0 {
		scheduledUnix = time.Now().Unix()
	}

	var baseParams map[string]any
	if effEv.Plugin == ev.Plugin {
		baseParams = ev.Params
	}
	params := mergeDefaultParams(plug, baseParams)
	if ovParams, ok := overrides["params"].(map[string]any); ok {
		for k, v := range ovParams {
			params[k] = v
		}
	}
	if chainCtx != nil && len(chainCtx.ChainParams) > 0 {
		for k, v := range chainCtx.ChainParams {
			params[k] = v
		}
	}

	suffix := ".log"
	if ev.Detached {
		suffix = "-detached.log"
	}
	logPath := filepath.Join(e.cfg.LogDir, "jobs", jobID+suffix)

	job := &model.Job{
		ID:            jobID,
		Event:         ev.ID,
		EventTitle:    ev.Title,
		Category:      cat.ID,
		CategoryTitle: cat.Title,
		Plugin:        plug.ID,
		PluginTitle:   plug.Title,
		Command:       plug.Command,
		Builtin:       plug.Builtin,
		Cwd:           plug.Cwd,
		Timezone:      effEv.Timezone,
		Params:        params,
		Timing:        effEv.Timing,
		Source:        source,
		Username:      username,
		APIKey:        apiKey,
		Hostname:      e.hostname,
		Detached:      ev.Detached,
		Now:           scheduledUnix,
		TimeStart:     float64(time.Now().UnixMilli()) / 1000.0,
		LogFile:       logPath,
		Chain:         effEv.Chain,
		ChainError:    effEv.ChainError,
		NotifySuccess: firstNonEmpty(effEv.NotifySuccess, cat.NotifySuccess),
		NotifyFail:    firstNonEmpty(effEv.NotifyFail, cat.NotifyFail),
		WebHook:       firstNonEmpty(effEv.WebHook, cat.WebHook),
		Timeout:       effEv.Timeout,
		Retries:       effEv.Retries,
		RetryDelay:    effEv.RetryDelay,
		CPULimit:      firstNonZeroInt(effEv.CPULimit, cat.CPULimit, e.cfg.JobCPUMax),
		CPUSustain:    firstNonZeroInt(effEv.CPUSustain, cat.CPUSustain, e.cfg.JobCPUSustain),
		MemoryLimit:   firstNonZeroInt64(effEv.MemoryLimit, cat.MemoryLimit, e.cfg.JobMemoryMax),
		MemorySustain: firstNonZeroInt(effEv.MemorySustain, cat.MemorySustain, e.cfg.JobMemorySustain),
		LogMaxSize:    firstNonZeroInt64(effEv.LogMaxSize, cat.LogMaxSize, e.cfg.JobLogMaxSize),
		Notes:         effEv.Notes,
	}

	if chainCtx != nil {
		job.ChainData = chainCtx.ChainData
		job.ChainCode = chainCtx.Code
		job.ChainDesc = chainCtx.Description
		job.SourceEvent = chainCtx.Event
		job.SourceJob = chainCtx.ID
	}

	e.activeJobs[jobID] = job
	e.mu.Unlock()

	if job.WebHook != "" || e.cfg.UniversalWebHook != "" {
		go func() {
			_ = notify.FireWebhook(e.cfg, "job_start", job.WebHook, map[string]any{
				"id":          job.ID,
				"event":       job.Event,
				"event_title": job.EventTitle,
				"hostname":    job.Hostname,
			})
		}()
	}

	go e.startJobExecution(job)
	return jobID, nil
}

// AbortJob 中止指定活动作业或等待重试中的作业
func (e *Engine) AbortJob(jobID, reason string, noRewind bool) bool {
	e.mu.Lock()
	if pj, ok := e.pendingJobs[jobID]; ok {
		delete(e.pendingJobs, jobID)
		pj.AbortReason = reason
		pj.Retries = 0
		e.activeJobs[jobID] = pj
		e.mu.Unlock()
		e.finishJob(pj)
		return true
	}

	job, ok := e.activeJobs[jobID]
	if !ok {
		e.mu.Unlock()
		return false
	}
	job.AbortReason = reason
	job.Retries = 0
	cancel := e.jobCancels[jobID]
	pid := job.PID
	detached := job.Detached
	e.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if pid > 0 {
		_ = monitor.KillProcessTree(pid, e.cfg.ChildKillTimeout)
	}
	if detached {
		e.finishJob(job)
	}
	_ = noRewind
	return true
}

// UpdateRunningJob 运行期更新进度、标签或通知字段
func (e *Engine) UpdateRunningJob(jobID string, patch map[string]any) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	job, ok := e.activeJobs[jobID]
	if !ok {
		return false
	}
	if v, ok := patch["progress"].(float64); ok {
		job.Progress = v
	}
	if v, ok := patch["label"].(string); ok {
		job.Label = v
	}
	if v, ok := patch["notify_success"].(string); ok {
		job.NotifySuccess = v
	}
	if v, ok := patch["notify_fail"].(string); ok {
		job.NotifyFail = v
	}
	return true
}

// CheckAllEventQueues 检查并拉起队列中的待执行请求
func (e *Engine) CheckAllEventQueues() {
	events, err := e.store.ListEvents()
	if err != nil {
		return
	}
	for idx := range events {
		ev := events[idx]
		if ev.Queue {
			e.CheckEventQueue(ev.ID)
		}
	}
}

func (e *Engine) CheckEventQueue(eventID string) {
	e.mu.Lock()
	cnt := e.queueCounts[eventID]
	shut := e.shuttingDown
	e.mu.Unlock()
	if cnt == 0 || shut {
		return
	}

	ev, err := e.store.GetEvent(eventID)
	if err != nil {
		return
	}

	rowID, payload, err := e.store.PeekEventQueue(eventID)
	if err != nil {
		return
	}

	nowVal := int64(0)
	if f, ok := payload["now"].(float64); ok {
		nowVal = int64(f)
	}
	src, _ := payload["source"].(string)
	if src == "" {
		src = "Queue"
	}
	uname, _ := payload["username"].(string)
	akey, _ := payload["api_key"].(string)
	ov, _ := payload["overrides"].(map[string]any)

	if _, err := e.LaunchEvent(ev, nowVal, src, uname, akey, ov, nil); err == nil {
		_ = e.store.DeleteEventQueueItem(rowID)
		e.mu.Lock()
		if e.queueCounts[eventID] > 0 {
			e.queueCounts[eventID]--
		}
		e.mu.Unlock()
		e.broadcastQueueCounts()
	}
}

func (e *Engine) FlushEventQueue(eventID string) error {
	if err := e.store.FlushEventQueue(eventID); err != nil {
		return err
	}
	e.mu.Lock()
	delete(e.queueCounts, eventID)
	e.mu.Unlock()
	e.broadcastQueueCounts()
	return nil
}

// --- 状态查询与快照 ---

func (e *Engine) GetState() model.SchedulerState {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.copyStateLocked()
}

func (e *Engine) SetSchedulerEnabled(enabled bool) error {
	e.mu.Lock()
	e.state.Enabled = enabled
	if enabled {
		nowMin := time.Now().Truncate(time.Minute).Unix()
		events, _ := e.store.ListEvents()
		for _, ev := range events {
			if !ev.CatchUp {
				e.state.Cursors[ev.ID] = nowMin
			}
		}
	}
	st := e.copyStateLocked()
	e.mu.Unlock()

	if err := e.store.SaveSchedulerState(&st); err != nil {
		return err
	}
	e.broadcastState()
	return nil
}

func (e *Engine) ResetEventCursor(eventID string, targetUnix int64) {
	e.mu.Lock()
	e.state.Cursors[eventID] = targetUnix - 60
	st := e.copyStateLocked()
	e.mu.Unlock()
	_ = e.store.SaveSchedulerState(&st)
	e.broadcastState()
}

func (e *Engine) GetActiveJobs() map[string]*model.Job {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make(map[string]*model.Job, len(e.activeJobs)+len(e.pendingJobs))
	nowSec := float64(time.Now().UnixMilli()) / 1000.0
	for id, j := range e.activeJobs {
		cp := *j
		cp.Elapsed = maxFloat(0, nowSec-cp.TimeStart)
		out[id] = &cp
	}
	for id, j := range e.pendingJobs {
		cp := *j
		out[id] = &cp
	}
	return out
}

func (e *Engine) GetActiveJob(jobID string) (*model.Job, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if j, ok := e.activeJobs[jobID]; ok {
		cp := *j
		cp.Elapsed = maxFloat(0, float64(time.Now().UnixMilli())/1000.0-cp.TimeStart)
		return &cp, true
	}
	if j, ok := e.pendingJobs[jobID]; ok {
		cp := *j
		return &cp, true
	}
	return nil, false
}

func (e *Engine) GetQueueCounts() map[string]int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make(map[string]int, len(e.queueCounts))
	for k, v := range e.queueCounts {
		out[k] = v
	}
	return out
}

func (e *Engine) copyStateLocked() model.SchedulerState {
	st := *e.state
	st.Cursors = make(map[string]int64, len(e.state.Cursors))
	for k, v := range e.state.Cursors {
		st.Cursors[k] = v
	}
	st.JobCodes = make(map[string]int, len(e.state.JobCodes))
	for k, v := range e.state.JobCodes {
		st.JobCodes[k] = v
	}
	return st
}

func (e *Engine) broadcastSnapshot() {
	e.mu.RLock()
	ws := e.ws
	e.mu.RUnlock()
	if ws == nil {
		return
	}
	cpu, mem := monitor.SampleSelf()
	ws.BroadcastEvent("tick", map[string]any{
		"epoch":       time.Now().Unix(),
		"active_jobs": e.GetActiveJobs(),
		"event_queue": e.GetQueueCounts(),
		"state":       e.GetState(),
		"system": map[string]any{
			"hostname":    e.hostname,
			"uptime":      time.Now().Unix() - e.started,
			"cpu_percent": cpu,
			"mem_bytes":   mem,
		},
	})
}

func (e *Engine) broadcastState() {
	e.mu.RLock()
	ws := e.ws
	e.mu.RUnlock()
	if ws != nil {
		ws.BroadcastEvent("state_update", map[string]any{"state": e.GetState()})
	}
}

func (e *Engine) broadcastQueueCounts() {
	e.mu.RLock()
	ws := e.ws
	e.mu.RUnlock()
	if ws != nil {
		ws.BroadcastEvent("queue_update", map[string]any{"event_queue": e.GetQueueCounts()})
	}
}

func (e *Engine) BroadcastDataChange(key string, data any) {
	e.mu.RLock()
	ws := e.ws
	e.mu.RUnlock()
	if ws != nil {
		ws.BroadcastEvent("data_update", map[string]any{key: data})
	}
}

func loadLocationOrLocal(tz string) *time.Location {
	if strings.TrimSpace(tz) == "" {
		return time.Local
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.Local
	}
	return loc
}

func mergeDefaultParams(plug *model.Plugin, evParams map[string]any) map[string]any {
	out := map[string]any{}
	for _, p := range plug.Params {
		out[p.ID] = p.Value
	}
	for k, v := range evParams {
		out[k] = v
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func firstNonZeroInt(vals ...int) int {
	for _, v := range vals {
		if v > 0 {
			return v
		}
	}
	return 0
}

func firstNonZeroInt64(vals ...int64) int64 {
	for _, v := range vals {
		if v > 0 {
			return v
		}
	}
	return 0
}

func applyEventRunOverrides(ev *model.Event, overrides map[string]any) *model.Event {
	eff := *ev
	if len(overrides) == 0 {
		return &eff
	}
	if v, ok := overrides["plugin"].(string); ok && strings.TrimSpace(v) != "" {
		eff.Plugin = strings.TrimSpace(v)
	}
	if v, ok := overrides["timezone"].(string); ok {
		eff.Timezone = v
	}
	if v, hasTiming := overrides["timing"]; hasTiming {
		if tm, ok := overrideTiming(v); ok {
			eff.Timing = tm
		}
	}
	if v, ok := overrides["chain"].(string); ok {
		eff.Chain = v
	}
	if v, ok := overrides["chain_error"].(string); ok {
		eff.ChainError = v
	}
	if v, ok := overrides["notify_success"].(string); ok {
		eff.NotifySuccess = v
	}
	if v, ok := overrides["notify_fail"].(string); ok {
		eff.NotifyFail = v
	}
	if v, ok := overrides["web_hook"].(string); ok {
		eff.WebHook = v
	}
	if v, ok := overrideInt(overrides["timeout"]); ok && v >= 0 {
		eff.Timeout = v
	}
	if v, ok := overrideInt(overrides["retries"]); ok && v >= 0 {
		eff.Retries = v
	}
	if v, ok := overrideInt(overrides["retry_delay"]); ok && v >= 0 {
		eff.RetryDelay = v
	}
	if v, ok := overrideInt(overrides["cpu_limit"]); ok && v >= 0 {
		eff.CPULimit = v
	}
	if v, ok := overrideInt(overrides["cpu_sustain"]); ok && v >= 0 {
		eff.CPUSustain = v
	}
	if v, ok := overrideInt64(overrides["memory_limit"]); ok && v >= 0 {
		eff.MemoryLimit = v
	}
	if v, ok := overrideInt(overrides["memory_sustain"]); ok && v >= 0 {
		eff.MemorySustain = v
	}
	if v, ok := overrideInt64(overrides["log_max_size"]); ok && v >= 0 {
		eff.LogMaxSize = v
	}
	if v, ok := overrides["notes"].(string); ok {
		eff.Notes = v
	}
	return &eff
}

func overrideInt(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int64:
		return int(x), true
	case float64:
		return int(x), true
	default:
		return 0, false
	}
}

func overrideInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case int:
		return int64(x), true
	case float64:
		return int64(x), true
	default:
		return 0, false
	}
}

func overrideTiming(v any) (*model.Timing, bool) {
	if v == nil {
		return nil, true
	}
	if tm, ok := v.(*model.Timing); ok {
		return tm, true
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var tm model.Timing
	if err := json.Unmarshal(raw, &tm); err != nil {
		return nil, false
	}
	return &tm, true
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
