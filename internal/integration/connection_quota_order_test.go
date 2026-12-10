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
	reset := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)

	seed := func(id, base string, priority, remaining int) {
		t.Helper()
		data := fmt.Sprintf(`{"apiKey":"test-key","baseUrl":%q,"quotas":{"weekly (7d)":{"remainingPercentage":%d,"resetAt":%q}}}`,
			base+"/chat/completions", remaining, reset)
		if err := env.Repo.CreateProviderConnectionFull(t.Context(), id, "deepseek", "apikey", id, &priority, data); err != nil {
			t.Fatal(err)
		}
	}
	seed("healthy", healthy.URL, 1, 90)
	seed("low", low.URL, 2, 5)

	res := env.Put(t, "/api/settings", `{"providerStrategies":{"deepseek":{"rotateStrategy":"none"},"openai":{"fallbackStrategy":"round-robin"}}}`)
	if res.Status != http.StatusOK {
		t.Fatalf("seed settings: %d %s", res.Status, res.Body)
	}
	for _, tt := range []struct {
		mode              string
		wantLow, wantHigh int
	}{
		{mode: "sevenDay:asc", wantLow: 1, wantHigh: 0},
		{mode: "sevenDay:desc", wantLow: 1, wantHigh: 1},
		{mode: "priority", wantLow: 1, wantHigh: 2},
	} {
		t.Run(tt.mode, func(t *testing.T) {
			body := fmt.Sprintf(`{"providerStrategies":{"deepseek":{"fallbackStrategy":%q}}}`, tt.mode)
			res := env.Do(t, http.MethodPatch, "/api/settings", body)
			if res.Status != http.StatusOK {
				t.Fatalf("save %s: %d %s", tt.mode, res.Status, res.Body)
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
