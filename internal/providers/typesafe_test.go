package providers

import (
	"slices"
	"testing"
)

func TestTypeSafeSystemOneCatalog(t *testing.T) {
	cfg, ok := KnownProviders["typesafe"]
	if !ok || cfg.BaseURL != "" || cfg.SystemoneURL != "https://api.typesafe.ai/v1/systemone" {
		t.Fatalf("unexpected TypeSafe config: %+v", cfg)
	}
	want := []string{"jev-latest", "jev-1.14.0", "jev-1.13.0"}
	if got := GetProviderModels("typesafe"); !slices.Equal(got, want) {
		t.Fatalf("TypeSafe catalog = %v, want %v", got, want)
	}
	for _, model := range want {
		t.Run(model, func(t *testing.T) {
			if kind := GetProviderModelKind("typesafe", model); kind != "systemone" {
				t.Errorf("kind = %q, want systemone", kind)
			}
			caps := GetCapabilitiesForModel("typesafe", model)
			detail := GetCapabilitiesDetailForModel("typesafe", model)
			if caps.ContextWindow != 64000 || detail.ContextWindow != 64000 || detail.MaxOutput != 0 {
				t.Errorf("request context = %d/%d, completion budget = %d; want 64000/64000 and no completion budget", caps.ContextWindow, detail.ContextWindow, detail.MaxOutput)
			}
			if !detail.Vision || detail.Tools || detail.Reasoning {
				t.Errorf("unexpected decision capabilities: %+v", detail)
			}
		})
	}
}
