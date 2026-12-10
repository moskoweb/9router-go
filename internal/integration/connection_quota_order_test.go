//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestSavedConnectionQuotaOrderRoutesNewRequests(t *testing.T) {
	env := newEnv(t)
	middle := env.NewUpstream(t, chatCompletionResponder())
	healthy := env.NewUpstream(t, chatCompletionResponder())
	low := env.NewUpstream(t, chatCompletionResponder())
	now := time.Now().UTC()

	seed := func(id, base string, priority, remaining int, weekly, session time.Duration) {
		t.Helper()
		data := fmt.Sprintf(`{"apiKey":"test-key","baseUrl":%q,"quotas":{
			"weekly (7d)":{"remainingPercentage":%d,"resetAt":%q},
			"session (5h)":{"remainingPercentage":%d,"resetAt":%q}}}`,
			base+"/chat/completions", remaining, now.Add(weekly).Format(time.RFC3339),
			remaining, now.Add(session).Format(time.RFC3339))
		if err := env.Repo.CreateProviderConnectionFull(t.Context(), id, "deepseek", "apikey", id, &priority, data); err != nil {
			t.Fatal(err)
		}
	}
	// Default priority points to the middle account, so each quota mode must
	// actively choose a different upstream to pass.
	seed("middle", middle.URL, 1, 50, 48*time.Hour, time.Hour)
	seed("healthy", healthy.URL, 2, 5, 72*time.Hour, 30*time.Minute)
	seed("low", low.URL, 3, 90, 24*time.Hour, 2*time.Hour)

	res := env.Put(t, "/api/settings", `{"providerStrategies":{"deepseek":{"rotateStrategy":"none"},"openai":{"fallbackStrategy":"round-robin"}}}`)
	if res.Status != http.StatusOK {
		t.Fatalf("seed settings: %d %s", res.Status, res.Body)
	}
	for _, tt := range []struct {
		mode    string
		wantLow bool
	}{
		{mode: "sevenDay:reset", wantLow: true},
		{mode: "sevenDay:reset-desc"},
		{mode: "fiveHour:reset"},
		{mode: "fiveHour:reset-desc", wantLow: true},
		{mode: "fiveHour:asc"},
		{mode: "fiveHour:desc", wantLow: true},
		{mode: "sevenDay:asc"},
		{mode: "sevenDay:desc", wantLow: true},
		{mode: "priority"},
	} {
		t.Run(tt.mode, func(t *testing.T) {
			body := fmt.Sprintf(`{"providerStrategies":{"deepseek":{"fallbackStrategy":%q}}}`, tt.mode)
			res := env.Do(t, http.MethodPatch, "/api/settings", body)
			if res.Status != http.StatusOK {
				t.Fatalf("save %s: %d %s", tt.mode, res.Status, res.Body)
			}
			readback := env.Get(t, "/api/settings")
			if readback.Status != http.StatusOK {
				t.Fatalf("reload settings: %d %s", readback.Status, readback.Body)
			}
			settings, err := env.Repo.GetSettings()
			if err != nil {
				t.Fatal(err)
			}
			got := settings.ProviderStrategies["deepseek"]
			if got.ConnRotateStrategy != tt.mode || got.ProxyRotateStrategy != "none" ||
				settings.ProviderStrategies["openai"].ConnRotateStrategy != "round-robin" {
				t.Fatalf("unexpected persisted strategies: %+v", settings.ProviderStrategies)
			}
			expected := healthy
			if tt.wantLow {
				expected = low
			}
			if tt.mode == "priority" {
				expected = middle
			}
			beforeExpected := expected.Count()
			beforeTotal := middle.Count() + healthy.Count() + low.Count()
			res = env.Post(t, "/v1/chat/completions", ChatBody("deepseek/deepseek-chat", false))
			if res.Status != http.StatusOK {
				t.Fatalf("chat: %d %s", res.Status, res.Body)
			}
			total := middle.Count() + healthy.Count() + low.Count()
			if expected.Count() != beforeExpected+1 || total != beforeTotal+1 {
				t.Errorf("new requests: expected account=%d, total=%d; want 1 each",
					expected.Count()-beforeExpected, total-beforeTotal)
			}
		})
	}
}
