package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"cronicle-go/internal/model"
)

// --- Categories ---

func (s *Store) ListCategories() ([]model.Category, error) {
	rows, err := s.db.Query(`
		SELECT id, title, description, enabled, max_children, notify_success, notify_fail, web_hook,
		       cpu_limit, cpu_sustain, memory_limit, memory_sustain, log_max_size, color, username, api_key, created, modified
		FROM categories ORDER BY title ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Category
	for rows.Next() {
		c, err := scanCategoryRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *c)
	}
	return list, rows.Err()
}

func (s *Store) GetCategory(id string) (*model.Category, error) {
	row := s.db.QueryRow(`
		SELECT id, title, description, enabled, max_children, notify_success, notify_fail, web_hook,
		       cpu_limit, cpu_sustain, memory_limit, memory_sustain, log_max_size, color, username, api_key, created, modified
		FROM categories WHERE id = ?`, id)
	var c model.Category
	var enabled int
	err := row.Scan(
		&c.ID, &c.Title, &c.Description, &enabled, &c.MaxChildren, &c.NotifySuccess, &c.NotifyFail, &c.WebHook,
		&c.CPULimit, &c.CPUSustain, &c.MemoryLimit, &c.MemorySustain, &c.LogMaxSize, &c.Color, &c.Username, &c.APIKey, &c.Created, &c.Modified,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.Enabled = intToBool(enabled)
	return &c, nil
}

func scanCategoryRow(rows *sql.Rows) (*model.Category, error) {
	var c model.Category
	var enabled int
	if err := rows.Scan(
		&c.ID, &c.Title, &c.Description, &enabled, &c.MaxChildren, &c.NotifySuccess, &c.NotifyFail, &c.WebHook,
		&c.CPULimit, &c.CPUSustain, &c.MemoryLimit, &c.MemorySustain, &c.LogMaxSize, &c.Color, &c.Username, &c.APIKey, &c.Created, &c.Modified,
	); err != nil {
		return nil, err
	}
	c.Enabled = intToBool(enabled)
	return &c, nil
}

func (s *Store) CreateCategory(c *model.Category) error {
	if c.ID == "" {
		c.ID = s.NextID("c")
	}
	now := time.Now().Unix()
	c.Created = now
	c.Modified = now
	_, err := s.db.Exec(`
		INSERT INTO categories (id, title, description, enabled, max_children, notify_success, notify_fail, web_hook,
			cpu_limit, cpu_sustain, memory_limit, memory_sustain, log_max_size, color, username, api_key, created, modified)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.Title, c.Description, boolToInt(c.Enabled), c.MaxChildren, c.NotifySuccess, c.NotifyFail, c.WebHook,
		c.CPULimit, c.CPUSustain, c.MemoryLimit, c.MemorySustain, c.LogMaxSize, c.Color, c.Username, c.APIKey, c.Created, c.Modified,
	)
	return err
}

