package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"cronicle-go/internal/auth"
	"cronicle-go/internal/model"
	"cronicle-go/internal/monitor"
	"cronicle-go/internal/scheduler"
)

// --- Events & Schedule ---

func (s *Server) handleListEvents(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	items, err := s.store.ListEvents()
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	allowed := auth.AllowedCategories(p)
	var visible []model.Event
	for _, ev := range items {
		if allowed == nil || allowed[ev.Category] {
			visible = append(visible, ev)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "rows": nonNilSlice(visible)})
}

func (s *Server) handleGetEvent(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	id := r.PathValue("id")
	ev, err := s.store.GetEvent(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "事件不存在")
		return
	}
	if !auth.HasCategoryPrivilege(p, ev.Category) {
		writeError(w, http.StatusForbidden, 403, "无权访问该分类下的事件")
		return
	}
	var active []*model.Job
	for _, j := range s.engine.GetActiveJobs() {
		if j.Event == ev.ID {
			active = append(active, j)
		}
	}
	qCounts := s.engine.GetQueueCounts()
	writeJSON(w, http.StatusOK, map[string]any{
		"code":  0,
		"event": ev,
		"jobs":  nonNilSlice(active),
		"queue": qCounts[ev.ID],
	})
}

func (s *Server) handleCreateEvent(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if !auth.HasPrivilege(p, "create_events") {
		writeError(w, http.StatusForbidden, 403, "缺少创建事件权限")
		return
	}
	var ev model.Event
	if err := decodeJSONBody(r, &ev); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if strings.TrimSpace(ev.Title) == "" || ev.Category == "" || ev.Plugin == "" {
		writeError(w, http.StatusBadRequest, 400, "事件标题、分类和插件不能为空")
		return
	}
	if !auth.HasCategoryPrivilege(p, ev.Category) {
		writeError(w, http.StatusForbidden, 403, "无权在该分类下创建事件")
		return
	}
	if _, err := s.store.GetCategory(ev.Category); err != nil {
		writeError(w, http.StatusBadRequest, 400, "指定分类不存在")
		return
	}
	if _, err := s.store.GetPlugin(ev.Plugin); err != nil {
		writeError(w, http.StatusBadRequest, 400, "指定插件不存在")
		return
	}
	if ev.ID != "" {
		ev.ID = strings.ToLower(idSanitizeRe.ReplaceAllString(ev.ID, ""))
	}
	if p.IsAPIKey {
		ev.APIKey = p.APIKey
	} else {
		ev.Username = p.Username
	}
	if err := s.store.CreateEvent(&ev); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.engine.ResetEventCursor(ev.ID, time.Now().Truncate(time.Minute).Unix()+60)
	s.recordActivity("event_create", "Created event: "+ev.Title, p, r, map[string]any{"id": ev.ID, "title": ev.Title})
	s.broadcastFilteredSchedule()
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "id": ev.ID, "event": ev})
}

