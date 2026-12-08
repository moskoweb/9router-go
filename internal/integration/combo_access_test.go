//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// TestComboAccessDeniesUnlistedCombo proves the fase1-rbac combo allowlist
// gates dispatch end to end: a key restricted to one combo name gets a 403
// for any other combo, before any member is tried.
func TestComboAccessDeniesUnlistedCombo(t *testing.T) {
	env, upstream := newProviderEnv(t)
	env.AddCombo(t, "combo-1", "allowed-combo", []string{"deepseek/deepseek-chat"})
	env.AddCombo(t, "combo-2", "blocked-combo", []string{"deepseek/deepseek-chat"})

	if err := env.Repo.SetAllowedCombos("integration-key", []string{"allowed-combo"}); err != nil {
		t.Fatalf("SetAllowedCombos: %v", err)
	}

	denied := env.Post(t, "/v1/chat/completions", ChatBody("blocked-combo", false))
	if denied.Status != http.StatusForbidden {
		t.Fatalf("blocked-combo status = %d, want 403, body = %s", denied.Status, truncate(denied.Body))
	}
	if upstream.Count() != 0 {
		t.Fatalf("a denied combo must never reach upstream; got %d requests", upstream.Count())
	}

	allowed := env.Post(t, "/v1/chat/completions", ChatBody("allowed-combo", false))
	if allowed.Status != http.StatusOK {
		t.Fatalf("allowed-combo status = %d, want 200, body = %s", allowed.Status, truncate(allowed.Body))
	}
	if upstream.Count() == 0 {
		t.Fatal("the allowed combo must reach upstream")
	}
}
