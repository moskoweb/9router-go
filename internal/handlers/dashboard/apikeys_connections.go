package dashboard

import (
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"

	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/log"
)

// Per-API-key connection (account) access control (fase1-rbac) — dashboard
// surface. Sibling of apikeys_models.go and apikeys_combos.go: same
// read-through-one-store contract, applied to connection ids — the finest
// granularity of the three axes.

// HandleGetApiKeyConnections handles GET /api/keys/{id}/connections.
// Returns the key's connection allowlist. An empty list means "no
// allowlist", which the chat gate reads as allow-every-connection.
func (h *DashboardHandler) HandleGetApiKeyConnections(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
		return
	}

	allowed, err := h.Repo.GetAllowedConnections(id)
	if err != nil {
		log.Error("apikeys", "read connection allowlist failed", "error", err, "id", id)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to read connection allowlist")
		return
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":          id,
		"connections": allowed,
	})
}

// HandleSetApiKeyConnections handles PUT /api/keys/{id}/connections.
// Replaces the allowlist in one transaction. Accepts either
// {"connections": ["id-a", "id-b"]} or a bare ["id-a", "id-b"] body. An
// empty list clears the allowlist and restores the allow-everything default.
func (h *DashboardHandler) HandleSetApiKeyConnections(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
		return
	}

	existing, err := h.Repo.GetApiKeyByID(id)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "api key not found")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read request body")
		return
	}
	defer r.Body.Close()

	allowed, err := parseConnectionAllowlist(body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.Repo.SetAllowedConnections(id, allowed); err != nil {
		log.Error("apikeys", "write connection allowlist failed", "error", err, "id", id)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to save connection allowlist")
		return
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status":      "ok",
		"id":          id,
		"connections": allowed,
	})
}

// parseConnectionAllowlist mirrors parseComboAllowlist's shape contract.
func parseConnectionAllowlist(body []byte) ([]string, error) {
	if len(body) == 0 {
		return []string{}, nil
	}

	var wrapped struct {
		Connections []string `json:"connections"`
	}
	if err := json.Unmarshal(body, &wrapped); err == nil && wrapped.Connections != nil {
		return validateConnectionAllowlist(cleanModelPatterns(wrapped.Connections))
	}

	var bare []string
	if err := json.Unmarshal(body, &bare); err != nil {
		return nil, fmt.Errorf("connections must be a string array")
	}
	return validateConnectionAllowlist(cleanModelPatterns(bare))
}

// validateConnectionAllowlist applies the same bound as the model and combo
// allowlists.
func validateConnectionAllowlist(connIDs []string) ([]string, error) {
	if len(connIDs) > maxAllowlistEntries {
		return nil, fmt.Errorf("too many connection ids: %d, maximum is %d", len(connIDs), maxAllowlistEntries)
	}
	for _, id := range connIDs {
		if len(id) > maxAllowlistEntryLength {
			return nil, fmt.Errorf("connection id exceeds %d characters: %q", maxAllowlistEntryLength, truncateForError(id))
		}
	}
	return connIDs, nil
}
