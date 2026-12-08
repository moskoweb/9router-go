package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Per-API-key combo access control (fase1-rbac, extends F-7).
//
// api_key_combo_access holds one row per (key, combo-name). It is pure
// policy, same contract as api_key_model_access: it never influences combo
// routing, never aliases one combo onto another.
//
// An empty result set means "no allowlist configured" and therefore allows
// every combo, so every key created before this feature keeps behaving
// exactly as it did before.
//
// Combos are keyed by name, not by a separate numeric id: GetComboByName is
// the address every call site (resolveModelEntry, the combo fallback loops,
// the dashboard) already uses to reach a combo, and combo.ID is never typed
// by an operator or a client. Keying this table on combo.ID would mean an
// extra GetComboByName/GetComboById round trip just to translate a client's
// requested name into the id this table expects, on every single enforcement
// check. combo.Name is already unique (GetComboByName does `LIMIT 1` assuming
// one row), so it is a stable, collision-free key.

const comboAccessTable = "api_key_combo_access"

// GetAllowedCombos returns the combo-name allowlist for one API key. The
// returned slice is empty (never nil) when the key has no allowlist, which
// callers read as "allow all".
func (r *Repo) GetAllowedCombos(apiKeyID string) ([]string, error) {
	if r == nil || r.db == nil || apiKeyID == "" {
		return []string{}, nil
	}
	rows, err := r.db.Query(
		`SELECT combo_name FROM `+comboAccessTable+` WHERE api_key_id = ? ORDER BY combo_name`,
		apiKeyID,
	)
	if err != nil {
		return nil, fmt.Errorf("get allowed combos %s: %w", apiKeyID, err)
	}
	defer rows.Close()

	out := make([]string, 0, 8)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("get allowed combos %s: scan: %w", apiKeyID, err)
		}
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get allowed combos %s: %w", apiKeyID, err)
	}
	return out, nil
}

// GetAllowedCombosForKeys returns the allowlist of every id in one query, so a
// dashboard listing of N keys costs 1 query instead of N (AGENTS.md §4.A).
// Keys without a row are present in the map with an empty slice, keeping the
// caller's "absent == allow all" rule uniform.
func (r *Repo) GetAllowedCombosForKeys(ids []string) (map[string][]string, error) {
	out := make(map[string][]string, len(ids))
	if r == nil || r.db == nil || len(ids) == 0 {
		return out, nil
	}

	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out[id] = []string{}
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	if len(placeholders) == 0 {
		return out, nil
	}

	query := `SELECT api_key_id, combo_name FROM ` + comboAccessTable +
		` WHERE api_key_id IN (` + strings.Join(placeholders, ",") + `) ORDER BY api_key_id, combo_name`
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get allowed combos for keys: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var keyID, name string
		if err := rows.Scan(&keyID, &name); err != nil {
			return nil, fmt.Errorf("get allowed combos for keys: scan: %w", err)
		}
		if name = strings.TrimSpace(name); name != "" {
			out[keyID] = append(out[keyID], name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get allowed combos for keys: %w", err)
	}
	return out, nil
}

// SetAllowedCombos replaces a key's combo allowlist in a single transaction:
// either the whole new list lands or none of it does. Passing an empty list
// clears the allowlist and restores the allow-everything default.
func (r *Repo) SetAllowedCombos(apiKeyID string, combos []string) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("set allowed combos %s: nil repo", apiKeyID)
	}
	if apiKeyID == "" {
		return fmt.Errorf("set allowed combos: empty apiKey id")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("set allowed combos %s: begin transaction: %w", apiKeyID, err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after a successful Commit

	if _, err := tx.Exec(`DELETE FROM `+comboAccessTable+` WHERE api_key_id = ?`, apiKeyID); err != nil {
		return fmt.Errorf("set allowed combos %s: clear: %w", apiKeyID, err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	seen := make(map[string]bool, len(combos))
	for _, c := range combos {
		c = strings.TrimSpace(c)
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		if _, err := tx.Exec(
			`INSERT INTO `+comboAccessTable+` (api_key_id, combo_name, created_at) VALUES (?, ?, ?)`,
			apiKeyID, c, now,
		); err != nil {
			return fmt.Errorf("set allowed combos %s: insert %q: %w", apiKeyID, c, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set allowed combos %s: commit: %w", apiKeyID, err)
	}
	return nil
}

// HasAllowedCombosTable reports whether the per-key combo access table
// exists. A database created before this feature answers false, which keeps
// a missing table a "no allowlist" case instead of a startup failure.
func (r *Repo) HasAllowedCombosTable() bool {
	if r == nil || r.db == nil {
		return false
	}
	var name string
	err := r.db.QueryRow(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1`,
		comboAccessTable,
	).Scan(&name)
	if err == sql.ErrNoRows {
		return false
	}
	return err == nil && name == comboAccessTable
}