func (s *Store) UpdateCategory(c *model.Category) error {
	c.Modified = time.Now().Unix()
	res, err := s.db.Exec(`
		UPDATE categories SET title=?, description=?, enabled=?, max_children=?, notify_success=?, notify_fail=?, web_hook=?,
			cpu_limit=?, cpu_sustain=?, memory_limit=?, memory_sustain=?, log_max_size=?, color=?, modified=?
		WHERE id=?`,
		c.Title, c.Description, boolToInt(c.Enabled), c.MaxChildren, c.NotifySuccess, c.NotifyFail, c.WebHook,
		c.CPULimit, c.CPUSustain, c.MemoryLimit, c.MemorySustain, c.LogMaxSize, c.Color, c.Modified, c.ID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteCategory(id string) error {
	var used int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE category = ?`, id).Scan(&used); err != nil {
		return err
	}
	if used > 0 {
		return errors.New("category is still in use by one or more events")
	}
	res, err := s.db.Exec(`DELETE FROM categories WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Plugins ---

func (s *Store) ListPlugins() ([]model.Plugin, error) {
	rows, err := s.db.Query(`
		SELECT id, title, enabled, command, builtin, params_json, cwd, uid, gid, username, api_key, created, modified
		FROM plugins ORDER BY title ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Plugin
	for rows.Next() {
		var p model.Plugin
		var enabled, builtin int
		var paramsJSON string
		if err := rows.Scan(&p.ID, &p.Title, &enabled, &p.Command, &builtin, &paramsJSON, &p.Cwd, &p.UID, &p.GID, &p.Username, &p.APIKey, &p.Created, &p.Modified); err != nil {
			return nil, err
		}
		p.Enabled = intToBool(enabled)
		p.Builtin = intToBool(builtin)
		_ = json.Unmarshal([]byte(paramsJSON), &p.Params)
		if p.Params == nil {
			p.Params = []model.PluginParam{}
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (s *Store) GetPlugin(id string) (*model.Plugin, error) {
	var p model.Plugin
	var enabled, builtin int
	var paramsJSON string
	err := s.db.QueryRow(`
		SELECT id, title, enabled, command, builtin, params_json, cwd, uid, gid, username, api_key, created, modified
		FROM plugins WHERE id = ?`, id,
	).Scan(&p.ID, &p.Title, &enabled, &p.Command, &builtin, &paramsJSON, &p.Cwd, &p.UID, &p.GID, &p.Username, &p.APIKey, &p.Created, &p.Modified)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Enabled = intToBool(enabled)
	p.Builtin = intToBool(builtin)
	_ = json.Unmarshal([]byte(paramsJSON), &p.Params)
	if p.Params == nil {
		p.Params = []model.PluginParam{}
	}
	return &p, nil
}

func (s *Store) CreatePlugin(p *model.Plugin) error {
	if p.ID == "" {
		p.ID = s.NextID("p")
	}
	now := time.Now().Unix()
	p.Created = now
	p.Modified = now
	if p.Params == nil {
		p.Params = []model.PluginParam{}
	}
	paramsJSON, _ := json.Marshal(p.Params)
	_, err := s.db.Exec(`
		INSERT INTO plugins (id, title, enabled, command, builtin, params_json, cwd, uid, gid, username, api_key, created, modified)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.Title, boolToInt(p.Enabled), p.Command, boolToInt(p.Builtin), string(paramsJSON), p.Cwd, p.UID, p.GID, p.Username, p.APIKey, p.Created, p.Modified,
	)
	return err
}

func (s *Store) UpdatePlugin(p *model.Plugin) error {
	p.Modified = time.Now().Unix()
	if p.Params == nil {
		p.Params = []model.PluginParam{}
	}
	paramsJSON, _ := json.Marshal(p.Params)
	res, err := s.db.Exec(`
		UPDATE plugins SET title=?, enabled=?, command=?, builtin=?, params_json=?, cwd=?, uid=?, gid=?, modified=?
		WHERE id=?`,
		p.Title, boolToInt(p.Enabled), p.Command, boolToInt(p.Builtin), string(paramsJSON), p.Cwd, p.UID, p.GID, p.Modified, p.ID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeletePlugin(id string) error {
	var used int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE plugin = ?`, id).Scan(&used); err != nil {
		return err
	}
	if used > 0 {
		return errors.New("plugin is still assigned to one or more events")
	}
	res, err := s.db.Exec(`DELETE FROM plugins WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Events ---

func (s *Store) ListEvents() ([]model.Event, error) {
	rows, err := s.db.Query(`
		SELECT id, title, enabled, category, plugin, timezone, timing_json, params_json,
		       max_children, timeout, retries, retry_delay, catch_up, detached, queue, queue_max,
		       chain, chain_error, notify_success, notify_fail, web_hook,
		       cpu_limit, cpu_sustain, memory_limit, memory_sustain, log_max_size, notes,
		       username, api_key, created, modified
		FROM events ORDER BY title ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Event
	for rows.Next() {
		ev, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *ev)
	}
	return list, rows.Err()
}

func (s *Store) GetEvent(id string) (*model.Event, error) {
	row := s.db.QueryRow(`
		SELECT id, title, enabled, category, plugin, timezone, timing_json, params_json,
		       max_children, timeout, retries, retry_delay, catch_up, detached, queue, queue_max,
		       chain, chain_error, notify_success, notify_fail, web_hook,
		       cpu_limit, cpu_sustain, memory_limit, memory_sustain, log_max_size, notes,
		       username, api_key, created, modified
		FROM events WHERE id = ?`, id)
	return scanEvent(row)
}

func (s *Store) GetEventByTitle(title string) (*model.Event, error) {
	row := s.db.QueryRow(`
		SELECT id, title, enabled, category, plugin, timezone, timing_json, params_json,
		       max_children, timeout, retries, retry_delay, catch_up, detached, queue, queue_max,
		       chain, chain_error, notify_success, notify_fail, web_hook,
		       cpu_limit, cpu_sustain, memory_limit, memory_sustain, log_max_size, notes,
		       username, api_key, created, modified
		FROM events WHERE title = ?`, title)
	return scanEvent(row)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row rowScanner) (*model.Event, error) {
	var ev model.Event
	var enabled, catchUp, detached, queue int
	var timingJSON, paramsJSON string
	err := row.Scan(
		&ev.ID, &ev.Title, &enabled, &ev.Category, &ev.Plugin, &ev.Timezone, &timingJSON, &paramsJSON,
		&ev.MaxChildren, &ev.Timeout, &ev.Retries, &ev.RetryDelay, &catchUp, &detached, &queue, &ev.QueueMax,
		&ev.Chain, &ev.ChainError, &ev.NotifySuccess, &ev.NotifyFail, &ev.WebHook,
		&ev.CPULimit, &ev.CPUSustain, &ev.MemoryLimit, &ev.MemorySustain, &ev.LogMaxSize, &ev.Notes,
		&ev.Username, &ev.APIKey, &ev.Created, &ev.Modified,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	ev.Enabled = intToBool(enabled)
	ev.CatchUp = intToBool(catchUp)
	ev.Detached = intToBool(detached)
	ev.Queue = intToBool(queue)
	if timingJSON != "" && timingJSON != "{}" && timingJSON != "null" {
		var t model.Timing
		if json.Unmarshal([]byte(timingJSON), &t) == nil {
			ev.Timing = &t
		}
	}
	_ = json.Unmarshal([]byte(paramsJSON), &ev.Params)
	if ev.Params == nil {
		ev.Params = map[string]any{}
	}
	return &ev, nil
}

func (s *Store) CreateEvent(ev *model.Event) error {
	if ev.ID == "" {
		ev.ID = s.NextID("e")
	}
	now := time.Now().Unix()
	ev.Created = now
	ev.Modified = now
	if ev.Params == nil {
		ev.Params = map[string]any{}
	}
	timingJSON := "{}"
	if ev.Timing != nil {
		b, _ := json.Marshal(ev.Timing)
		timingJSON = string(b)
	}
	paramsJSON, _ := json.Marshal(ev.Params)
	_, err := s.db.Exec(`
		INSERT INTO events (
			id, title, enabled, category, plugin, timezone, timing_json, params_json,
			max_children, timeout, retries, retry_delay, catch_up, detached, queue, queue_max,
			chain, chain_error, notify_success, notify_fail, web_hook,
			cpu_limit, cpu_sustain, memory_limit, memory_sustain, log_max_size, notes,
			username, api_key, created, modified
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ev.ID, ev.Title, boolToInt(ev.Enabled), ev.Category, ev.Plugin, ev.Timezone, timingJSON, string(paramsJSON),
		ev.MaxChildren, ev.Timeout, ev.Retries, ev.RetryDelay, boolToInt(ev.CatchUp), boolToInt(ev.Detached), boolToInt(ev.Queue), ev.QueueMax,
		ev.Chain, ev.ChainError, ev.NotifySuccess, ev.NotifyFail, ev.WebHook,
		ev.CPULimit, ev.CPUSustain, ev.MemoryLimit, ev.MemorySustain, ev.LogMaxSize, ev.Notes,
		ev.Username, ev.APIKey, ev.Created, ev.Modified,
	)
	return err
}

func (s *Store) UpdateEvent(ev *model.Event) error {
	ev.Modified = time.Now().Unix()
	if ev.Params == nil {
		ev.Params = map[string]any{}
	}
	timingJSON := "{}"
	if ev.Timing != nil {
		b, _ := json.Marshal(ev.Timing)
		timingJSON = string(b)
	}
	paramsJSON, _ := json.Marshal(ev.Params)
	res, err := s.db.Exec(`
		UPDATE events SET
			title=?, enabled=?, category=?, plugin=?, timezone=?, timing_json=?, params_json=?,
			max_children=?, timeout=?, retries=?, retry_delay=?, catch_up=?, detached=?, queue=?, queue_max=?,
			chain=?, chain_error=?, notify_success=?, notify_fail=?, web_hook=?,
			cpu_limit=?, cpu_sustain=?, memory_limit=?, memory_sustain=?, log_max_size=?, notes=?, modified=?
		WHERE id=?`,
		ev.Title, boolToInt(ev.Enabled), ev.Category, ev.Plugin, ev.Timezone, timingJSON, string(paramsJSON),
		ev.MaxChildren, ev.Timeout, ev.Retries, ev.RetryDelay, boolToInt(ev.CatchUp), boolToInt(ev.Detached), boolToInt(ev.Queue), ev.QueueMax,
		ev.Chain, ev.ChainError, ev.NotifySuccess, ev.NotifyFail, ev.WebHook,
		ev.CPULimit, ev.CPUSustain, ev.MemoryLimit, ev.MemorySustain, ev.LogMaxSize, ev.Notes, ev.Modified, ev.ID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteEvent(id string) error {
	res, err := s.db.Exec(`DELETE FROM events WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	_, _ = s.db.Exec(`DELETE FROM event_queue WHERE event_id = ?`, id)
	return nil
}

// --- Event Queue ---

func (s *Store) EnqueueEvent(eventID string, payload map[string]any) error {
	b, _ := json.Marshal(payload)
	_, err := s.db.Exec(`INSERT INTO event_queue (event_id, payload_json, created_at) VALUES (?, ?, ?)`,
		eventID, string(b), time.Now().Unix(),
	)
	return err
}

func (s *Store) PeekEventQueue(eventID string) (int64, map[string]any, error) {
	var id int64
	var payloadJSON string
	err := s.db.QueryRow(`SELECT id, payload_json FROM event_queue WHERE event_id = ? ORDER BY id ASC LIMIT 1`, eventID).Scan(&id, &payloadJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, ErrNotFound
	}
	if err != nil {
		return 0, nil, err
	}
	var payload map[string]any
	_ = json.Unmarshal([]byte(payloadJSON), &payload)
	return id, payload, nil
}

func (s *Store) DeleteEventQueueItem(id int64) error {
	_, err := s.db.Exec(`DELETE FROM event_queue WHERE id = ?`, id)
	return err
}

func (s *Store) FlushEventQueue(eventID string) error {
	_, err := s.db.Exec(`DELETE FROM event_queue WHERE event_id = ?`, eventID)
	return err
}

func (s *Store) GetEventQueueCounts() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT event_id, COUNT(*) FROM event_queue GROUP BY event_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var eventID string
		var cnt int
		if err := rows.Scan(&eventID, &cnt); err != nil {
			return nil, err
		}
		counts[eventID] = cnt
	}
	return counts, rows.Err()
}
