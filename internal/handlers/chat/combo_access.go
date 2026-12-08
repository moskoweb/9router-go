package chat

import (
	"errors"
	"net/http"
	"strings"

	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/log"
	"9router/proxy/internal/models"
)

// Per-API-key combo access control (fase1-rbac, extends F-7's model gate).
//
// Same invariant as access.go: there is exactly ONE loader
// (effectiveAllowedCombos) and ONE decision function (checkComboAccess). A
// key that cannot see a combo must not be able to dispatch it either, so the
// combo fallback entrypoints call this gate before handleComboFallback /
// handleMessagesComboFallback ever iterate the combo's member list.
//
// Unlike model access, this gate does not reuse modelAllowed's glob/deny
// matcher. A combo is addressed by its exact stored name — there is no
// "provider/model" dual spelling to reconcile, and no established operator
// use case for excluding one combo by pattern while allowing the rest by
// glob. A plain membership check is the smaller mechanism that meets the
// requirement (AGENTS.md §4.G): if a glob/deny combo policy is ever
// requested, parseAllowRules/modelAllowed can be lifted here unchanged, since
// both operate on plain string slices.

// ErrComboNotAllowed is the typed 403 the handlers translate. Distinct from
// ErrModelNotAllowed so the client-facing message can name the combo
// specifically rather than reusing the model message verbatim.
type ErrComboNotAllowed struct {
	Combo string
}

func (e *ErrComboNotAllowed) Error() string {
	return "combo not permitted for this API key: " + e.Combo
}

// IsComboNotAllowed reports whether err is the typed access denial.
func IsComboNotAllowed(err error) bool {
	var target *ErrComboNotAllowed
	return errors.As(err, &target)
}

// effectiveAllowedCombos is the ONE loader a key's combo allowlist passes
// through. An empty result means "no allowlist configured" and allows every
// combo, which is what keeps every key minted before this feature behaving
// exactly as it did. A nil key (no API-key middleware on the route) also
// returns empty. A storage failure degrades fail-closed with
// ErrPolicyUnavailable (503) rather than failing open — same contract as
// effectiveAllowedModels.
func (h *ChatHandler) effectiveAllowedCombos(key *models.APIKey) ([]string, error) {
	if h == nil || key == nil || key.ID == "" {
		return nil, nil
	}
	if h.Repo == nil {
		log.Error("chat", "nil repo, fail-closed", "apiKeyId", key.ID)
		return nil, &ErrPolicyUnavailable{Message: "Policy service temporarily unavailable"}
	}
	patterns, err := h.Repo.GetAllowedCombos(key.ID)
	if err != nil {
		log.Error("chat", "combo allowlist read failed, fail-closed", "error", err, "apiKeyId", key.ID)
		return nil, &ErrPolicyUnavailable{Message: "Policy service temporarily unavailable"}
	}
	return patterns, nil
}

// checkComboAccess is the dispatch gate for one combo name. An empty
// comboName is a no-op (the caller is not dispatching a combo at all). A nil
// key — no API-key middleware on the route — allows everything, matching
// checkModelAccess's contract.
func (h *ChatHandler) checkComboAccess(key *models.APIKey, comboName string) error {
	comboName = strings.TrimSpace(comboName)
	if comboName == "" {
		return nil
	}
	allowed, err := h.effectiveAllowedCombos(key)
	if err != nil {
		return err
	}
	if len(allowed) == 0 {
		return nil
	}
	for _, c := range allowed {
		if c == comboName {
			return nil
		}
	}
	return &ErrComboNotAllowed{Combo: comboName}
}

// writeComboAccessError maps a gate error onto the wire, mirroring
// writeModelAccessError's status mapping: a policy failure is 503, a typed
// denial is 403, anything else is a 400.
func writeComboAccessError(w http.ResponseWriter, err error) {
	if IsPolicyUnavailable(err) {
		handlerutil.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{
			"error": map[string]string{
				"message": "Policy service temporarily unavailable",
				"type":    "api_error",
				"code":    "policy_unavailable",
			},
		})
		return
	}
	var denied *ErrComboNotAllowed
	if errors.As(err, &denied) {
		handlerutil.WriteJSONError(w, http.StatusForbidden,
			`This API key is not allowed to use combo "`+denied.Combo+`"`)
		return
	}
	handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
}

// enforceComboAccess runs the combo gate for the calling key and writes the
// response itself when the request must not proceed. It reports whether
// dispatch may continue. Every combo dispatch entrypoint calls this before
// iterating the combo's member list — before handleComboFallback /
// handleMessagesComboFallback ever tries a model.
func (h *ChatHandler) enforceComboAccess(w http.ResponseWriter, key *models.APIKey, comboName string) bool {
	err := h.checkComboAccess(key, comboName)
	if err == nil {
		return true
	}
	if IsComboNotAllowed(err) {
		log.Info("chat", "combo denied by api key allowlist", "combo", comboName)
	}
	writeComboAccessError(w, err)
	return false
}
