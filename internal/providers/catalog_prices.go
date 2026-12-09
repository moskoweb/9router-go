package providers

import (
	"strings"

	"9router/proxy/internal/pricing"
)

// These are models.dev names for the same provider, as listed by upstream
// 9router. Capability-only aliases (such as codex → openai) can have different prices.
var catalogPriceProviderAliases = map[string]string{
	"github": "github-copilot", "glm": "zai", "glm-cn": "zhipuai",
	"claude": "anthropic", "gemini": "google", "kimi": "moonshotai",
	"kimi-cn": "moonshotai-cn", "qwen": "alibaba", "qwen-cn": "alibaba-cn",
	"zhipu": "zhipuai", "hunyuan": "tencent", "doubao": "volcengine",
	"cloudflare-ai": "cloudflare-workers-ai",
}

// GetCatalogPricing keeps namespaces and suffixes intact because variants
// such as the free and paid OpenRouter models can have different rates.
func GetCatalogPricing(provider, model string) (pricing.CatalogRate, bool) {
	id := strings.ToLower(provider)
	canonical := ResolveAlias(id)
	model = strings.ToLower(model)

	catalogMu.RLock()
	defer catalogMu.RUnlock()
	if globalCatalog == nil {
		return pricing.CatalogRate{}, false
	}
	if rate, ok := globalCatalog.Prices[id+":"+model]; ok {
		return rate, true
	}
	if canonical != id {
		if rate, ok := globalCatalog.Prices[canonical+":"+model]; ok {
			return rate, true
		}
	}
	if upstream, ok := catalogPriceProviderAliases[canonical]; ok {
		rate, ok := globalCatalog.Prices[upstream+":"+model]
		return rate, ok
	}
	return pricing.CatalogRate{}, false
}

type modelsDevRates struct {
	Input      *float64 `json:"input"`
	Output     *float64 `json:"output"`
	Reasoning  *float64 `json:"reasoning"`
	CacheRead  *float64 `json:"cache_read"`
	CacheWrite *float64 `json:"cache_write"`
}

type modelsDevCost struct {
	modelsDevRates
	Tiers []struct {
		modelsDevRates
		Tier struct {
			Type string `json:"type"`
			Size int    `json:"size"`
		} `json:"tier"`
	} `json:"tiers"`
}

func (cost *modelsDevCost) pricing() (pricing.CatalogRate, bool) {
	if cost == nil {
		return pricing.CatalogRate{}, false
	}
	rates, ok := cost.modelsDevRates.pricing()
	if !ok {
		return pricing.CatalogRate{}, false
	}
	price := pricing.CatalogRate{CatalogRates: rates}
	for _, tier := range cost.Tiers {
		if tier.Tier.Type != "context" || tier.Tier.Size <= 0 {
			continue
		}
		if rates, ok := tier.modelsDevRates.pricing(); ok {
			price.LongContext = &pricing.CatalogContextRate{Threshold: tier.Tier.Size, CatalogRates: rates}
			break
		}
	}
	return price, true
}

func (rates modelsDevRates) pricing() (pricing.CatalogRates, bool) {
	if rates.Input == nil || rates.Output == nil || *rates.Input < 0 || *rates.Output < 0 {
		return pricing.CatalogRates{}, false
	}
	reasoning := nonnegativeRate(rates.Reasoning)
	if reasoning == nil {
		reasoning = rates.Output
	}
	return pricing.CatalogRates{
		Input: *rates.Input, Output: *rates.Output,
		Reasoning: reasoning, Cached: nonnegativeRate(rates.CacheRead),
		CacheCreation: nonnegativeRate(rates.CacheWrite),
	}, true
}

func nonnegativeRate(rate *float64) *float64 {
	if rate != nil && *rate < 0 {
		return nil
	}
	return rate
}
