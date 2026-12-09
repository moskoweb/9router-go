package providers

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sync/atomic"
	"testing"

	"9router/proxy/internal/pricing"
)

func TestCatalogSyncPricesRequestsByProviderAndVariant(t *testing.T) {
	pricing.SetCatalogPriceLookup(GetCatalogPricing)
	t.Cleanup(func() { pricing.SetCatalogPriceLookup(nil) })
	catalogMu.Lock()
	previousCatalog := globalCatalog
	catalogMu.Unlock()
	syncStateMu.Lock()
	previousState := syncState
	syncState = CatalogSyncState{}
	syncStateMu.Unlock()
	t.Cleanup(func() {
		catalogMu.Lock()
		globalCatalog = previousCatalog
		catalogMu.Unlock()
		syncStateMu.Lock()
		syncState = previousState
		syncStateMu.Unlock()
	})

	var version atomic.Int32
	version.Store(1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := version.Load()
		etag := fmt.Sprintf(`"%d"`, current)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		if current == 3 {
			fmt.Fprint(w, `{"anthropic":{"models":{"no-price":{}}}}`)
			return
		}
		fmt.Fprintf(w, `{
		  "anthropic":{"models":{"synced-model":{"cost":{"input":%d,"output":4,"cache_read":0,
		    "tiers":[{"tier":{"type":"context","size":100000},"input":8,"output":12}]}}}},
		  "openai":{"models":{"synced-model":{"cost":{"input":9,"output":10}}}},
		  "openrouter":{"models":{"vendor/synced-model":{"cost":{"input":2,"output":4}},
		    "vendor/synced-model:free":{"cost":{"input":0,"output":0}},
		    "vendor/missing-output":{"cost":{"input":1}},
		    "vendor/negative":{"cost":{"input":-1,"output":0}}}}
		}`, current)
	}))
	defer server.Close()
	base, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: rewriteTransport{base: base}}
	path := filepath.Join(t.TempDir(), "catalog.json")
	if err := SyncModelCatalog(t.Context(), client, path); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		provider, model string
		prompt, cached  int
		want            float64
	}{
		{"claude", "synced-model", 100000, 50000, .05},
		{"ant", "synced-model", 150000, 50000, .8},
		{"openai", "synced-model", 100000, 0, .9},
		{"codex", "synced-model", 100000, 0, 0},
		{"openrouter", "vendor/synced-model", 100000, 0, .2},
		{"openrouter", "vendor/synced-model:free", 100000, 0, 0},
	} {
		tokens := pricing.TokenCounts{PromptTokens: tc.prompt, CachedTokens: tc.cached}
		if got := pricing.EstimateCost(tc.provider, tc.model, tokens); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s/%s cost = %v, want %v", tc.provider, tc.model, got, tc.want)
		}
	}
	for _, model := range []string{"vendor/missing-output", "vendor/negative", "vendor/synced-model:unknown"} {
		if _, ok := GetCatalogPricing("openrouter", model); ok {
			t.Errorf("unexpected quote for %s", model)
		}
	}

	version.Store(2)
	if err := SyncModelCatalog(t.Context(), client, path); err != nil {
		t.Fatal(err)
	}
	if err := SyncModelCatalog(t.Context(), client, path); err != nil {
		t.Fatal(err)
	}
	if err := LoadCatalogFromFile(path); err != nil {
		t.Fatal(err)
	}
	tokens := pricing.TokenCounts{PromptTokens: 100000}
	if got := pricing.EstimateCost("claude", "synced-model", tokens); got != .2 {
		t.Errorf("persisted price: cost = %v, want .2", got)
	}
	version.Store(3)
	if err := SyncModelCatalog(t.Context(), client, path); err == nil {
		t.Fatal("sync accepted a feed with no prices")
	}
	if got := pricing.EstimateCost("claude", "synced-model", tokens); got != .2 {
		t.Errorf("after failed sync: cost = %v, want .2", got)
	}
}