func (s *Server) handleUpdateEvent(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if !auth.HasPrivilege(p, "edit_events") {
		writeError(w, http.StatusForbidden, 403, "缺少编辑事件权限")
		return
	}
	id := r.PathValue("id")
	ev, err := s.store.GetEvent(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "事件不存在")
		return
	}
	if !auth.HasCategoryPrivilege(p, ev.Category) {
		writeError(w, http.StatusForbidden, 403, "无权编辑该分类事件")
		return
	}

	var req struct {
		Title         *string        `json:"title"`
		Enabled       *bool          `json:"enabled"`
		Category      *string        `json:"category"`
		Plugin        *string        `json:"plugin"`
		Timezone      *string         `json:"timezone"`
		Timing        json.RawMessage `json:"timing"`
		Params        map[string]any  `json:"params"`
		MaxChildren   *int           `json:"max_children"`
		Timeout       *int           `json:"timeout"`
		Retries       *int           `json:"retries"`
		RetryDelay    *int           `json:"retry_delay"`
		CatchUp       *bool          `json:"catch_up"`
		Detached      *bool          `json:"detached"`
		Queue         *bool          `json:"queue"`
		QueueMax      *int           `json:"queue_max"`
		Chain         *string        `json:"chain"`
		ChainError    *string        `json:"chain_error"`
		NotifySuccess *string        `json:"notify_success"`
		NotifyFail    *string        `json:"notify_fail"`
		WebHook       *string        `json:"web_hook"`
		CPULimit      *int           `json:"cpu_limit"`
		CPUSustain    *int           `json:"cpu_sustain"`
		MemoryLimit   *int64         `json:"memory_limit"`
		MemorySustain *int           `json:"memory_sustain"`
		LogMaxSize    *int64         `json:"log_max_size"`
		Notes         *string        `json:"notes"`
		ResetCursor   int64          `json:"reset_cursor"`
		AbortJobs     bool           `json:"abort_jobs"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if req.AbortJobs && !auth.HasPrivilege(p, "abort_events") {
		writeError(w, http.StatusForbidden, 403, "缺少中止作业权限")
		return
	}
	wasDisabled := !ev.Enabled

	if req.Title != nil {
		ev.Title = strings.TrimSpace(*req.Title)
	}
	if req.Enabled != nil {
		ev.Enabled = *req.Enabled
	}
	if req.Category != nil {
		if !auth.HasCategoryPrivilege(p, *req.Category) {
			writeError(w, http.StatusForbidden, 403, "无权移动至目标分类")
			return
		}
		if _, err := s.store.GetCategory(*req.Category); err != nil {
			writeError(w, http.StatusBadRequest, 400, "目标分类不存在")
			return
		}
		ev.Category = *req.Category
	}
	if req.Plugin != nil {
		if _, err := s.store.GetPlugin(*req.Plugin); err != nil {
			writeError(w, http.StatusBadRequest, 400, "目标插件不存在")
			return
		}
		ev.Plugin = *req.Plugin
	}
	if req.Timezone != nil {
		ev.Timezone = *req.Timezone
	}
	if len(req.Timing) > 0 {
		trimmedTiming := bytes.TrimSpace(req.Timing)
		if bytes.Equal(trimmedTiming, []byte("null")) {
			ev.Timing = nil
		} else {
			var parsedTiming model.Timing
			if err := json.Unmarshal(trimmedTiming, &parsedTiming); err != nil {
				writeError(w, http.StatusBadRequest, 400, "时间规则格式无效")
				return
			}
			ev.Timing = &parsedTiming
		}
	}
	if req.Params != nil {
		ev.Params = req.Params
	}
	if req.MaxChildren != nil {
		ev.MaxChildren = *req.MaxChildren
	}
	if req.Timeout != nil {
		ev.Timeout = *req.Timeout
	}
	if req.Retries != nil {
		ev.Retries = *req.Retries
	}
	if req.RetryDelay != nil {
		ev.RetryDelay = *req.RetryDelay
	}
	if req.CatchUp != nil {
		ev.CatchUp = *req.CatchUp
	}
	if req.Detached != nil {
		ev.Detached = *req.Detached
	}
	if req.Queue != nil {
		ev.Queue = *req.Queue
	}
	if req.QueueMax != nil {
		ev.QueueMax = *req.QueueMax
	}
	if req.Chain != nil {
		ev.Chain = *req.Chain
	}
	if req.ChainError != nil {
		ev.ChainError = *req.ChainError
	}
	if req.NotifySuccess != nil {
		ev.NotifySuccess = *req.NotifySuccess
	}
	if req.NotifyFail != nil {
		ev.NotifyFail = *req.NotifyFail
	}
	if req.WebHook != nil {
		ev.WebHook = *req.WebHook
	}
	if req.CPULimit != nil {
		ev.CPULimit = *req.CPULimit
	}
	if req.CPUSustain != nil {
		ev.CPUSustain = *req.CPUSustain
	}
	if req.MemoryLimit != nil {
		ev.MemoryLimit = *req.MemoryLimit
	}
	if req.MemorySustain != nil {
		ev.MemorySustain = *req.MemorySustain
	}
	if req.LogMaxSize != nil {
		ev.LogMaxSize = *req.LogMaxSize
	}
	if req.Notes != nil {
		ev.Notes = *req.Notes
	}

	if err := s.store.UpdateEvent(ev); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	if req.ResetCursor > 0 {
		s.engine.ResetEventCursor(ev.ID, req.ResetCursor)
	}

	s.recordActivity("event_update", "Updated event: "+ev.Title, p, r, map[string]any{"id": ev.ID, "title": ev.Title})
	s.broadcastFilteredSchedule()

	if !ev.Enabled && req.AbortJobs {
		for jobID, j := range s.engine.GetActiveJobs() {
			if j.Event == ev.ID && !j.Detached {
				s.engine.AbortJob(jobID, "Event '"+ev.Title+"' has been disabled.", false)
			}
		}
	}
	if !ev.Queue {
		_ = s.engine.FlushEventQueue(ev.ID)
	} else {
		go s.engine.CheckEventQueue(ev.ID)
	}
	if wasDisabled && ev.Enabled && ev.CatchUp {
		go s.engine.SchedulerMinuteTick(time.Now().Truncate(time.Minute), true)
	}

	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "event": ev})
}

func (s *Server) handleDeleteEvent(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if !auth.HasPrivilege(p, "delete_events") {
		writeError(w, http.StatusForbidden, 403, "缺少删除事件权限")
		return
	}
	id := r.PathValue("id")
	ev, err := s.store.GetEvent(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "事件不存在")
		return
	}
	if !auth.HasCategoryPrivilege(p, ev.Category) {
		writeError(w, http.StatusForbidden, 403, "无权删除该分类事件")
		return
	}
	for _, j := range s.engine.GetActiveJobs() {
		if j.Event == id {
			writeError(w, http.StatusConflict, 409, "事件存在正在运行的作业，无法删除")
			return
		}
	}
	if err := s.store.DeleteEvent(id); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	_ = s.engine.FlushEventQueue(id)
	s.recordActivity("event_delete", "Deleted event: "+ev.Title, p, r, map[string]any{"id": ev.ID, "title": ev.Title})
	s.broadcastFilteredSchedule()
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

func (s *Server) handleRunEvent(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if !auth.HasPrivilege(p, "run_events") {
		writeError(w, http.StatusForbidden, 403, "缺少运行事件权限")
		return
	}
	id := r.PathValue("id")
	ev, err := s.store.GetEvent(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "事件不存在")
		return
	}
	if !auth.HasCategoryPrivilege(p, ev.Category) {
		writeError(w, http.StatusForbidden, 403, "无权运行该分类事件")
		return
	}

	var req struct {
		Now           int64           `json:"now"`
		Plugin        *string         `json:"plugin"`
		Timezone      *string         `json:"timezone"`
		Timing        json.RawMessage `json:"timing"`
		Params        map[string]any  `json:"params"`
		Timeout       *int            `json:"timeout"`
		Retries       *int            `json:"retries"`
		RetryDelay    *int            `json:"retry_delay"`
		Chain         *string         `json:"chain"`
		ChainError    *string         `json:"chain_error"`
		NotifySuccess *string         `json:"notify_success"`
		NotifyFail    *string         `json:"notify_fail"`
		WebHook       *string         `json:"web_hook"`
		CPULimit      *int            `json:"cpu_limit"`
		CPUSustain    *int            `json:"cpu_sustain"`
		MemoryLimit   *int64          `json:"memory_limit"`
		MemorySustain *int            `json:"memory_sustain"`
		LogMaxSize    *int64          `json:"log_max_size"`
		Notes         *string         `json:"notes"`
	}
	if err := decodeJSONBody(r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, 400, "请求体 JSON 格式错误")
		return
	}
	if req.Now < 0 {
		writeError(w, http.StatusBadRequest, 400, "运行时间戳不能为负数")
		return
	}

	overrides := map[string]any{}
	if p.Privileges["job_read_only"] != 1 {
		if req.Plugin != nil {
			plugID := strings.TrimSpace(*req.Plugin)
			if plugID == "" {
				writeError(w, http.StatusBadRequest, 400, "执行插件不能为空")
				return
			}
			overrides["plugin"] = plugID
		}
		if req.Timezone != nil {
			overrides["timezone"] = strings.TrimSpace(*req.Timezone)
		}
		if len(bytes.TrimSpace(req.Timing)) > 0 {
			trimmedTiming := bytes.TrimSpace(req.Timing)
			if bytes.Equal(trimmedTiming, []byte("null")) {
				overrides["timing"] = nil
			} else {
				var tm model.Timing
				if err := json.Unmarshal(trimmedTiming, &tm); err != nil {
					writeError(w, http.StatusBadRequest, 400, "时间配置格式无效")
					return
				}
				overrides["timing"] = &tm
			}
		}
		if req.Params != nil {
			overrides["params"] = req.Params
		}
		if err := assignNonNegIntOverride(overrides, "timeout", req.Timeout); err != nil {
			writeError(w, http.StatusBadRequest, 400, err.Error())
			return
		}
		if err := assignNonNegIntOverride(overrides, "retries", req.Retries); err != nil {
			writeError(w, http.StatusBadRequest, 400, err.Error())
			return
		}
		if err := assignNonNegIntOverride(overrides, "retry_delay", req.RetryDelay); err != nil {
			writeError(w, http.StatusBadRequest, 400, err.Error())
			return
		}
		if req.Chain != nil {
			overrides["chain"] = *req.Chain
		}
		if req.ChainError != nil {
			overrides["chain_error"] = *req.ChainError
		}
		if req.NotifySuccess != nil {
			overrides["notify_success"] = *req.NotifySuccess
		}
		if req.NotifyFail != nil {
			overrides["notify_fail"] = *req.NotifyFail
		}
		if req.WebHook != nil {
			overrides["web_hook"] = *req.WebHook
		}
		if err := assignNonNegIntOverride(overrides, "cpu_limit", req.CPULimit); err != nil {
			writeError(w, http.StatusBadRequest, 400, err.Error())
			return
		}
		if err := assignNonNegIntOverride(overrides, "cpu_sustain", req.CPUSustain); err != nil {
			writeError(w, http.StatusBadRequest, 400, err.Error())
			return
		}
		if req.MemoryLimit != nil {
			if *req.MemoryLimit < 0 {
				writeError(w, http.StatusBadRequest, 400, "memory_limit 不能为负数")
				return
			}
			overrides["memory_limit"] = *req.MemoryLimit
		}
		if err := assignNonNegIntOverride(overrides, "memory_sustain", req.MemorySustain); err != nil {
			writeError(w, http.StatusBadRequest, 400, err.Error())
			return
		}
		if req.LogMaxSize != nil {
			if *req.LogMaxSize < 0 {
				writeError(w, http.StatusBadRequest, 400, "log_max_size 不能为负数")
				return
			}
			overrides["log_max_size"] = *req.LogMaxSize
		}
		if req.Notes != nil {
			overrides["notes"] = *req.Notes
		}
	}

	source := fmt.Sprintf("Manual (%s)", p.Username)
	if p.IsAPIKey {
		source = fmt.Sprintf("API Key (%s)", p.APIKeyName)
	}
	scheduledNow := req.Now
	if scheduledNow == 0 {
		scheduledNow = time.Now().Unix()
	}

	ids, err := s.engine.LaunchOrQueueEvent(ev, scheduledNow, source, p.Username, p.APIKey, overrides, nil)
	if err != nil {
		writeError(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	if s.cfg.TrackManualJobs && len(ids) > 0 {
		s.recordActivity("job_run", fmt.Sprintf("Manually started job #%s (%s)", ids[0], ev.Title), p, r, map[string]any{"id": ids[0], "event": ev.ID})
	}
	qCounts := s.engine.GetQueueCounts()
	writeJSON(w, http.StatusOK, map[string]any{
		"code":  0,
		"ids":   ids,
		"queue": qCounts[ev.ID],
	})
}

func (s *Server) handleFlushEventQueue(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if !auth.HasPrivilege(p, "abort_events") {
		writeError(w, http.StatusForbidden, 403, "缺少清空队列权限")
		return
	}
	id := r.PathValue("id")
	ev, err := s.store.GetEvent(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "事件不存在")
		return
	}
	if !auth.HasCategoryPrivilege(p, ev.Category) {
		writeError(w, http.StatusForbidden, 403, "无权操作该分类事件队列")
		return
	}
	if err := s.engine.FlushEventQueue(id); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

func (s *Server) handleEventHistory(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	id := r.PathValue("id")
	ev, err := s.store.GetEvent(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "事件不存在")
		return
	}
	if !auth.HasCategoryPrivilege(p, ev.Category) {
		writeError(w, http.StatusForbidden, 403, "无权查看该分类事件历史")
		return
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 50
	}
	rows, total, err := s.store.ListJobHistory(id, nil, offset, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "rows": nonNilSlice(rows), "total": total})
}

func (s *Server) handleParseCrontab(w http.ResponseWriter, r *http.Request, _ *model.Principal, _ *model.Session) {
	var req struct {
		Expression string `json:"expression"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	timing, err := scheduler.ParseCrontab(req.Expression)
	if err != nil {
		writeError(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "timing": timing})
}

