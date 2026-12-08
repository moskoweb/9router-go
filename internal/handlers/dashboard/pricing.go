package dashboard

import (
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"

	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/pricing"
)

// GET/PATCH/DELETE /api/pricing: the dashboard's pricing editor.
//
// Upstream (src/app/api/pricing/route.js, src/lib/db/repos/pricingRepo.js)
// keeps the operator's corrections in a kv row per provider and merges them
// over the static PROVIDER_PRICING table on every read. This port stores the
// same corrections in the pricing_overrides table (internal/db) and merges
// them the same way through pricing.GetPricingForModelWithOverrides, so a
// model with no stored override still answers exactly what
// pricing.GetPricingForModel always did (zero regression for every other
// caller of that function — see internal/pricing/cost.go).
//
// The response/request field names (input, output, cached) match upstream's
// wire shape; reasoning and cache_creation are accepted on PATCH for parity
// with the upstream validator but are not yet stored — see pricingRateFields.

// pricingRate is one model's rates in the wire shape GET/PATCH use.
type pricingRate struct {
	Input         float64 `json:"input"`
	Output        float64 `json:"output"`
	Cached        float64 `json:"cached,omitempty"`
	Reasoning     float64 `json:"reasoning,omitempty"`
	CacheCreation float64 `json:"cache_creation,omitempty"`
}

// pricingRateFields is the PATCH payload's accepted per-rate keys, matching
// upstream's validFields in route.js. Only input/output/cached are backed by
// a pricing_overrides column (the task's schema); reasoning and
// cache_creation are accepted so a client sending the full upstream shape is
// not refused with 400, but they are not persisted — there is no column for
// them yet, and inventing one without a product decision on their resolution
// precedence is out of scope here.
var pricingRateFields = map[string]bool{
	"input": true, "output": true, "cached": true,
	"reasoning": true, "cache_creation": true,
}

// HandleGetPricing handles GET /api/pricing: every default rate merged with
// the operator's stored overrides, the same shape upstream's getPricing()
// returns.
func (h *DashboardHandler) HandleGetPricing(w http.ResponseWriter, r *http.Request) {
	overrides, err := h.Repo.GetPricingOverrides()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	merged := pricing.DefaultProviderPricing()
	for provider, models := range overrides {
		if merged[provider] == nil {
			merged[provider] = map[string]pricing.ModelPricing{}
		}
		for model := range models {
			resolved, _ := pricing.GetPricingForModelWithOverrides(provider, model, overrides)
			merged[provider][model] = resolved
		}
	}

	out := make(map[string]map[string]pricingRate, len(merged))
	for provider, models := range merged {
		row := make(map[string]pricingRate, len(models))
		for model, p := range models {
			row[model] = toPricingRate(p)
		}
		out[provider] = row
	}
	handlerutil.WriteJSON(w, http.StatusOK, out)
}

// HandlePatchPricing handles PATCH /api/pricing with body
// {provider: {model: {input, output, cached, ...}}}. Every number must be
// non-negative, matching upstream's validator; a malformed payload is
// refused whole rather than applying the rows that happened to parse.
func (h *DashboardHandler) HandlePatchPricing(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer func() { _ = r.Body.Close() }()

	// Parsed once as map[string]any so a non-numeric field is a clear 400
	// ("must be a non-negative number") instead of silently becoming zero the
	// way unmarshaling straight into a float64 map would. The same parsed
	// structure then builds the overrides below, so there is only one decode
	// whose shape the error messages and the writes agree on.
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil || raw == nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid pricing data format")
		return
	}
	// Validate the whole payload before writing anything: a bad field three
	// providers in must not leave the first two partially applied.
	if err := validatePricingPayload(raw); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	for provider, modelsAny := range raw {
		models, _ := modelsAny.(map[string]any) // shape checked by validatePricingPayload
		for model, ratesAny := range models {
			rates, _ := ratesAny.(map[string]any) // shape checked by validatePricingPayload
			override := pricing.ModelPricingOverride{}
			if v, ok := rates["input"].(float64); ok {
				override.InputPer1M = &v
			}
			if v, ok := rates["output"].(float64); ok {
				override.OutputPer1M = &v
			}
			if v, ok := rates["cached"].(float64); ok {
				override.CachedPer1M = &v
			}
			if err := h.Repo.SetPricingOverride(provider, model, override); err != nil {
				handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
	}

	h.HandleGetPricing(w, r)
}

// HandleResetPricing handles DELETE /api/pricing?provider=xxx&model=yyy,
// mirroring upstream's three-level reset: model+provider resets one row,
// provider alone resets every model under it, and neither resets everything.
func (h *DashboardHandler) HandleResetPricing(w http.ResponseWriter, r *http.Request) {
	provider := r.URL.Query().Get("provider")
	model := r.URL.Query().Get("model")

	switch {
	case provider != "" && model != "":
		if err := h.Repo.ResetPricingOverride(provider, model); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	case provider != "":
		if err := h.resetProviderPricing(provider); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	default:
		if err := h.Repo.ResetAllPricingOverrides(); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	h.HandleGetPricing(w, r)
}

// resetProviderPricing clears every stored override for one provider. There
// is no bulk-delete-by-provider repo method because this is the only caller;
// GetPricingOverrides + per-model ResetPricingOverride keeps the delete path
// single-sourced in internal/db instead of adding a second DELETE statement
// here that could drift from it.
func (h *DashboardHandler) resetProviderPricing(provider string) error {
	overrides, err := h.Repo.GetPricingOverrides()
	if err != nil {
		return err
	}
	for model := range overrides[provider] {
		if err := h.Repo.ResetPricingOverride(provider, model); err != nil {
			return err
		}
	}
	return nil
}

// toPricingRate converts the resolved internal rates to the wire shape.
func toPricingRate(p pricing.ModelPricing) pricingRate {
	return pricingRate{
		Input:         p.InputPer1M,
		Output:        p.OutputPer1M,
		Cached:        p.CachedPer1M,
		Reasoning:     p.ReasoningPer1M,
		CacheCreation: p.CacheCreationPer1M,
	}
}

// validatePricingPayload walks the decoded body shape, matching upstream's
// per-field type check (route.js: typeof value !== "number"). A field that
// is not one of pricingRateFields, or a value that is not a non-negative
// number, fails the whole request before any row is written.
func validatePricingPayload(raw map[string]any) error {
	for provider, modelsAny := range raw {
		models, ok := modelsAny.(map[string]any)
		if !ok {
			return fmt.Errorf("invalid pricing for provider: %s", provider)
		}
		for model, ratesAny := range models {
			rates, ok := ratesAny.(map[string]any)
			if !ok {
				return fmt.Errorf("invalid pricing for model: %s/%s", provider, model)
			}
			for field, value := range rates {
				if !pricingRateFields[field] {
					return fmt.Errorf("invalid pricing field: %s for %s/%s", field, provider, model)
				}
				num, ok := value.(float64)
				if !ok || num < 0 {
					return fmt.Errorf("invalid pricing value for %s in %s/%s: must be non-negative number", field, provider, model)
				}
			}
		}
	}
	return nil
}
