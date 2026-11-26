package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"time"

	"cronicle-go/internal/model"
)

// --- Jobs & History ---

func (s *Store) SaveJob(job *model.Job) error {
	now := time.Now().Unix()
	if job.ExpiresAt == 0 {
		expDays := s.expDays
		if expDays <= 0 {
			expDays = 180
		}
		job.ExpiresAt = now + int64(expDays)*86400
	}
	dataJSON, _ := json.Marshal(job)
	_, err := s.db.Exec(`
		INSERT OR REPLACE INTO jobs (
			id, event_id, event_title, category_id, category_title, plugin_id, plugin_title,
			hostname, code, description, time_start, time_end, elapsed, log_file_size, label, action, epoch, expires_at, data_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		job.ID, job.Event, job.EventTitle, job.Category, job.CategoryTitle, job.Plugin, job.PluginTitle,
		job.Hostname, job.Code, job.Description, job.TimeStart, job.TimeEnd, job.Elapsed, job.LogFileSize, job.Label, "job_complete", now, job.ExpiresAt, string(dataJSON),
	)
	return err
}

func (s *Store) GetJob(id string) (*model.Job, error) {
	var dataJSON string
	err := s.db.QueryRow(`SELECT data_json FROM jobs WHERE id = ?`, id).Scan(&dataJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var job model.Job
	if err := json.Unmarshal([]byte(dataJSON), &job); err != nil {
		return nil, err
	}
	return &job, nil
}

func (s *Store) DeleteJob(id string) error {
	job, err := s.GetJob(id)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM jobs WHERE id = ?`, id); err != nil {
		return err
	}
	if job.LogFile != "" {
		_ = os.Remove(job.LogFile)
	}
	return nil
}

func (s *Store) ListJobHistory(eventID string, allowedCategories map[string]bool, offset, limit int) ([]model.JobSummary, int, error) {
	if limit <= 0 {
		limit = 25
	}
	var args []any
	where := "WHERE 1=1"
	if eventID != "" {
		where += " AND event_id = ?"
		args = append(args, eventID)
	}
	// 如果限定分类，过滤掉无权分类（admin 或未限制传 nil）
	if allowedCategories != nil {
		if len(allowedCategories) == 0 {
			return []model.JobSummary{}, 0, nil
		}
		where += " AND category_id IN ("
		first := true
		for cat := range allowedCategories {
			if !first {
				where += ","
			}
			where += "?"
			args = append(args, cat)
			first = false
		}
		where += ")"
	}

	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM jobs "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	qArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.db.Query("SELECT data_json, epoch FROM jobs "+where+" ORDER BY time_start DESC LIMIT ? OFFSET ?", qArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []model.JobSummary
	for rows.Next() {
		var dataJSON string
		var epoch int64
		if err := rows.Scan(&dataJSON, &epoch); err != nil {
			return nil, 0, err
		}
		var job model.Job
		if err := json.Unmarshal([]byte(dataJSON), &job); err != nil {
			continue
		}
		list = append(list, model.JobSummary{
			ID:            job.ID,
			Code:          job.Code,
			Event:         job.Event,
			EventTitle:    job.EventTitle,
			Category:      job.Category,
			CategoryTitle: job.CategoryTitle,
			Plugin:        job.Plugin,
			PluginTitle:   job.PluginTitle,
			Hostname:      job.Hostname,
			TimeStart:     job.TimeStart,
			Elapsed:       job.Elapsed,
			Perf:          job.Perf,
			CPU:           job.CPU,
			Mem:           job.Mem,
			LogFileSize:   job.LogFileSize,
			Description:   job.Description,
			Label:         job.Label,
			Action:        "job_complete",
			Epoch:         epoch,
		})
	}
	return list, total, rows.Err()
}

// --- Activity Logs ---

