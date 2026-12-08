package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Per-API-key connection (account) access control (fase1-rbac, extends F-7).
//
// api_key_connection_access holds one row per (key, connection-id). It is the
// finest-grained access axis: a key can be scoped down to specific provider
// accounts rather than a whole provider or model. Same contract as
// api_key_model_access and api_key_combo_access: pure policy, never
// influences which connection serves a request beyond filtering the
// candidate set, never aliases one connection onto another.
//
// An empty result set means "no allowlist configured" and therefore allows
// every connection, so every key created before this feature keeps behaving
// exactly as it did before.

const connectionAccessTable = "api_key_connection_access"

// GetAllowedConnections returns the connection-id allowlist for one API key.
// The returned slice is empty (never nil) when the key has no allowlist,
// which callers read as "allow all".
func (r *Repo) GetAllowedConnections(apiKeyID string) ([]string, error) {
	if r == nil || r.db == nil || apiKeyID == "" {
		return []string{}, nil
	}
	rows, err := r.db.Query(
		`SELECT connection_id FROM `+connectionAccessTable+` WHERE api_key_id = ? ORDER BY connection_id`,
		apiKeyID,
	)
	if err != nil {
		return nil, fmt.Errorf("get allowed connections %s: %w", apiKeyID, err)
	}
	defer rows.Close()

	out := make([]string, 0, 8)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("get allowed connections %s: scan: %w", apiKeyID, err)
		}
		if id = strings.TrimSpace(id); id != "" {
			out = append(out, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get allowed connections %s: %w", apiKeyID, err)
	}
	return out, nil
}

// GetAllowedConnectionsForKeys returns the allowlist of every id in one
// query, so a dashboard listing of N keys costs 1 query instead of N
// (AGENTS.md §4.A). Keys without a row are present in the map with an empty
// slice, keeping the caller's "absent == allow all" rule uniform.
func (r *Repo) GetAllowedConnectionsForKeys(ids []string) (map[string][]string, error) {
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

	query := `SELECT api_key_id, connection_id FROM ` + connectionAccessTable +
		` WHERE api_key_id IN (` + strings.Join(placeholders, ",") + `) ORDER BY api_key_id, connection_id`
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get allowed connections for keys: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var keyID, connID string
		if err := rows.Scan(&keyID, &connID); err != nil {
			return nil, fmt.Errorf("get allowed connections for keys: scan: %w", err)
		}
		if connID = strings.TrimSpace(connID); connID != "" {
			out[keyID] = append(out[keyID], connID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get allowed connections for keys: %w", err)
	}
	return out, nil
}

// SetAllowedConnections replaces a key's connection allowlist in a single
// transaction: either the whole new list lands or none of it does. Passing an
// empty list clears the allowlist and restores the allow-everything default.
func (r *Repo) SetAllowedConnections(apiKeyID string, connectionIDs []string) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("set allowed connections %s: nil repo", apiKeyID)
	}
	if apiKeyID == "" {
		return fmt.Errorf("set allowed connections: empty apiKey id")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("set allowed connections %s: begin transaction: %w", apiKeyID, err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after a successful Commit

	if _, err := tx.Exec(`DELETE FROM `+connectionAccessTable+` WHERE api_key_id = ?`, apiKeyID); err != nil {
		return fmt.Errorf("set allowed connections %s: clear: %w", apiKeyID, err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	seen := make(map[string]bool, len(connectionIDs))
	for _, id := range connectionIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		if _, err := tx.Exec(
			`INSERT INTO `+connectionAccessTable+` (api_key_id, connection_id, created_at) VALUES (?, ?, ?)`,
			apiKeyID, id, now,
		); err != nil {
			return fmt.Errorf("set allowed connections %s: insert %q: %w", apiKeyID, id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set allowed connections %s: commit: %w", apiKeyID, err)
	}
	return nil
}

// HasAllowedConnectionsTable reports whether the per-key connection access
// table exists. A database created before this feature answers false, which
// keeps a missing table a "no allowlist" case instead of a startup failure.
func (r *Repo) HasAllowedConnectionsTable() bool {
	if r == nil || r.db == nil {
		return false
	}
	var name string
	err := r.db.QueryRow(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1`,
		connectionAccessTable,
	).Scan(&name)
	if err == sql.ErrNoRows {
		return false
	}
	return err == nil && name == connectionAccessTable
}
