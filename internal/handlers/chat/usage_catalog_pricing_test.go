package chat

import (
	"context"
	"testing"

	"9router/proxy/internal/db"
	"9router/proxy/internal/middleware"
	"9router/proxy/internal/models"
	"9router/proxy/internal/pricing"
	"9router/proxy/internal/translator"
)

func TestUsageBudgetUsesPriceAtTimeOfRequest(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)
	h := NewChatHandler(repo)

	key := &models.APIKey{Key: "sk-catalog-price-test"}
	ctx := context.WithValue(t.Context(), middleware.ApiKeyContextKey, key)
	info := &UsageLogInfo{Provider: "catalog-provider", Model: "catalog-model"}
	usage := &translator.OpenAIUsage{PromptTokens: 1000, CompletionTokens: 1}
	t.Cleanup(func() { pricing.SetCatalogPriceLookup(nil) })
	for _, input := range []float64{1, 4} {
		pricing.SetCatalogPriceLookup(func(provider, model string) (pricing.CatalogRate, bool) {
			return pricing.CatalogRate{CatalogRates: pricing.CatalogRates{Input: input}},
				provider == info.Provider && model == info.Model
		})
		h.LogUsage(ctx, info, usage, 120, []byte("{}"), nil)
	}

	spend, err := repo.SpendForKeySince(ctx, key.Key, "")
	if err != nil {
		t.Fatal(err)
	}
	if spend.Micros != 5000 {
		t.Errorf("budget spend = %d micros, want 1000 for the first request plus 4000 for the second", spend.Micros)
	}
}
