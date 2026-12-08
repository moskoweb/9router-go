package dashboard

import (
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"

	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/log"
)

// Per-API-key combo access control (fase1-rbac) — dashboard surface.
//
// Sibling of apikeys_models.go: same read-through-one-store contract, applied
// to combo names instead of model patterns. There is no glob/deny syntax
// here (see internal/handlers/chat/combo_access.go), so the stored list and
// the published list are the same thing — no bridging shape is needed the
// way apikeys_access.go bridges the model pattern language.

// HandleGetApiKeyCombos handles GET /api/keys/{id}/combos.
// Returns the key's combo allowlist. An empty list means "no allowlist",
// which the chat gate reads as allow-everything.
func (h *DashboardHandler) HandleGetApiKeyCombos(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
		return
	}

	allowed, err := h.Repo.GetAllowedCombos(id)
	if err != nil {
		log.Error("apikeys", "read combo allowlist failed", "error", err, "id", id)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to read combo allowlist")
		return
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":     id,
		"combos": allowed,
	})
}

// HandleSetApiKeyCombos handles PUT /api/keys/{id}/combos.
// Replaces the allowlist in one transaction. Accepts either
// {"combos": ["a", "b"]} or a bare ["a", "b"] body. An empty list clears the
// allowlist and restores the allow-everything default.
func (h *DashboardHandler) HandleSetApiKeyCombos(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
		return
	}

	// Same existence check as HandleSetApiKeyModels: the allowlist table has
	// no foreign key, so a write for an unknown id would commit cleanly
	// while reporting success for a key that does not exist.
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

	allowed, err := parseComboAllowlist(body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.Repo.SetAllowedCombos(id, allowed); err != nil {
		log.Error("apikeys", "write combo allowlist failed", "error", err, "id", id)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to save combo allowlist")
		return
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"id":     id,
		"combos": allowed,
	})
}

// parseComboAllowlist accepts the wrapped and the bare array form, same shape
// contract as parseModelAllowlist. Entries are trimmed and blanks dropped;
// the repository de-duplicates the rest against the (api_key_id, combo_name)
// primary key.
func parseComboAllowlist(body []byte) ([]string, error) {
	if len(body) == 0 {
		return []string{}, nil
	}

	var wrapped struct {
		Combos []string `json:"combos"`
	}
	if err := json.Unmarshal(body, &wrapped); err == nil && wrapped.Combos != nil {
		return validateComboAllowlist(cleanModelPatterns(wrapped.Combos))
	}

	var bare []string
	if err := json.Unmarshal(body, &bare); err != nil {
		return nil, fmt.Errorf("combos must be a string array")
	}
	return validateComboAllowlist(cleanModelPatterns(bare))
}

// validateComboAllowlist applies the same bound as validateModelAllowlist: a
// restriction is matched against every dispatched combo name on every
// request, so an unbounded list is a load one dashboard call can set up.
func validateComboAllowlist(combos []string) ([]string, error) {
	if len(combos) > maxAllowlistEntries {
		return nil, fmt.Errorf("too many combo names: %d, maximum is %d", len(combos), maxAllowlistEntries)
	}
	for _, c := range combos {
		if len(c) > maxAllowlistEntryLength {
			return nil, fmt.Errorf("combo name exceeds %d characters: %q", maxAllowlistEntryLength, truncateForError(c))
		}
	}
	return combos, nil
}