func (s *Store) AddActivity(act *model.Activity) error {
	if act.Epoch == 0 {
		act.Epoch = time.Now().Unix()
	}
	if act.Data == nil {
		act.Data = map[string]any{}
	}
	dataJSON, _ := json.Marshal(act.Data)
	_, err := s.db.Exec(`
		INSERT INTO activity_logs (action, epoch, username, api_key, api_title, ip, description, data_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		act.Action, act.Epoch, act.Username, act.APIKey, act.APITitle, act.IP, act.Description, string(dataJSON),
	)
	return err
}

func (s *Store) ListActivity(offset, limit int) ([]model.Activity, int, error) {
	if limit <= 0 {
		limit = 50
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM activity_logs`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Query(`
		SELECT id, action, epoch, username, api_key, api_title, ip, description, data_json
		FROM activity_logs ORDER BY id DESC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []model.Activity
	for rows.Next() {
		var a model.Activity
		var dataJSON string
		if err := rows.Scan(&a.ID, &a.Action, &a.Epoch, &a.Username, &a.APIKey, &a.APITitle, &a.IP, &a.Description, &dataJSON); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal([]byte(dataJSON), &a.Data)
		list = append(list, a)
	}
	return list, total, rows.Err()
}

// --- Scheduler State ---

func (s *Store) GetSchedulerState() (*model.SchedulerState, error) {
	var stateJSON string
	err := s.db.QueryRow(`SELECT state_json FROM scheduler_state WHERE id = 1`).Scan(&stateJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return &model.SchedulerState{
			Enabled:  true,
			Cursors:  map[string]int64{},
			JobCodes: map[string]int{},
			Stats:    model.DailyStats{StatsDay: time.Now().Format("2006-01-02")},
		}, nil
	}
	if err != nil {
		return nil, err
	}
	var state model.SchedulerState
	if err := json.Unmarshal([]byte(stateJSON), &state); err != nil {
		return nil, err
	}
	if state.Cursors == nil {
		state.Cursors = map[string]int64{}
	}
	if state.JobCodes == nil {
		state.JobCodes = map[string]int{}
	}
	return &state, nil
}

func (s *Store) SaveSchedulerState(state *model.SchedulerState) error {
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		INSERT INTO scheduler_state (id, state_json, updated_at) VALUES (1, ?, ?)
		ON CONFLICT(id) DO UPDATE SET state_json = excluded.state_json, updated_at = excluded.updated_at`,
		string(b), time.Now().Unix(),
	)
	return err
}

// --- Maintenance ---

func (s *Store) RunMaintenance(maxActivityRows int) (int, error) {
	now := time.Now().Unix()

	// 1. 删除过期会话
	_ = s.PruneExpiredSessions(now)

	// 2. 删除过期 Job 及对应磁盘日志
	rows, err := s.db.Query(`SELECT id, data_json FROM jobs WHERE expires_at > 0 AND expires_at < ?`, now)
	deletedJobs := 0
	if err == nil {
		var toDelete []string
		var logFiles []string
		for rows.Next() {
			var id, dataJSON string
			if rows.Scan(&id, &dataJSON) == nil {
				toDelete = append(toDelete, id)
				var j model.Job
				if json.Unmarshal([]byte(dataJSON), &j) == nil && j.LogFile != "" {
					logFiles = append(logFiles, j.LogFile)
				}
			}
		}
		_ = rows.Close()
		for _, id := range toDelete {
			if _, derr := s.db.Exec(`DELETE FROM jobs WHERE id = ?`, id); derr == nil {
				deletedJobs++
			}
		}
		for _, lf := range logFiles {
			_ = os.Remove(lf)
		}
	}

	// 3. 修剪活动日志超出 maxActivityRows 的旧行
	if maxActivityRows > 0 {
		_, _ = s.db.Exec(`
			DELETE FROM activity_logs WHERE id NOT IN (
				SELECT id FROM activity_logs ORDER BY id DESC LIMIT ?
			)`, maxActivityRows)
	}

	return deletedJobs, nil
}
