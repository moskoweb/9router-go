package db

import (
	"database/sql"
	"fmt"
	"time"

	"9router/proxy/internal/pricing"
)

// pricingOverrideTable is declared in keiRouterTables and mirrored in
// postgresTables; these constants keep the readers and writers from drifting
// on the spelling.
const (
	pricingOverrideTable       = "pricing_overrides"
	pricingOverrideProviderCol = "provider"
	pricingOverrideModelCol    = "model"
	pricingOverrideInputCol    = "input_per_million"
	pricingOverrideOutputCol   = "output_per_million"
	pricingOverrideCachedCol   = "cached_per_million"
	pricingOverrideUpdatedCol  = "updated_at"
)

// GetPricingOverrides returns every stored override grouped by provider then
// model, the shape internal/pricing.GetPricingForModelWithOverrides and the
// dashboard handler both consume. One query for the whole table: the
// dashboard's GET renders every provider's pricing at once, so a per-model
// query here would turn one page load into one query per catalog entry
// (AGENTS.md §4.A).
func (r *Repo) GetPricingOverrides() (map[string]map[string]pricing.ModelPricingOverride, error) {
	out := map[string]map[string]pricing.ModelPricingOverride{}
	if r == nil || r.db == nil {
		return out, nil
	}

	rows, err := r.db.Query( //nolint:noctx
		"SELECT " + pricingOverrideProviderCol + ", " + pricingOverrideModelCol + ", " +
			pricingOverrideInputCol + ", " + pricingOverrideOutputCol + ", " + pricingOverrideCachedCol +
			" FROM " + pricingOverrideTable,
	)
	if err != nil {
		return nil, fmt.Errorf("get pricing overrides: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var provider, model string
		var input, output, cached sql.NullFloat64
		if err := rows.Scan(&provider, &model, &input, &output, &cached); err != nil {
			return nil, fmt.Errorf("scan pricing override: %w", err)
		}
		if out[provider] == nil {
			out[provider] = map[string]pricing.ModelPricingOverride{}
		}
		out[provider][model] = pricing.ModelPricingOverride{
			InputPer1M:  nullFloatPtr(input),
			OutputPer1M: nullFloatPtr(output),
			CachedPer1M: nullFloatPtr(cached),
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pricing overrides: %w", err)
	}
	return out, nil
}

// nullFloatPtr converts a nullable scan result to the override's pointer
// shape: NULL in the database is "no correction for this rate", not zero.
func nullFloatPtr(n sql.NullFloat64) *float64 {
	if !n.Valid {
		return nil
	}
	v := n.Float64
	return &v
}

// SetPricingOverride upserts one provider+model row. Only the non-nil fields
// of override are written; a caller that wants to leave a rate at its default
// passes nil for that field rather than re-sending the resolved default, so a
// later change to the static table still flows through for that rate.
//
// ON CONFLICT ... DO UPDATE replaces the whole row rather than merging
// column-by-column with the existing one: a PATCH payload is the operator's
// complete statement of what to override for that model, matching the
// upstream route's "set these rates" semantics rather than a per-field patch.
func (r *Repo) SetPricingOverride(provider, model string, override pricing.ModelPricingOverride) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("set pricing override %s/%s: nil repo", provider, model)
	}
	if provider == "" || model == "" {
		return fmt.Errorf("set pricing override: provider and model are required")
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.Exec( //nolint:noctx
		"INSERT INTO "+pricingOverrideTable+" ("+
			pricingOverrideProviderCol+", "+pricingOverrideModelCol+", "+
			pricingOverrideInputCol+", "+pricingOverrideOutputCol+", "+pricingOverrideCachedCol+", "+
			pricingOverrideUpdatedCol+
			") VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT ("+pricingOverrideProviderCol+", "+pricingOverrideModelCol+
			") DO UPDATE SET "+
			pricingOverrideInputCol+" = excluded."+pricingOverrideInputCol+", "+
			pricingOverrideOutputCol+" = excluded."+pricingOverrideOutputCol+", "+
			pricingOverrideCachedCol+" = excluded."+pricingOverrideCachedCol+", "+
			pricingOverrideUpdatedCol+" = excluded."+pricingOverrideUpdatedCol,
		provider, model, override.InputPer1M, override.OutputPer1M, override.CachedPer1M, now,
	)
	if err != nil {
		return fmt.Errorf("set pricing override %s/%s: %w", provider, model, err)
	}
	return nil
}

// ResetPricingOverride deletes one provider+model row, restoring the static
// default. Deleting an absent row is not an error: a reset on a model that
// never had an override is already the desired state.
func (r *Repo) ResetPricingOverride(provider, model string) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("reset pricing override %s/%s: nil repo", provider, model)
	}
	if provider == "" || model == "" {
		return fmt.Errorf("reset pricing override: provider and model are required")
	}
	if _, err := r.db.Exec( //nolint:noctx
		"DELETE FROM "+pricingOverrideTable+" WHERE "+pricingOverrideProviderCol+
			" = ? AND "+pricingOverrideModelCol+" = ?",
		provider, model,
	); err != nil {
		return fmt.Errorf("reset pricing override %s/%s: %w", provider, model, err)
	}
	return nil
}

// ResetAllPricingOverrides clears every stored override in one statement,
// restoring every model to its static default. Used by the dashboard's
// "reset all pricing" action; a single DELETE needs no transaction since it
// is already atomic.
func (r *Repo) ResetAllPricingOverrides() error {
	if r == nil || r.db == nil {
		return fmt.Errorf("reset all pricing overrides: nil repo")
	}
	if _, err := r.db.Exec("DELETE FROM " + pricingOverrideTable); err != nil { //nolint:noctx
		return fmt.Errorf("reset all pricing overrides: %w", err)
	}
	return nil
}
