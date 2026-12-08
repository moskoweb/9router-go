### feat(providers): register nace, uc-web and veoaifree-web in the dashboard catalog

`nace` (Nace Drex, System One decision models), `uc-web` (Uncensored.com image
+ video) and `veoaifree-web` (veoaifree.com free tier) already had working
`ProviderConfig` executor entries in `internal/providers/providers.go`, but no
`ProviderMeta` entry in `internal/providers/provider_registry.go` — so
`GetCatalogByCategory()` never surfaced them and the dashboard could not show
or configure them, even though a connection against them already routed
correctly.

Added the three `ProviderMeta` entries (category, auth type, colour, icon,
service kinds, website/notice) following the neighbouring entries' style, plus
the matching `RegistryAliases` rows (`nace`, `uc-web` -> `uc`,
`veoaifree-web` -> `veo-free`) so `GetProviderAlias`/`ResolveAlias` publish and
resolve the same prefix the executor and `aliases.go` already route under —
required by the existing `TestCatalogModelPrefixMatchesPublishedAlias` /
`TestCatalogAliasResolvesBackToItsOwnProvider` sweep tests, which would
otherwise publish the bare provider id instead of the routed alias.

Updated `wiki/providers.md`'s API key and Web session cookie sections so
`TestWikiMentionsProviders` (tools/sitegen) stays green — every registry
provider must be documented in the same PR that adds it.

Added `internal/providers/provider_registry_test.go` pinning that all three
ids are registered, resolve through their expected alias, and still have a
`KnownProviders` executor entry.

### feat(pricing): editable pricing overrides via GET/PATCH/DELETE /api/pricing

Ports upstream's pricing editor (`src/app/api/pricing/route.js`,
`src/lib/db/repos/pricingRepo.js`): an operator can now correct the
input/output/cached rate for any provider+model and have it persist, instead
of every rate being 100% hardcoded in `internal/pricing/tables.go`.

- **Schema**: new `pricing_overrides` table (provider, model,
  input_per_million, output_per_million, cached_per_million, updated_at;
  PRIMARY KEY (provider, model)) added to both `internal/db/schema.go`
  (`keiRouterTables`) and `internal/db/schema_postgres.go` (`postgresTables`),
  following the existing `model_cap_overrides` twin exactly (same sparse
  per-rate-correction shape). `REAL` maps to `DOUBLE PRECISION` on the PG side,
  the same mapping `usageHistory.cost` already uses.
- **Repo layer**: `internal/db/pricing_overrides.go`
  (`GetPricingOverrides`/`SetPricingOverride`/`ResetPricingOverride`/
  `ResetAllPricingOverrides`), styled after `internal/db/modelaccess.go`.
- **Merge**: `pricing.GetPricingForModelWithOverrides` (new, additive) applies
  a stored partial override over the static default field-by-field (a nil
  override field keeps the default). `pricing.GetPricingForModel`'s existing
  signature and behaviour are completely unchanged — every current caller
  (cache_analytics, compression_analytics, combo_cascade, provider_prefs,
  provider_sort, usage, model_caps, format) keeps working exactly as before.
  `pricing.ModelPricingOverride` lives in `internal/pricing` (not
  `internal/db`) to avoid an import cycle, since `internal/db` already imports
  `internal/pricing`.
- **Handler**: `internal/handlers/dashboard/pricing.go`
  (`HandleGetPricing`/`HandlePatchPricing`/`HandleResetPricing`), validating
  PATCH payloads the same way upstream's route.js does (every field must be a
  known rate name and a non-negative number, or the whole PATCH is refused
  before anything is written).
- **Routes**: `GET/PATCH/DELETE /api/pricing` registered in both
  `internal/handlers/router.go` (production server) and
  `internal/handlers/dashboard/routes.go` (tests-only table), matching the
  existing dual-registration pattern used for `/api/providers/catalog` and
  `/api/settings`.

**Design decisions not specified by the task:**
- `reasoning`/`cache_creation` are accepted on PATCH (so a client sending the
  full upstream wire shape is not refused with 400) but are not yet persisted
  — there is no column for them in the schema given, and the task did not
  specify how they factor into the stored override.
- PATCH replaces the whole stored row for a provider+model (same as upstream's
  `updatePricing`: `merged[model] = pricing` wholesale, not a per-field
  merge). A second PATCH clears any rate omitted from the new payload, which
  can surprise a client sending genuinely partial field-by-field updates
  across multiple requests — upstream has the same behaviour.
- `DELETE /api/pricing` mirrors upstream's three-level reset (`?provider=
  &model=` resets one row, `?provider=` alone resets every model under it,
  neither resets everything) even though the task's repo-layer spec only asked
  for `ResetPricingOverride`/`ResetAllPricingOverrides`; the provider-wide
  reset is implemented in the handler by listing + resetting each row rather
  than a new repo method, since the handler was the only caller.
