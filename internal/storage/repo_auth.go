package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"cronicle-go/internal/model"
)

var ErrNotFound = errors.New("record not found")

// --- Users ---

func (s *Store) GetUser(username string) (*model.User, error) {
	norm := strings.ToLower(strings.TrimSpace(username))
	var u model.User
	var active int
	var privsJSON string
	err := s.db.QueryRow(`
		SELECT username, password_hash, full_name, email, active, privileges_json, created, modified
		FROM users WHERE username = ?`, norm,
	).Scan(&u.Username, &u.Password, &u.FullName, &u.Email, &active, &privsJSON, &u.Created, &u.Modified)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.Active = intToBool(active)
	_ = json.Unmarshal([]byte(privsJSON), &u.Privileges)
	if u.Privileges == nil {
		u.Privileges = map[string]int{}
	}
	return &u, nil
}

func (s *Store) ListUsers(offset, limit int) ([]model.User, int, error) {
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := `SELECT username, password_hash, full_name, email, active, privileges_json, created, modified FROM users ORDER BY username ASC`
	var rows *sql.Rows
	var err error
	if limit > 0 {
		rows, err = s.db.Query(query+` LIMIT ? OFFSET ?`, limit, offset)
	} else {
		rows, err = s.db.Query(query)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []model.User
	for rows.Next() {
		var u model.User
		var active int
		var privsJSON string
		if err := rows.Scan(&u.Username, &u.Password, &u.FullName, &u.Email, &active, &privsJSON, &u.Created, &u.Modified); err != nil {
			return nil, 0, err
		}
		u.Active = intToBool(active)
		_ = json.Unmarshal([]byte(privsJSON), &u.Privileges)
		if u.Privileges == nil {
			u.Privileges = map[string]int{}
		}
		list = append(list, u)
	}
	return list, total, rows.Err()
}

func (s *Store) CreateUser(u *model.User) error {
	u.Username = strings.ToLower(strings.TrimSpace(u.Username))
	now := time.Now().Unix()
	if u.Created == 0 {
		u.Created = now
	}
	u.Modified = now
	if u.Privileges == nil {
		u.Privileges = map[string]int{}
	}
	privsJSON, _ := json.Marshal(u.Privileges)
	_, err := s.db.Exec(`
		INSERT INTO users (username, password_hash, full_name, email, active, privileges_json, created, modified)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		u.Username, u.Password, u.FullName, u.Email, boolToInt(u.Active), string(privsJSON), u.Created, u.Modified,
	)
	return err
}

func (s *Store) UpdateUser(u *model.User) error {
	u.Username = strings.ToLower(strings.TrimSpace(u.Username))
	u.Modified = time.Now().Unix()
	if u.Privileges == nil {
		u.Privileges = map[string]int{}
	}
	privsJSON, _ := json.Marshal(u.Privileges)
	res, err := s.db.Exec(`
		UPDATE users SET password_hash = ?, full_name = ?, email = ?, active = ?, privileges_json = ?, modified = ?
		WHERE username = ?`,
		u.Password, u.FullName, u.Email, boolToInt(u.Active), string(privsJSON), u.Modified, u.Username,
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

func (s *Store) DeleteUser(username string) error {
	norm := strings.ToLower(strings.TrimSpace(username))
	res, err := s.db.Exec(`DELETE FROM users WHERE username = ?`, norm)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE username = ?`, norm)
	return nil
}

// --- Sessions ---

func (s *Store) CreateSession(sess *model.Session) error {
	_, err := s.db.Exec(`
		INSERT INTO sessions (id, username, created, expires_at, ip, user_agent)
		VALUES (?, ?, ?, ?, ?, ?)`,
		sess.ID, strings.ToLower(sess.Username), sess.Created, sess.ExpiresAt, sess.IP, sess.UserAgent,
	)
	return err
}

func (s *Store) GetSession(id string) (*model.Session, error) {
	var sess model.Session
	err := s.db.QueryRow(`
		SELECT id, username, created, expires_at, ip, user_agent FROM sessions WHERE id = ?`, id,
	).Scan(&sess.ID, &sess.Username, &sess.Created, &sess.ExpiresAt, &sess.IP, &sess.UserAgent)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &sess, nil
}

func (s *Store) DeleteSession(id string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}

func (s *Store) PruneExpiredSessions(now int64) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at < ?`, now)
	return err
}

// --- API Keys ---

func (s *Store) ListAPIKeys() ([]model.APIKey, error) {
	rows, err := s.db.Query(`
		SELECT id, key_value, title, description, active, privileges_json, username, created, modified
		FROM api_keys ORDER BY created DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.APIKey
	for rows.Next() {
		var k model.APIKey
		var active int
		var privsJSON string
		if err := rows.Scan(&k.ID, &k.Key, &k.Title, &k.Description, &active, &privsJSON, &k.Username, &k.Created, &k.Modified); err != nil {
			return nil, err
		}
		k.Active = intToBool(active)
		_ = json.Unmarshal([]byte(privsJSON), &k.Privileges)
		if k.Privileges == nil {
			k.Privileges = map[string]int{}
		}
		list = append(list, k)
	}
	return list, rows.Err()
}

func (s *Store) GetAPIKeyByID(id string) (*model.APIKey, error) {
	return s.scanAPIKey(s.db.QueryRow(`
		SELECT id, key_value, title, description, active, privileges_json, username, created, modified
		FROM api_keys WHERE id = ?`, id))
}

func (s *Store) GetAPIKeyBySecret(key string) (*model.APIKey, error) {
	return s.scanAPIKey(s.db.QueryRow(`
		SELECT id, key_value, title, description, active, privileges_json, username, created, modified
		FROM api_keys WHERE key_value = ?`, key))
}

func (s *Store) scanAPIKey(row *sql.Row) (*model.APIKey, error) {
	var k model.APIKey
	var active int
	var privsJSON string
	err := row.Scan(&k.ID, &k.Key, &k.Title, &k.Description, &active, &privsJSON, &k.Username, &k.Created, &k.Modified)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	k.Active = intToBool(active)
	_ = json.Unmarshal([]byte(privsJSON), &k.Privileges)
	if k.Privileges == nil {
		k.Privileges = map[string]int{}
	}
	return &k, nil
}

func (s *Store) CreateAPIKey(k *model.APIKey) error {
	if k.ID == "" {
		k.ID = s.NextID("k")
	}
	now := time.Now().Unix()
	k.Created = now
	k.Modified = now
	if k.Privileges == nil {
		k.Privileges = map[string]int{}
	}
	privsJSON, _ := json.Marshal(k.Privileges)
	_, err := s.db.Exec(`
		INSERT INTO api_keys (id, key_value, title, description, active, privileges_json, username, created, modified)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		k.ID, k.Key, k.Title, k.Description, boolToInt(k.Active), string(privsJSON), k.Username, k.Created, k.Modified,
	)
	return err
}

func (s *Store) UpdateAPIKey(k *model.APIKey) error {
	k.Modified = time.Now().Unix()
	if k.Privileges == nil {
		k.Privileges = map[string]int{}
	}
	privsJSON, _ := json.Marshal(k.Privileges)
	res, err := s.db.Exec(`
		UPDATE api_keys SET key_value = ?, title = ?, description = ?, active = ?, privileges_json = ?, modified = ?
		WHERE id = ?`,
		k.Key, k.Title, k.Description, boolToInt(k.Active), string(privsJSON), k.Modified, k.ID,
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

func (s *Store) DeleteAPIKey(id string) error {
	res, err := s.db.Exec(`DELETE FROM api_keys WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
