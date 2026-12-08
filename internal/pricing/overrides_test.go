package pricing

import "testing"

func f(v float64) *float64 { return &v }

// Mirrors upstream getPricing()'s merge: the stored override's fields win
// field by field over the resolved default; a nil field keeps the default,
// and a missing override (no entry for the provider or the model) returns the
// plain default unchanged.
func TestGetPricingForModelWithOverrides(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		model     string
		overrides map[string]map[string]ModelPricingOverride
		want      ModelPricing
		wantFound bool
	}{
		{
			name:      "nil overrides map behaves like GetPricingForModel",
			provider:  "openai",
			model:     "gpt-4o",
			overrides: nil,
			want:      ModelPricing{InputPer1M: 2.5, OutputPer1M: 10, CachedPer1M: 1.25, ReasoningPer1M: 15, CacheCreationPer1M: 2.5},
			wantFound: true,
		},
		{
			name:     "no override for this provider+model keeps the default",
			provider: "openai",
			model:    "gpt-4o",
			overrides: map[string]map[string]ModelPricingOverride{
				"anthropic": {"claude-opus": {InputPer1M: f(99)}},
			},
			want:      ModelPricing{InputPer1M: 2.5, OutputPer1M: 10, CachedPer1M: 1.25, ReasoningPer1M: 15, CacheCreationPer1M: 2.5},
			wantFound: true,
		},
		{
			name:     "partial override replaces only its own fields",
			provider: "openai",
			model:    "gpt-4o",
			overrides: map[string]map[string]ModelPricingOverride{
				"openai": {"gpt-4o": {InputPer1M: f(1.0)}},
			},
			want:      ModelPricing{InputPer1M: 1.0, OutputPer1M: 10, CachedPer1M: 1.25, ReasoningPer1M: 15, CacheCreationPer1M: 2.5},
			wantFound: true,
		},
		{
			name:     "full override replaces every priced field",
			provider: "openai",
			model:    "gpt-4o",
			overrides: map[string]map[string]ModelPricingOverride{
				"openai": {"gpt-4o": {InputPer1M: f(1.0), OutputPer1M: f(2.0), CachedPer1M: f(0.1)}},
			},
			want:      ModelPricing{InputPer1M: 1.0, OutputPer1M: 2.0, CachedPer1M: 0.1, ReasoningPer1M: 15, CacheCreationPer1M: 2.5},
			wantFound: true,
		},
		{
			name:     "override on a model with no default still reports found",
			provider: "unknown-provider",
			model:    "unknown-model",
			overrides: map[string]map[string]ModelPricingOverride{
				"unknown-provider": {"unknown-model": {InputPer1M: f(5), OutputPer1M: f(10)}},
			},
			want:      ModelPricing{InputPer1M: 5, OutputPer1M: 10},
			wantFound: true,
		},
		{
			name:      "no default and no override reports not found",
			provider:  "unknown-provider",
			model:     "unknown-model",
			overrides: nil,
			want:      ModelPricing{},
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := GetPricingForModelWithOverrides(tt.provider, tt.model, tt.overrides)
			if found != tt.wantFound {
				t.Fatalf("found = %v, want %v", found, tt.wantFound)
			}
			if got != tt.want {
				t.Errorf("GetPricingForModelWithOverrides(%q, %q) = %+v, want %+v", tt.provider, tt.model, got, tt.want)
			}
		})
	}
}

// GetPricingForModel's existing signature and behaviour must be completely
// unaffected by adding the overrides variant: every caller that does not pass
// an overrides map keeps working exactly as before.
func TestGetPricingForModelUnchanged(t *testing.T) {
	got, ok := GetPricingForModel("openai", "gpt-4o")
	want := ModelPricing{InputPer1M: 2.5, OutputPer1M: 10, CachedPer1M: 1.25, ReasoningPer1M: 15, CacheCreationPer1M: 2.5}
	if !ok || got != want {
		t.Errorf("GetPricingForModel(openai, gpt-4o) = %+v, %v, want %+v, true", got, ok, want)
	}
}
