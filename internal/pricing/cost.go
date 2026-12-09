package pricing

import "strings"

// ModelPricing holds the per-million-token rates for a model, in $/1M.
type ModelPricing struct {
	InputPer1M           float64
	OutputPer1M          float64
	CachedPer1M          float64
	ReasoningPer1M       float64
	CacheCreationPer1M   float64
	longContext          *CatalogContextRate
	fromCatalog          bool
	hasCachedRate        bool
	hasReasoningRate     bool
	hasCacheCreationRate bool
}

// TokenCounts is what the cost formula reads. PromptTokens is cache-INCLUSIVE:
// cached and cache-creation are subsets of it, so they are subtracted before the
// input rate applies and then charged at their own, cheaper, rate.
type TokenCounts struct {
	PromptTokens        int
	CompletionTokens    int
	CachedTokens        int
	CacheCreationTokens int
	// CacheCreation1hTokens is the share of CacheCreationTokens written with
	// the 1-hour ttl, which costs 2x input instead of the 1.25x the 5-minute
	// window pays. It is a subset of the total, never an addition: a caller
	// that does not know the split leaves it at zero and the whole write is
	// billed at the 5-minute rate.
	CacheCreation1hTokens int
	ReasoningTokens       int
}

// freeModelNamespaces are model-id prefixes billed at zero. The namespace is
// checked before the canonical table, because the vendor-prefix strip in
// GetPricingForModel would otherwise turn "cline-free/deepseek-v4.1-flash" into
// a priced "deepseek-v4.1-flash". Upstream: FREE_MODEL_NAMESPACES in
// open-sse/providers/pricing.js (v0.5.91).
var (
	freeModelNamespaces = []string{"cline-free/"}
	// KnownFreeModels holds model IDs billed at zero that lack a standard
	// -free suffix. Canonical list shared with suggested-models filtering.
	//
	// This list answers "what does it cost", not "which gate serves it". The
	// lane decision lives in providers.openCodeFreeTierModels, and an id can sit
	// in one list without the other: big-pickle is billed at zero here and still
	// routed on the keyed paid lane (#410). That divergence is deliberate and
	// recorded in internal/providers/model_formats_pricing_divergence_test.go,
	// which fails when a new id starts disagreeing silently.
	KnownFreeModels = []string{"big-pickle"}
)

// ModelPricingOverride is one stored, partial correction over the static
// default rates below. A nil field means "keep the default for this rate" —
// the override only replaces the rates an operator actually typed, mirroring
// GET/PATCH /api/pricing's merge semantics in the upstream Next.js route
// (src/lib/db/repos/pricingRepo.js getPricing/updatePricing). Defined here
// rather than in internal/db so internal/db (which already imports this
// package for CalculateCost et al.) can depend on it without a cycle.
type ModelPricingOverride struct {
	InputPer1M  *float64
	OutputPer1M *float64
	CachedPer1M *float64
}

// zeroPricing is what a free-namespace model costs.
var zeroPricing = ModelPricing{}

// IsFreeModel reports whether a model id sits in a namespace or is a known model billed at zero.
func IsFreeModel(model string) bool {
	lower := strings.ToLower(model)
	for _, ns := range freeModelNamespaces {
		if strings.HasPrefix(lower, ns) {
			return true
		}
	}
	for _, id := range KnownFreeModels {
		if lower == id {
			return true
		}
	}
	return false
}

// GetPricingForModel resolves the rates for a model, mirroring upstream's
// server-side pricing precedence:
//
//  1. the provider's own table, so a gateway can price a model differently
//  2. a free namespace, which must not fall through to a paid rate
//  3. the provider's synced catalog rate
//  4. the canonical table, tried with and without the vendor prefix stripped
//  5. the ordered pattern table
//
// It reports false when nothing prices the model. Upstream records a cost of 0
// in that case rather than inventing a rate, and so does CalculateCost.
func GetPricingForModel(provider, model string) (ModelPricing, bool) {
	if model == "" {
		return ModelPricing{}, false
	}
	if byModel, ok := providerPricing[strings.ToLower(provider)]; ok {
		if p, ok := byModel[model]; ok {
			return p, true
		}
	}

	if IsFreeModel(model) {
		return zeroPricing, true
	}

	if p, ok := catalogModelPricing(provider, model); ok {
		return p, true
	}

	base := model
	if idx := strings.LastIndex(base, "/"); idx != -1 {
		base = base[idx+1:]
	}
	if p, ok := modelPricing[base]; ok {
		return p, true
	}
	if p, ok := modelPricing[model]; ok {
		return p, true
	}

	for _, row := range patternPricing {
		if matchPricingPattern(row.pattern, base) || matchPricingPattern(row.pattern, model) {
			return row.pricing, true
		}
	}
	return ModelPricing{}, false
}

// DefaultProviderPricing returns a copy of the provider-specific override
// table (providerPricing in tables.go) — the same set upstream's
// getDefaultPricing()/PROVIDER_PRICING exposes to the dashboard's pricing
// editor. It is a copy, not the live map, so a caller (the /api/pricing GET
// handler) can freely merge stored overrides into it without risking a write
// to package state that every other GetPricingForModel call reads from.
func DefaultProviderPricing() map[string]map[string]ModelPricing {
	out := make(map[string]map[string]ModelPricing, len(providerPricing))
	for provider, models := range providerPricing {
		copied := make(map[string]ModelPricing, len(models))
		for model, p := range models {
			copied[model] = p
		}
		out[provider] = copied
	}
	return out
}

