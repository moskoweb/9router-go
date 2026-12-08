//go:build integration

package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	"9router/proxy/internal/db"
)

// TestExpiryUrgencyRotation_DispatchesToTheMostUrgentAccountFirst proves that
// the "expiry-urgency" rotation strategy changes which account the gateway
// actually dials for an ORDINARY (non-combo) chat request, not merely how a
// connection list is displayed.
//
// Two deepseek connections are seeded behind two separate fake upstreams: one
// reporting a 7-day quota that is both low AND resets imminently (the account
// that must burn its remaining quota fastest, per hour, to avoid throwing it
// away at the reset — the exact ScoreExpiryFirstQuotas formula this strategy
// reuses from expiry_first.go), and one reporting an abundant 7-day quota that
// resets far in the future. With the provider's rotation strategy set to
// "expiry-urgency", the FIRST plain chat request (not a combo) must reach the
// urgent account's fake upstream, never the healthy one's — proving the new
// strategy participates in the real getBestConnectionWithContext dispatch path
// (connections.go) and is not just a display-sort parameter on
// GET /api/providers/client.
func TestExpiryUrgencyRotation_DispatchesToTheMostUrgentAccountFirst(t *testing.T) {
	env := newEnv(t)

	urgentUpstream := env.NewUpstream(t, chatCompletionResponder())
	healthyUpstream := env.NewUpstream(t, chatCompletionResponder())

	now := time.Now().UTC()
	// Urgent: only 5% of the 7-day quota left, resetting in 15 minutes.
	// score = usable/hours = 0.05/0.25 (minHours floor) = 0.2
	urgentReset := now.Add(15 * time.Minute).Format(time.RFC3339)
	// Healthy: 90% left, resetting in 100 hours.
	// score = usable/hours = 0.90/100 = 0.009
	// 0.2 > 0.009, so the urgent account must be picked first.
	healthyReset := now.Add(100 * time.Hour).Format(time.RFC3339)

	// resolveProviderTokenmaxxingQuotas/ParseConnectionQuotaWindows reads
	// data.quotas off the stored connection row; CreateProviderConnectionFull
	// is used directly (instead of env.AddConnection) so the quotas blob can
	// ride alongside baseUrl in the same payload.
	urgentData := fmt.Sprintf(
		`{"apiKey":"sk-urgent","baseUrl":%q,"quotas":{"weekly (7d)":{"remainingPercentage":5,"resetAt":%q}}}`,
		urgentUpstream.URL+"/chat/completions", urgentReset,
	)
	healthyData := fmt.Sprintf(
		`{"apiKey":"sk-healthy","baseUrl":%q,"quotas":{"weekly (7d)":{"remainingPercentage":90,"resetAt":%q}}}`,
		healthyUpstream.URL+"/chat/completions", healthyReset,
	)

	// Equal priority on both rows: the strategy, not DB priority order, must be
	// what decides which one is picked first. conn-urgent is inserted second so
	// a bug that silently fell back to "DB priority order" (connections.go's
	// default case) would still pick conn-healthy first and the test would
	// catch it rather than pass by accident of insertion order.
	priority := 1
	if err := env.Repo.CreateProviderConnectionFull(context.Background(), "conn-healthy", "deepseek", "apikey", "Healthy Account", &priority, healthyData); err != nil {
		t.Fatalf("create healthy connection: %v", err)
	}
	if err := env.Repo.CreateProviderConnectionFull(context.Background(), "conn-urgent", "deepseek", "apikey", "Urgent Account", &priority, urgentData); err != nil {
		t.Fatalf("create urgent connection: %v", err)
	}

	if err := env.Repo.SetProviderStrategy("deepseek", db.ProviderStrategy{
		RotateStrategy: "expiry-urgency",
	}); err != nil {
		t.Fatalf("set expiry-urgency strategy: %v", err)
	}

	res := env.Post(t, "/v1/chat/completions", ChatBody("deepseek/deepseek-chat", false))
	if res.Status != 200 {
		t.Fatalf("status = %d, body %s", res.Status, truncate(res.Body))
	}

	if n := urgentUpstream.Count(); n != 1 {
		t.Errorf("urgent upstream (low 7-day quota resetting imminently) received %d requests, want 1 — the real dispatch path did not prioritize it", n)
	}
	if n := healthyUpstream.Count(); n != 0 {
		t.Errorf("healthy upstream received %d requests, want 0 — expiry-urgency must try the urgent account first", n)
	}
}

// TestSessionUrgencyRotation_DispatchesToTheMostUrgentAccountFirst is the
// 5-hour-window sibling of the above: "session-urgency" must prioritize the
// account whose SESSION (5h) quota is closest to being thrown away, scored
// independently of either account's 7-day standing.
func TestSessionUrgencyRotation_DispatchesToTheMostUrgentAccountFirst(t *testing.T) {
	env := newEnv(t)

	urgentUpstream := env.NewUpstream(t, chatCompletionResponder())
	healthyUpstream := env.NewUpstream(t, chatCompletionResponder())

	now := time.Now().UTC()
	// Urgent: 5% of the session window left, resetting in 15 minutes.
	// score = 0.05/0.25 (minHours floor) = 0.2
	urgentReset := now.Add(15 * time.Minute).Format(time.RFC3339)
	// Healthy: 90% left, resetting in 100 hours.
	// score = 0.90/100 = 0.009. 0.2 > 0.009, urgent must win.
	healthyReset := now.Add(100 * time.Hour).Format(time.RFC3339)

	// Both connections also carry a 7-day window pointing the OTHER way (the
	// urgent-by-session account has abundant 7-day quota, and vice versa), so
	// a bug that scored by the wrong window kind would flip the outcome.
	urgentData := fmt.Sprintf(
		`{"apiKey":"sk-urgent","baseUrl":%q,"quotas":{"session (5h)":{"remainingPercentage":5,"resetAt":%q},"weekly (7d)":{"remainingPercentage":90}}}`,
		urgentUpstream.URL+"/chat/completions", urgentReset,
	)
	healthyData := fmt.Sprintf(
		`{"apiKey":"sk-healthy","baseUrl":%q,"quotas":{"session (5h)":{"remainingPercentage":90,"resetAt":%q},"weekly (7d)":{"remainingPercentage":5}}}`,
		healthyUpstream.URL+"/chat/completions", healthyReset,
	)

	priority := 1
	if err := env.Repo.CreateProviderConnectionFull(context.Background(), "conn-healthy", "deepseek", "apikey", "Healthy Account", &priority, healthyData); err != nil {
		t.Fatalf("create healthy connection: %v", err)
	}
	if err := env.Repo.CreateProviderConnectionFull(context.Background(), "conn-urgent", "deepseek", "apikey", "Urgent Account", &priority, urgentData); err != nil {
		t.Fatalf("create urgent connection: %v", err)
	}

	if err := env.Repo.SetProviderStrategy("deepseek", db.ProviderStrategy{
		RotateStrategy: "session-urgency",
	}); err != nil {
		t.Fatalf("set session-urgency strategy: %v", err)
	}

	res := env.Post(t, "/v1/chat/completions", ChatBody("deepseek/deepseek-chat", false))
	if res.Status != 200 {
		t.Fatalf("status = %d, body %s", res.Status, truncate(res.Body))
	}

	if n := urgentUpstream.Count(); n != 1 {
		t.Errorf("urgent upstream (low 5h session quota resetting imminently) received %d requests, want 1", n)
	}
	if n := healthyUpstream.Count(); n != 0 {
		t.Errorf("healthy upstream received %d requests, want 0 — session-urgency must try the 5h-urgent account first", n)
	}
}
