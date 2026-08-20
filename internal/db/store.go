package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

const (
	SettingDefaultAction = "default_action"
	DefaultActionDeny    = "deny"
	DefaultActionAllow   = "allow"
)

type RuleAction string

const (
	RuleActionAllow RuleAction = "allow"
	RuleActionDeny  RuleAction = "deny"
)

type Rule struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Action    RuleAction `json:"action"`
	Position  int        `json:"position"`
	Enabled   bool       `json:"enabled"`
	Patterns  []string   `json:"patterns"`
	CreatedAt time.Time  `json:"created_at"`
}

type Settings struct {
	DefaultAction string `json:"default_action"`
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	s := &Store{db: conn}
	if err := s.migrate(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    action TEXT NOT NULL CHECK(action IN ('allow', 'deny')),
    position INTEGER NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    name TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS rule_patterns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    rule_id INTEGER NOT NULL REFERENCES rules(id) ON DELETE CASCADE,
    pattern TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    UNIQUE(rule_id, pattern)
);

CREATE INDEX IF NOT EXISTS idx_rules_position ON rules(position);
CREATE INDEX IF NOT EXISTS idx_rule_patterns_rule_id ON rule_patterns(rule_id);

CREATE TABLE IF NOT EXISTS auth_lockouts (
    ip TEXT PRIMARY KEY,
    failures INTEGER NOT NULL DEFAULT 0,
    locked_until DATETIME
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	if err := s.migrateRulesName(); err != nil {
		return err
	}
	return s.ensureDefaultSettings()
}

func (s *Store) migrateRulesName() error {
	rows, err := s.db.Query(`PRAGMA table_info(rules)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	hasComment, hasName := false, false
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull int
		var dfltValue sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
			return err
		}
		switch name {
		case "comment":
			hasComment = true
		case "name":
			hasName = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if hasComment && !hasName {
		_, err = s.db.Exec(`ALTER TABLE rules RENAME COLUMN comment TO name`)
		return err
	}
	if !hasName {
		_, err = s.db.Exec(`ALTER TABLE rules ADD COLUMN name TEXT NOT NULL DEFAULT ''`)
		return err
	}
	return nil
}

func (s *Store) ensureDefaultSettings() error {
	_, err := s.db.Exec(`
INSERT OR IGNORE INTO settings (key, value) VALUES (?, ?)`,
		SettingDefaultAction, DefaultActionDeny,
	)
	return err
}

func (s *Store) GetSettings() (*Settings, error) {
	defaultAction, err := s.getSetting(SettingDefaultAction)
	if err != nil {
		return nil, err
	}
	return &Settings{DefaultAction: defaultAction}, nil
}

func (s *Store) UpdateSettings(settings Settings) error {
	if settings.DefaultAction != DefaultActionAllow && settings.DefaultAction != DefaultActionDeny {
		return fmt.Errorf("default_action must be allow or deny")
	}
	_, err := s.db.Exec(`
INSERT INTO settings (key, value) VALUES (?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		SettingDefaultAction, settings.DefaultAction,
	)
	return err
}

func (s *Store) getSetting(key string) (string, error) {
	var value string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err != nil {
		return "", err
	}
	return value, nil
}

func (s *Store) ListRules() ([]Rule, error) {
	rules, _, err := s.ListRulesPage(0, 0)
	return rules, err
}

func (s *Store) ListRulesPage(offset, limit int) ([]Rule, int, error) {
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM rules`).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
SELECT id, name, action, position, enabled, created_at
FROM rules ORDER BY position, id`
	args := []any{}
	if limit > 0 {
		query += ` LIMIT ? OFFSET ?`
		args = append(args, limit, offset)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var rules []Rule
	for rows.Next() {
		r, err := scanRule(rows)
		if err != nil {
			return nil, 0, err
		}
		patterns, err := s.listPatterns(r.ID)
		if err != nil {
			return nil, 0, err
		}
		r.Patterns = patterns
		rules = append(rules, r)
	}
	return rules, total, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRule(row scanner) (Rule, error) {
	var r Rule
	var enabled int
	var action string
	err := row.Scan(&r.ID, &r.Name, &action, &r.Position, &enabled, &r.CreatedAt)
	if err != nil {
		return r, err
	}
	r.Action = RuleAction(action)
	r.Enabled = enabled == 1
	return r, nil
}

func (s *Store) listPatterns(ruleID int64) ([]string, error) {
	rows, err := s.db.Query(`
SELECT pattern FROM rule_patterns WHERE rule_id = ? ORDER BY position, id`, ruleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patterns []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		patterns = append(patterns, p)
	}
	return patterns, rows.Err()
}

func (s *Store) GetRule(id int64) (*Rule, error) {
	row := s.db.QueryRow(`
SELECT id, name, action, position, enabled, created_at FROM rules WHERE id = ?`, id)
	r, err := scanRule(row)
	if err != nil {
		return nil, err
	}
	patterns, err := s.listPatterns(id)
	if err != nil {
		return nil, err
	}
	r.Patterns = patterns
	return &r, nil
}

func (s *Store) nextPosition() (int, error) {
	var max sql.NullInt64
	err := s.db.QueryRow(`SELECT MAX(position) FROM rules`).Scan(&max)
	if err != nil {
		return 0, err
	}
	if !max.Valid {
		return 0, nil
	}
	return int(max.Int64) + 1, nil
}

func (s *Store) CreateRule(action RuleAction, patterns []string, name string) (*Rule, error) {
	pos, err := s.nextPosition()
	if err != nil {
		return nil, err
	}
	return s.createRuleAt(action, patterns, pos, name)
}

func (s *Store) createRuleAt(action RuleAction, patterns []string, position int, name string) (*Rule, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	id, err := insertRule(tx, action, position, name)
	if err != nil {
		return nil, err
	}
	if err := insertPatterns(tx, id, patterns); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetRule(id)
}

func insertRule(tx *sql.Tx, action RuleAction, position int, name string) (int64, error) {
	res, err := tx.Exec(`
INSERT INTO rules (action, position, enabled, name) VALUES (?, ?, 1, ?)`,
		action, position, name,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func insertPatterns(tx *sql.Tx, ruleID int64, patterns []string) error {
	for i, p := range patterns {
		if _, err := tx.Exec(`
INSERT INTO rule_patterns (rule_id, pattern, position) VALUES (?, ?, ?)`,
			ruleID, p, i,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) UpdateRule(id int64, action *RuleAction, patterns *[]string, enabled *bool, name *string) (*Rule, error) {
	current, err := s.GetRule(id)
	if err != nil {
		return nil, err
	}
	if action != nil {
		current.Action = *action
	}
	if enabled != nil {
		current.Enabled = *enabled
	}
	if name != nil {
		current.Name = *name
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	enabledVal := 0
	if current.Enabled {
		enabledVal = 1
	}
	res, err := tx.Exec(`
UPDATE rules SET action = ?, enabled = ?, name = ? WHERE id = ?`,
		current.Action, enabledVal, current.Name, id,
	)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, sql.ErrNoRows
	}

	if patterns != nil {
		if _, err := tx.Exec(`DELETE FROM rule_patterns WHERE rule_id = ?`, id); err != nil {
			return nil, err
		}
		if err := insertPatterns(tx, id, *patterns); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetRule(id)
}

func (s *Store) MoveRuleToPosition(id int64, newPosition int) error {
	rules, err := s.ListRules()
	if err != nil {
		return err
	}
	if len(rules) == 0 {
		return sql.ErrNoRows
	}

	var target *Rule
	rest := make([]Rule, 0, len(rules)-1)
	for i := range rules {
		if rules[i].ID == id {
			target = &rules[i]
			continue
		}
		rest = append(rest, rules[i])
	}
	if target == nil {
		return sql.ErrNoRows
	}

	if newPosition < 0 {
		newPosition = 0
	}
	if newPosition > len(rest) {
		newPosition = len(rest)
	}

	ordered := make([]int64, 0, len(rules))
	for i := 0; i < newPosition; i++ {
		ordered = append(ordered, rest[i].ID)
	}
	ordered = append(ordered, target.ID)
	for i := newPosition; i < len(rest); i++ {
		ordered = append(ordered, rest[i].ID)
	}
	return s.ReorderRules(ordered)
}

func (s *Store) DeleteRule(id int64) error {
	res, err := s.db.Exec(`DELETE FROM rules WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) ReorderRules(ids []int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for i, id := range ids {
		res, err := tx.Exec(`UPDATE rules SET position = ? WHERE id = ?`, i, id)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return sql.ErrNoRows
		}
	}
	return tx.Commit()
}

func (s *Store) LoadPolicy() ([]Rule, error) {
	return s.ListRules()
}

func (s *Store) IsIPLocked(ip string) (bool, *time.Time, error) {
	var lockedUntil sql.NullTime
	err := s.db.QueryRow(
		`SELECT locked_until FROM auth_lockouts WHERE ip = ?`,
		ip,
	).Scan(&lockedUntil)
	if err == sql.ErrNoRows {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	if !lockedUntil.Valid {
		return false, nil, nil
	}
	if time.Now().Before(lockedUntil.Time) {
		t := lockedUntil.Time
		return true, &t, nil
	}
	_, err = s.db.Exec(`DELETE FROM auth_lockouts WHERE ip = ?`, ip)
	return false, nil, err
}

func (s *Store) RecordAuthFailure(ip string, maxAttempts int, lockoutDuration time.Duration) (locked bool, attemptsLeft int, lockedUntil *time.Time, err error) {
	now := time.Now().UTC()
	var failures int
	var until sql.NullTime
	err = s.db.QueryRow(
		`SELECT failures, locked_until FROM auth_lockouts WHERE ip = ?`,
		ip,
	).Scan(&failures, &until)
	if err != nil && err != sql.ErrNoRows {
		return false, 0, nil, err
	}
	if err == sql.ErrNoRows {
		failures = 0
	}

	if until.Valid && now.Before(until.Time) {
		t := until.Time
		return true, 0, &t, nil
	}

	failures++
	if failures >= maxAttempts {
		lockUntil := now.Add(lockoutDuration).UTC()
		_, err = s.db.Exec(`
INSERT INTO auth_lockouts (ip, failures, locked_until) VALUES (?, ?, ?)
ON CONFLICT(ip) DO UPDATE SET failures = excluded.failures, locked_until = excluded.locked_until`,
			ip, failures, lockUntil,
		)
		if err != nil {
			return false, 0, nil, err
		}
		return true, 0, &lockUntil, nil
	}

	_, err = s.db.Exec(`
INSERT INTO auth_lockouts (ip, failures, locked_until) VALUES (?, ?, NULL)
ON CONFLICT(ip) DO UPDATE SET failures = excluded.failures, locked_until = NULL`,
		ip, failures,
	)
	if err != nil {
		return false, 0, nil, err
	}
	return false, maxAttempts - failures, nil, nil
}

func (s *Store) ResetAuthFailures(ip string) error {
	_, err := s.db.Exec(`DELETE FROM auth_lockouts WHERE ip = ?`, ip)
	return err
}