// --- Jobs ---

func (s *Server) handleListActiveJobs(w http.ResponseWriter, _ *http.Request, p *model.Principal, _ *model.Session) {
	allowed := auth.AllowedCategories(p)
	out := map[string]*model.Job{}
	for id, j := range s.engine.GetActiveJobs() {
		if allowed == nil || allowed[j.Category] {
			out[id] = j
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "jobs": out})
}

func (s *Server) handleListJobHistory(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	eventID := strings.TrimSpace(r.URL.Query().Get("event_id"))
	if limit <= 0 {
		limit = 25
	}
	allowed := auth.AllowedCategories(p)
	rows, total, err := s.store.ListJobHistory(eventID, allowed, offset, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "rows": nonNilSlice(rows), "total": total})
}

func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	id := r.PathValue("id")
	if job, ok := s.engine.GetActiveJob(id); ok {
		if !auth.HasCategoryPrivilege(p, job.Category) {
			writeError(w, http.StatusForbidden, 403, "无权访问该作业")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"code":  0,
			"job":   job,
			"token": s.authMgr.SignJobLogToken(id),
		})
		return
	}
	job, err := s.store.GetJob(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "未找到作业详情")
		return
	}
	if !auth.HasCategoryPrivilege(p, job.Category) {
		writeError(w, http.StatusForbidden, 403, "无权访问该作业")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"code":  0,
		"job":   job,
		"token": s.authMgr.SignJobLogToken(id),
	})
}

