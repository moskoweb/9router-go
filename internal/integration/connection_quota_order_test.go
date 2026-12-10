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
	seed("healthy", healthy.URL, 1, 5, 72*time.Hour, 30*time.Minute)
	seed("low", low.URL, 2, 90, 24*time.Hour, 2*time.Hour)

	res := env.Put(t, "/api/settings", `{"providerStrategies":{"deepseek":{"rotateStrategy":"none"},"openai":{"fallbackStrategy":"round-robin"}}}`)
	if res.Status != http.StatusOK {
		t.Fatalf("seed settings: %d %s", res.Status, res.Body)
	}
	for _, tt := range []struct {
		mode              string
		wantLow, wantHigh int
	}{
		{mode: "sevenDay:reset", wantLow: 1, wantHigh: 0},
		{mode: "fiveHour:reset", wantLow: 1, wantHigh: 1},
		{mode: "priority", wantLow: 1, wantHigh: 2},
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
			res = env.Post(t, "/v1/chat/completions", ChatBody("deepseek/deepseek-chat", false))
			if res.Status != http.StatusOK {
				t.Fatalf("chat: %d %s", res.Status, res.Body)
			}
			if low.Count() != tt.wantLow || healthy.Count() != tt.wantHigh {
				t.Errorf("requests low=%d healthy=%d, want low=%d healthy=%d",
					low.Count(), healthy.Count(), tt.wantLow, tt.wantHigh)
			}
		})
	}
}
