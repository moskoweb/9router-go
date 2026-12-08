package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"9router/proxy/internal/db"
	"9router/proxy/internal/pricing"
)

// pricingRouter mounts the three verbs the production table registers in
// routes.go, so the test exercises the same routing this GET/PATCH/DELETE
// trio answers to in production.
func pricingRouter(repo *db.Repo) chi.Router {
	r := chi.NewRouter()
	h := NewDashboardHandler(repo)
	r.Get("/api/pricing", h.HandleGetPricing)
	r.Patch("/api/pricing", h.HandlePatchPricing)
	r.Delete("/api/pricing", h.HandleResetPricing)
	return r
}

type wireRate struct {
	Input  float64 `json:"input"`
	Output float64 `json:"output"`
	Cached float64 `json:"cached"`
}

// GET must answer the static default for a model with no stored override —
// the merge must not invent or drop anything when overrides is empty.
func TestHandleGetPricing_DefaultsOnly(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := pricingRouter(repo)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/pricing", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET = %d: %s", rec.Code, rec.Body.String())
	}

	var out map[string]map[string]wireRate
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	gh, ok := out["gh"]
	if !ok {
		t.Fatal("gh provider missing from defaults")
	}
	rate, ok := gh["gpt-5.3-codex"]
	if !ok {
		t.Fatal("gh/gpt-5.3-codex missing from defaults")
	}
	if rate.Input != 1.75 || rate.Output != 14 {
		t.Errorf("gh/gpt-5.3-codex = %+v, want the static default {1.75, 14, ...}", rate)
	}
}

// PATCH stores a partial override, and the next GET must report the
// corrected rate merged with the untouched default fields.
func TestHandlePatchPricing_PartialOverrideMergesWithDefault(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := pricingRouter(repo)

	body := `{"openai":{"gpt-4o":{"input":1.0}}}`
	patchRec := httptest.NewRecorder()
	patchReq := httptest.NewRequest(http.MethodPatch, "/api/pricing", strings.NewReader(body))
	patchReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d: %s", patchRec.Code, patchRec.Body.String())
	}

	var afterPatch map[string]map[string]wireRate
	if err := json.Unmarshal(patchRec.Body.Bytes(), &afterPatch); err != nil {
		t.Fatalf("decode PATCH response: %v", err)
	}
	got := afterPatch["openai"]["gpt-4o"]
	if got.Input != 1.0 {
		t.Errorf("overridden input = %v, want 1.0", got.Input)
	}
	if got.Output != 10 {
		t.Errorf("untouched output = %v, want the static default 10", got.Output)
	}

	// Verify the row actually persisted, not just the PATCH echo.
	overrides, err := repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get overrides: %v", err)
	}
	stored, ok := overrides["openai"]["gpt-4o"]
	if !ok {
		t.Fatal("PATCH answered OK but stored nothing")
	}
	if stored.InputPer1M == nil || *stored.InputPer1M != 1.0 {
		t.Errorf("stored InputPer1M = %v, want 1.0", stored.InputPer1M)
	}
	if stored.OutputPer1M != nil {
		t.Errorf("stored OutputPer1M = %v, want nil (not sent)", stored.OutputPer1M)
	}
}

// A negative rate, an unknown field, or a non-object payload must be refused
// with 400 and must not write anything, matching upstream's validator.
func TestHandlePatchPricing_RejectsInvalidPayload(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := pricingRouter(repo)

	cases := []struct {
		name string
		body string
	}{
		{"negative rate", `{"openai":{"gpt-4o":{"input":-1}}}`},
		{"unknown field", `{"openai":{"gpt-4o":{"bogus":1}}}`},
		{"non-numeric value", `{"openai":{"gpt-4o":{"input":"free"}}}`},
		{"model entry not an object", `{"openai":{"gpt-4o":"nope"}}`},
		{"provider entry not an object", `{"openai":"nope"}`},
		{"malformed JSON", `{"openai":`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, "/api/pricing", strings.NewReader(c.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
			}
		})
	}

	overrides, err := repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get overrides: %v", err)
	}
	if len(overrides) != 0 {
		t.Errorf("a rejected PATCH wrote rows: %#v", overrides)
	}
}

// DELETE with provider+model resets one row; the next GET must report the
// static default again instead of the override.
func TestHandleResetPricing_OneModel(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := pricingRouter(repo)

	v := 1.0
	if err := repo.SetPricingOverride("openai", "gpt-4o", pricing.ModelPricingOverride{InputPer1M: &v}); err != nil {
		t.Fatalf("seed: %v", err)
	}

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/pricing?provider=openai&model=gpt-4o", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE = %d: %s", rec.Code, rec.Body.String())
	}

	overrides, err := repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get overrides: %v", err)
	}
	if _, ok := overrides["openai"]["gpt-4o"]; ok {
		t.Fatalf("row survived a provider+model reset: %#v", overrides)
	}
}

// DELETE with provider only resets every model under that provider, leaving
// other providers' overrides untouched.
func TestHandleResetPricing_WholeProvider(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := pricingRouter(repo)

	v := 1.0
	if err := repo.SetPricingOverride("openai", "gpt-4o", pricing.ModelPricingOverride{InputPer1M: &v}); err != nil {
		t.Fatalf("seed openai: %v", err)
	}
	if err := repo.SetPricingOverride("openai", "gpt-4o-mini", pricing.ModelPricingOverride{InputPer1M: &v}); err != nil {
		t.Fatalf("seed openai mini: %v", err)
	}
	if err := repo.SetPricingOverride("anthropic", "claude-opus", pricing.ModelPricingOverride{InputPer1M: &v}); err != nil {
		t.Fatalf("seed anthropic: %v", err)
	}

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/pricing?provider=openai", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE = %d: %s", rec.Code, rec.Body.String())
	}

	overrides, err := repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get overrides: %v", err)
	}
	if len(overrides["openai"]) != 0 {
		t.Errorf("openai rows survived a provider reset: %#v", overrides["openai"])
	}
	if _, ok := overrides["anthropic"]["claude-opus"]; !ok {
		t.Error("anthropic row was removed by an openai-scoped reset")
	}
}

// DELETE with no query params clears every stored override.
func TestHandleResetPricing_All(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := pricingRouter(repo)

	v := 1.0
	if err := repo.SetPricingOverride("openai", "gpt-4o", pricing.ModelPricingOverride{InputPer1M: &v}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := repo.SetPricingOverride("anthropic", "claude-opus", pricing.ModelPricingOverride{InputPer1M: &v}); err != nil {
		t.Fatalf("seed: %v", err)
	}

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/pricing", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE = %d: %s", rec.Code, rec.Body.String())
	}

	overrides, err := repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get overrides: %v", err)
	}
	if len(overrides) != 0 {
		t.Errorf("rows survived a reset-all: %#v", overrides)
	}
}