func (s *Server) handleUpdateJob(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if !auth.HasPrivilege(p, "edit_events") {
		writeError(w, http.StatusForbidden, 403, "缺少编辑权限")
		return
	}
	id := r.PathValue("id")
	job, ok := s.engine.GetActiveJob(id)
	if !ok {
		writeError(w, http.StatusNotFound, 404, "作业未在运行中")
		return
	}
	if !auth.HasCategoryPrivilege(p, job.Category) {
		writeError(w, http.StatusForbidden, 403, "无权更新该作业")
		return
	}
	var patch map[string]any
	if err := decodeJSONBody(r, &patch); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if !s.engine.UpdateRunningJob(id, patch) {
		writeError(w, http.StatusNotFound, 404, "作业已结束")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

func (s *Server) handleAbortJob(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if !auth.HasPrivilege(p, "abort_events") {
		writeError(w, http.StatusForbidden, 403, "缺少中止作业权限")
		return
	}
	id := r.PathValue("id")
	job, ok := s.engine.GetActiveJob(id)
	if !ok {
		writeError(w, http.StatusNotFound, 404, "作业未在运行中")
		return
	}
	if !auth.HasCategoryPrivilege(p, job.Category) {
		writeError(w, http.StatusForbidden, 403, "无权中止该作业")
		return
	}
	reason := "Manually aborted by user: " + p.Username
	if p.IsAPIKey {
		reason = "Manually aborted by API Key: " + p.APIKeyName
	}
	if !s.engine.AbortJob(id, reason, true) {
		writeError(w, http.StatusBadRequest, 400, "中止作业失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

func (s *Server) handleDeleteJob(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	id := r.PathValue("id")
	job, err := s.store.GetJob(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "作业不存在")
		return
	}
	if err := s.store.DeleteJob(id); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("job_delete", "Deleted job #"+id, p, r, map[string]any{"id": id, "event": job.Event})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

func (s *Server) handleGetJobLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	token := strings.TrimSpace(r.URL.Query().Get("t"))

	var job *model.Job
	if active, ok := s.engine.GetActiveJob(id); ok {
		job = active
	} else if archived, err := s.store.GetJob(id); err == nil {
		job = archived
	}

	if token != "" {
		if !s.authMgr.VerifyJobLogToken(id, token) {
			writeError(w, http.StatusForbidden, 403, "无效的日志访问令牌")
			return
		}
	} else {
		p, _, err := s.authMgr.AuthenticateRequest(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, 401, "Unauthorized")
			return
		}
		if job != nil && !auth.HasCategoryPrivilege(p, job.Category) {
			writeError(w, http.StatusForbidden, 403, "无权查看该作业日志")
			return
		}
	}

	if job == nil || job.LogFile == "" {
		writeError(w, http.StatusNotFound, 404, "日志文件不存在")
		return
	}
	if _, err := os.Stat(job.LogFile); err != nil {
		writeError(w, http.StatusNotFound, 404, "日志文件不存在或已被清理")
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=Cronicle-Job-Log-%s.txt", id))
	}
	http.ServeFile(w, r, job.LogFile)
}

// --- System & State ---

func (s *Server) handleGetState(w http.ResponseWriter, _ *http.Request, _ *model.Principal, _ *model.Session) {
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "state": s.engine.GetState()})
}

func (s *Server) handleUpdateState(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if !auth.HasPrivilege(p, "state_update") {
		writeError(w, http.StatusForbidden, 403, "缺少启停全局调度器权限")
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if err := s.engine.SetSchedulerEnabled(req.Enabled); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	statusWord := "disabled"
	if req.Enabled {
		statusWord = "enabled"
	}
	s.recordActivity("state_update", "Scheduler was "+statusWord, p, r, map[string]any{"enabled": req.Enabled})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "state": s.engine.GetState()})
}

