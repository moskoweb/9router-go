package pricing

import "sync/atomic"

// CatalogRates uses the shared 9router catalog file format, in USD per million tokens.
type CatalogRates struct {
	Input         float64  `json:"input"`
	Output        float64  `json:"output"`
	Cached        *float64 `json:"cached,omitempty"`
	Reasoning     *float64 `json:"reasoning,omitempty"`
	CacheCreation *float64 `json:"cache_creation,omitempty"`
}

type CatalogContextRate struct {
	Threshold int `json:"threshold"`
	CatalogRates
}

type CatalogRate struct {
	CatalogRates
	LongContext *CatalogContextRate `json:"long_context,omitempty"`
}

var catalogPriceLookup atomic.Pointer[func(provider, model string) (CatalogRate, bool)]

// SetCatalogPriceLookup connects pricing to the provider catalog at startup.
func SetCatalogPriceLookup(lookup func(provider, model string) (CatalogRate, bool)) {
	if lookup == nil {
		catalogPriceLookup.Store(nil)
		return
	}
	catalogPriceLookup.Store(&lookup)
}

func catalogModelPricing(provider, model string) (ModelPricing, bool) {
	if lookup := catalogPriceLookup.Load(); lookup != nil {
		if rate, ok := (*lookup)(provider, model); ok {
			return rate.CatalogRates.apply(ModelPricing{longContext: rate.LongContext, fromCatalog: true}), true
		}
	}
	return ModelPricing{}, false
}

func (rates CatalogRates) apply(p ModelPricing) ModelPricing {
	p.InputPer1M = rates.Input
	p.OutputPer1M = rates.Output
	if rates.Cached != nil {
		p.CachedPer1M = *rates.Cached
		p.hasCachedRate = true
	}
	if rates.Reasoning != nil {
		p.ReasoningPer1M = *rates.Reasoning
		p.hasReasoningRate = true
	}
	if rates.CacheCreation != nil {
		p.CacheCreationPer1M = *rates.CacheCreation
		p.hasCacheCreationRate = true
	}
	return p
}
