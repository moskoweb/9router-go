//go:build integration

package integration

import (
	"testing"
)

// TestConnectionAccessNeverRoutesToExcludedConnection proves the fase1-rbac
// connection allowlist actually gates dispatch end to end: an API key scoped
// to connA must never be served by connB, even when connB has a higher pick
// priority and would otherwise win the round-robin/priority picker.
func TestConnectionAccessNeverRoutesToExcludedConnection(t *testing.T) {
	env := newEnv(t)
	upA := env.NewUpstream(t, chatCompletionResponder())
	upB := env.NewUpstream(t, chatCompletionResponder())

	// connB is priority 1 (picked first by default); connA is priority 2.
	// Without the allowlist, a plain priority/round-robin picker would prefer
	// connB.
	env.AddConnectionWithPriority(t, "conn-a", "deepseek", "DeepSeek A", upA, "sk-a", 2)
	env.AddConnectionWithPriority(t, "conn-b", "deepseek", "DeepSeek B", upB, "sk-b", 1)

	// Scope the seeded integration test key to conn-a only.
	if err := env.Repo.SetAllowedConnections("integration-key", []string{"conn-a"}); err != nil {
		t.Fatalf("SetAllowedConnections: %v", err)
	}

	for i := 0; i < 5; i++ {
		res := env.Post(t, "/v1/chat/completions", ChatBody("deepseek-chat", false))
		if res.Status != 200 {
			t.Fatalf("request %d: status = %d, body = %s", i, res.Status, truncate(res.Body))
		}
	}

	if got := upB.Count(); got != 0 {
		t.Fatalf("connB received %d requests; a key scoped to connA must never reach connB regardless of priority", got)
	}
	if got := upA.Count(); got == 0 {
		t.Fatal("connA received no requests; the restricted key could not dispatch at all")
	}
}

// TestConnectionAccessEmptyAllowlistKeepsPriorityBehavior is the regression
// companion: a key WITHOUT a connection allowlist must keep behaving exactly
// as it did before this feature — the higher-priority connection wins.
func TestConnectionAccessEmptyAllowlistKeepsPriorityBehavior(t *testing.T) {
	env := newEnv(t)
	upA := env.NewUpstream(t, chatCompletionResponder())
	upB := env.NewUpstream(t, chatCompletionResponder())

	env.AddConnectionWithPriority(t, "conn-a", "deepseek", "DeepSeek A", upA, "sk-a", 2)
	env.AddConnectionWithPriority(t, "conn-b", "deepseek", "DeepSeek B", upB, "sk-b", 1)

	res := env.Post(t, "/v1/chat/completions", ChatBody("deepseek-chat", false))
	if res.Status != 200 {
		t.Fatalf("status = %d, body = %s", res.Status, truncate(res.Body))
	}

	if got := upB.Count(); got == 0 {
		t.Fatal("an unrestricted key must keep using the priority picker; connB (priority 1) received no requests")
	}
}