func (s *Server) handleListActivity(w http.ResponseWriter, r *http.Request, _ *model.Principal, _ *model.Session) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 50
	}
	rows, total, err := s.store.ListActivity(offset, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "rows": nonNilSlice(rows), "total": total})
}

func (s *Server) handleSystemStatus(w http.ResponseWriter, _ *http.Request, _ *model.Principal, _ *model.Session) {
	cpu, mem := monitor.SampleSelf()
	now := time.Now().Unix()
	writeJSON(w, http.StatusOK, map[string]any{
		"code": 0,
		"metrics": model.SystemMetrics{
			Hostname:   s.engine.Hostname(),
			OS:         runtime.GOOS,
			Arch:       runtime.GOARCH,
			GoVersion:  runtime.Version(),
			PID:        os.Getpid(),
			StartedAt:  s.engine.StartedAt(),
			Uptime:     now - s.engine.StartedAt(),
			CPUPercent: cpu,
			MemBytes:   mem,
		},
	})
}

func (s *Server) broadcastFilteredSchedule() {
	items, err := s.store.ListEvents()
	if err == nil {
		s.engine.BroadcastDataChange("schedule", nonNilSlice(items))
	}
}

func assignNonNegIntOverride(overrides map[string]any, key string, val *int) error {
	if val == nil {
		return nil
	}
	if *val < 0 {
		return fmt.Errorf("%s 不能为负数", key)
	}
	overrides[key] = *val
	return nil
}