// GetPricingForModelWithOverrides is GetPricingForModel plus a per-rate
// operator correction, matching upstream's getPricing() merge: the stored
// override's fields win over the resolved default field by field (a nil
// field keeps the default), so an operator can correct only the rate that was
// wrong. overrides is keyed provider then model (db.GetPricingOverrides'
// shape); either level of the map may be absent or nil, which is read as "no
// override" and returns the plain default.
//
// Callers that do not have an overrides map keep calling GetPricingForModel
// unchanged: this function is strictly additive and never replaces it.
func GetPricingForModelWithOverrides(provider, model string, overrides map[string]map[string]ModelPricingOverride) (ModelPricing, bool) {
	defaultPricing, foundDefault := GetPricingForModel(provider, model)

	override, ok := overrides[provider][model]
	if !ok {
		return defaultPricing, foundDefault
	}

	// A model with no default and a partial override still has to report its
	// overridden rates; the unfilled fields of a model with no default stay
	// zero rather than fabricating one, same as the static table does.
	result := defaultPricing
	if override.InputPer1M != nil {
		result.InputPer1M = *override.InputPer1M
	}
	if override.OutputPer1M != nil {
		result.OutputPer1M = *override.OutputPer1M
	}
	if override.CachedPer1M != nil {
		result.CachedPer1M = *override.CachedPer1M
	}
	return result, true
}

// matchPricingPattern mirrors upstream matchPattern: `*` stands for any run of
// characters including `/`, the whole string must match, and the comparison is
// case-insensitive.
func matchPricingPattern(pattern, model string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return strings.EqualFold(parts[0], model)
	}
	rest := model
	if !strings.HasPrefix(strings.ToLower(rest), strings.ToLower(parts[0])) {
		return false
	}
	rest = rest[len(parts[0]):]
	for i := 1; i < len(parts)-1; i++ {
		idx := strings.Index(strings.ToLower(rest), strings.ToLower(parts[i]))
		if idx < 0 {
			return false
		}
		rest = rest[idx+len(parts[i]):]
	}
	return strings.HasSuffix(strings.ToLower(rest), strings.ToLower(parts[len(parts)-1]))
}

// CalculateCost is the Go port of upstream calculateCostFromTokens. prompt_tokens
// is cache-inclusive, so cached and cache-creation are taken out of it before the
// input rate applies and then charged separately; a rate left at zero in the
// table falls back the way upstream does (cached → input, reasoning → output,
// cache_creation → input).
func CalculateCost(tokens TokenCounts, p ModelPricing) float64 {
	if p.longContext != nil && tokens.PromptTokens > p.longContext.Threshold {
		p = p.longContext.CatalogRates.apply(p)
	}
	nonCachedInput := tokens.PromptTokens - tokens.CachedTokens - tokens.CacheCreationTokens
	if nonCachedInput < 0 {
		nonCachedInput = 0
	}

	cost := float64(nonCachedInput) / 1_000_000 * p.InputPer1M
	if tokens.CachedTokens > 0 {
		rate := p.CachedPer1M
		if rate == 0 && !p.hasCachedRate {
			rate = p.InputPer1M
		}
		cost += float64(tokens.CachedTokens) / 1_000_000 * rate
	}
	cost += float64(tokens.CompletionTokens) / 1_000_000 * p.OutputPer1M
	if tokens.ReasoningTokens > 0 {
		rate := p.ReasoningPer1M
		if rate == 0 && !p.hasReasoningRate {
			rate = p.OutputPer1M
		}
		cost += float64(tokens.ReasoningTokens) / 1_000_000 * rate
	}
	if tokens.CacheCreationTokens > 0 {
		cost += cacheCreationCost(tokens, p)
	}
	return cost
}

func cacheCreationCost(tokens TokenCounts, p ModelPricing) float64 {
	rate := p.CacheCreationPer1M
	if rate == 0 && !p.hasCacheCreationRate {
		rate = p.InputPer1M
	}
	hourly := max(0, min(tokens.CacheCreation1hTokens, tokens.CacheCreationTokens))
	// The legacy table implies a 1.25x five-minute base and a 2x hourly rate.
	// Catalog cache-write rates are independent of the upstream hourly input multiplier.
	hourlyRate := rate * 8 / 5
	if p.fromCatalog {
		hourlyRate = p.InputPer1M * 2
	}
	return (float64(tokens.CacheCreationTokens-hourly)*rate + float64(hourly)*hourlyRate) / 1_000_000
}

// EstimateCost resolves the rates for a model and prices a request against them.
// A model the tables do not price costs 0 — upstream records no invented rate
// either, and a fabricated one is worse than a visible gap in the Usage totals.
func EstimateCost(provider, model string, tokens TokenCounts) float64 {
	p, ok := GetPricingForModel(provider, model)
	if !ok {
		return 0
	}
	return CalculateCost(tokens, p)
}

// GetPricing returns the rates for a model (exposed for external use / testing).
func GetPricing(provider, model string) (ModelPricing, bool) {
	return GetPricingForModel(provider, model)
}
