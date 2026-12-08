package db

import (
	"testing"

	"9router/proxy/internal/pricing"
)

func ptrF(v float64) *float64 { return &v }

// The pricing editor stores one sparse override per provider+model, same
// shape as model_cap_overrides. These tests pin the round-trip, the partial
// (nil-field) merge, and that reset restores the static default by removing
// the row rather than leaving a stale one behind.
func TestPricingOverrideRoundTrip(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	if err := EnsureKeiRouterTables(database); err != nil {
		t.Fatalf("ensure keirouter tables: %v", err)
	}
	repo := NewRepo(database)

	overrides, err := repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("fresh lookup: %v", err)
	}
	if len(overrides) != 0 {
		t.Fatalf("fresh lookup = %#v, want empty", overrides)
	}

	override := pricing.ModelPricingOverride{InputPer1M: ptrF(1.5), OutputPer1M: ptrF(3.0)}
	if err := repo.SetPricingOverride("openai", "gpt-5", override); err != nil {
		t.Fatalf("set: %v", err)
	}

	overrides, err = repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	got, ok := overrides["openai"]["gpt-5"]
	if !ok {
		t.Fatalf("override vanished after write: %#v", overrides)
	}
	if got.InputPer1M == nil || *got.InputPer1M != 1.5 {
		t.Errorf("InputPer1M = %v, want 1.5", got.InputPer1M)
	}
	if got.OutputPer1M == nil || *got.OutputPer1M != 3.0 {
		t.Errorf("OutputPer1M = %v, want 3.0", got.OutputPer1M)
	}
	// CachedPer1M was never set, so it must read back as nil ("no
	// correction"), not as zero (which would mean "priced at $0").
	if got.CachedPer1M != nil {
		t.Errorf("CachedPer1M = %v, want nil", got.CachedPer1M)
	}

	// A second write upserts rather than duplicating: the table has a
	// composite primary key, and two rows for one pair would make the read
	// arbitrary.
	if err := repo.SetPricingOverride("openai", "gpt-5", pricing.ModelPricingOverride{CachedPer1M: ptrF(0.5)}); err != nil {
		t.Fatalf("second set: %v", err)
	}
	overrides, err = repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get after second set: %v", err)
	}
	if len(overrides) != 1 || len(overrides["openai"]) != 1 {
		t.Fatalf("stored more than one row for one pair: %#v", overrides)
	}
	got = overrides["openai"]["gpt-5"]
	// The second PATCH is a full replacement, matching the upstream route's
	// "these are the rates now" semantics, so the first write's InputPer1M
	// and OutputPer1M must be gone, not merged with the new CachedPer1M.
	if got.InputPer1M != nil {
		t.Errorf("InputPer1M survived a replacing write: %v", got.InputPer1M)
	}
	if got.CachedPer1M == nil || *got.CachedPer1M != 0.5 {
		t.Errorf("CachedPer1M = %v, want 0.5", got.CachedPer1M)
	}
}

func TestPricingOverrideReset(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	if err := EnsureKeiRouterTables(database); err != nil {
		t.Fatalf("ensure keirouter tables: %v", err)
	}
	repo := NewRepo(database)

	if err := repo.SetPricingOverride("anthropic", "claude-opus", pricing.ModelPricingOverride{InputPer1M: ptrF(10)}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := repo.ResetPricingOverride("anthropic", "claude-opus"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	overrides, err := repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get after reset: %v", err)
	}
	if _, ok := overrides["anthropic"]["claude-opus"]; ok {
		t.Fatalf("row survived reset: %#v", overrides)
	}

	// Reset on a model that never had an override is already the desired
	// state, not an error.
	if err := repo.ResetPricingOverride("anthropic", "claude-opus"); err != nil {
		t.Errorf("reset on absent row returned an error: %v", err)
	}
}

func TestPricingOverrideResetAll(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	if err := EnsureKeiRouterTables(database); err != nil {
		t.Fatalf("ensure keirouter tables: %v", err)
	}
	repo := NewRepo(database)

	if err := repo.SetPricingOverride("openai", "gpt-5", pricing.ModelPricingOverride{InputPer1M: ptrF(1)}); err != nil {
		t.Fatalf("set 1: %v", err)
	}
	if err := repo.SetPricingOverride("anthropic", "claude-opus", pricing.ModelPricingOverride{InputPer1M: ptrF(2)}); err != nil {
		t.Fatalf("set 2: %v", err)
	}
	if err := repo.ResetAllPricingOverrides(); err != nil {
		t.Fatalf("reset all: %v", err)
	}
	overrides, err := repo.GetPricingOverrides()
	if err != nil {
		t.Fatalf("get after reset all: %v", err)
	}
	if len(overrides) != 0 {
		t.Fatalf("rows survived reset all: %#v", overrides)
	}
}
