package chat

import (
	"context"

	"9router/proxy/internal/log"
	"9router/proxy/internal/models"
)

// Per-API-key connection (account) access control (fase1-rbac, extends F-7).
//
// This is the finest-grained axis below combo and model access: a key can be
// scoped down to specific provider accounts rather than a whole provider or
// model. Same pure-policy contract as the model and combo gates: it only
// narrows the candidate connection set the dispatch picker (round-robin,
// priority, session affinity, expiry-first) sees, it never changes which
// provider a request targets and never aliases one connection onto another.
//
// An empty allowlist means "no restriction configured" and therefore allows
// every connection, so every key minted before this feature keeps behaving
// exactly as it did before.

// effectiveAllowedConnections is the ONE loader a key's connection allowlist
// passes through. A nil key (no API-key middleware on the route) returns an
// empty, unrestricted answer. A storage failure degrades fail-closed: the
// caller must read a non-nil error as "deny everything", never as "allow
// everything" — same contract as effectiveAllowedModels/effectiveAllowedCombos.
func (h *ChatHandler) effectiveAllowedConnections(key *models.APIKey) ([]string, error) {
	if h == nil || key == nil || key.ID == "" {
		return nil, nil
	}
	if h.Repo == nil {
		log.Error("chat", "nil repo, fail-closed", "apiKeyId", key.ID)
		return nil, &ErrPolicyUnavailable{Message: "Policy service temporarily unavailable"}
	}
	allowed, err := h.Repo.GetAllowedConnections(key.ID)
	if err != nil {
		log.Error("chat", "connection allowlist read failed, fail-closed", "error", err, "apiKeyId", key.ID)
		return nil, &ErrPolicyUnavailable{Message: "Policy service temporarily unavailable"}
	}
	return allowed, nil
}

// filterConnectionsByAccess narrows conns to the ones the calling key may
// use. An empty allowlist (no restriction configured) returns conns
// unchanged — every key minted before this feature keeps seeing every
// connection its provider/model/combo policy already allows.
//
// Fail-closed on a storage error: the returned slice is empty, never the
// unfiltered list, so a caller that forwards the error up (as every dispatch
// call site here does) cannot be left holding a connection set it never
// meant to grant just because the policy read failed. A nil key is the
// no-API-key-middleware case and is treated as unrestricted, matching every
// other access gate in this package.
func (h *ChatHandler) filterConnectionsByAccess(key *models.APIKey, conns []*models.ProviderConnection) ([]*models.ProviderConnection, error) {
	allowed, err := h.effectiveAllowedConnections(key)
	if err != nil {
		return []*models.ProviderConnection{}, err
	}
	if len(allowed) == 0 {
		return conns, nil
	}
	allowSet := make(map[string]bool, len(allowed))
	for _, id := range allowed {
		allowSet[id] = true
	}
	out := make([]*models.ProviderConnection, 0, len(conns))
	for _, c := range conns {
		if c != nil && allowSet[c.ID] {
			out = append(out, c)
		}
	}
	return out, nil
}

// eligibleConnectionsForRequest is ProviderConnectionsForRequest plus this
// request's connection-access policy, and the ONE point every chat dispatch
// call site in this package goes through instead of the raw repo call.
//
// The two cannot be allowed to drift: a health-check or a scoring pass
// (comboEntrySendable, the expiry-first/tokenmaxxing scorers) that saw the
// unfiltered list while the real picker (getBestConnectionWithContext)
// filtered it would compute a "last sendable entry" or a quota ranking that
// includes a connection the key can never actually be routed to — exactly
// the account-pinned regression this gate exists to prevent (a key scoped to
// connA must never be served by connB, no matter connB's priority).
//
// The key travels on ctx (requestKeyFromContext), matching every other
// access gate in this package, so call sites that today hold only a context
// need no new parameter.
//
// Dashboard and admin reads call h.Repo.ProviderConnectionsForRequest (or
// GetProviderConnections) directly and are deliberately NOT routed through
// here: an operator's connection list must show every connection regardless
// of which client key, if any, is making the dashboard request.
func (h *ChatHandler) eligibleConnectionsForRequest(ctx context.Context, provider string, activeOnly bool) ([]*models.ProviderConnection, error) {
	conns, err := h.Repo.ProviderConnectionsForRequest(ctx, provider, activeOnly)
	if err != nil {
		return conns, err
	}
	return h.filterConnectionsByAccess(requestKeyFromContext(ctx), conns)
}
