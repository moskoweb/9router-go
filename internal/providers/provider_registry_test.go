package providers

import "testing"

// nace, uc-web and veoaifree-web had working executor configs in providers.go
// but no ProviderRegistry entry, so GetCatalogByCategory() never surfaced
// them to the dashboard. This pins the fix: each must be registered and its
// resolved ModelPrefix must match the alias the executor/aliases.go already
// routes (drex -> nace, uc -> uc-web, veo-free -> veoaifree-web).
func TestMissingDashboardProvidersNowRegistered(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		wantAlias string
	}{
		{name: "nace registered with drex alias", id: "nace", wantAlias: "nace"},
		{name: "uc-web registered with uc alias", id: "uc-web", wantAlias: "uc"},
		{name: "veoaifree-web registered with veo-free alias", id: "veoaifree-web", wantAlias: "veo-free"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meta, ok := ProviderRegistry[tt.id]
			if !ok {
				t.Fatalf("ProviderRegistry[%q] missing: provider invisible on the dashboard catalog", tt.id)
			}
			if meta.ID != tt.id {
				t.Errorf("ProviderRegistry[%q].ID = %q, want %q", tt.id, meta.ID, tt.id)
			}

			// ResolveAlias(alias) must resolve back to this provider: the
			// published prefix round-trips through the router.
			if got := ResolveAlias(tt.wantAlias); got != tt.id {
				t.Errorf("ResolveAlias(%q) = %q, want %q", tt.wantAlias, got, tt.id)
			}

			// GetProviderAlias(id) is what the catalog publishes as
			// ModelPrefix (see category.go); it must be the same alias the
			// executor routes requests under.
			if got := GetProviderAlias(tt.id); got != tt.wantAlias {
				t.Errorf("GetProviderAlias(%q) = %q, want %q", tt.id, got, tt.wantAlias)
			}

			// The executor config in providers.go must still exist, or the
			// catalog entry would advertise a provider the router can't serve.
			if _, ok := KnownProviders[tt.id]; !ok {
				t.Errorf("KnownProviders[%q] missing: catalog entry has no executor config", tt.id)
			}
		})
	}
}
