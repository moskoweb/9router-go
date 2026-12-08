### Migrate native `<select>` to `Select`/`Combobox` primitives (ui-reform fase C — selects slice)

Part of the UI reform wave (§6.I of `AGENTS.md`). Migrates a slice of the
85-site, 43-file native-`<select>` audit to the new `lib/ui/Select.svelte` /
`lib/ui/Combobox.svelte` primitives landed on `feat/ui-reform-B-primitives`.

- **17 `<select>` migrated**: 14 to `Select` (short, non-searchable option
  lists), 3 to `Combobox` (long/variable-length option lists: provider prefix
  filter, preset picker, proxy pool picker).
- Files touched:
  - `web/src/components/JailbreakView.svelte` — 5 selects (preset sort, rows
    per page x2, provider-prefix filter, batch-rebind preset picker).
  - `web/src/components/ProfileSettingsView.svelte` — 11 selects (session
    timeout, auth mode, fallback strategy, combo strategy, observability
    mode, diagnostics retention, usage ledger retention, animation level,
    display currency, sidebar preset, usage-dashboard preset).
  - `web/src/components/QuotaTrackerView.svelte` — 3 selects (account status
    filter, Codex quota sort, accounts-per-page).
  - `web/src/components/ProxyPoolsView.svelte` — 1 select (sort order).
  - `web/src/components/analytics/UsageBreakdownTable.svelte` — 1 select
    (breakdown table view).
  - `web/src/components/security/SecurityPanel.svelte` — 3 selects (policy
    scope filter, policy-editor scope, policy-editor action).
  - `web/src/components/media/SttExampleCard.svelte` — 3 selects (model
    picker → `Combobox`, response format, timestamps granularity).
  - `web/src/components/media/NoAuthProxyCard.svelte` — 2 selects (proxy pool
    → `Combobox`, rotation strategy).
  - `web/src/components/connections/ProviderDetailView.svelte` — 2 selects
    (free-proxy-pool picker → `Combobox`, connection display-sort order).
    **Note for Fase D (file decomposition)**: this PR only touches these two
    existing `<select>` sites in `ProviderDetailView.svelte` for the select→
    primitive swap; it does not restructure or split the file. The two
    selects that were already migrated as this wave's proof of concept
    ("Thinking:" picker, "Model type" in `AddCustomModelModal.svelte`) were
    left untouched.

- **`TokenSaverView.svelte`, `CacheAnalyticsView.svelte`,
  `CompressionAnalyticsView.svelte`**: audited, contain zero native
  `<select>` tags — nothing to migrate.
- **`web/src/components/media/MediaProviderDetail.svelte` and
  `TtsExampleCard.svelte`**: skipped — concurrently modified by the
  `feat/ui-reform-C-modals-cards` branch (Modal/Card migration). Left for a
  follow-up pass after that branch merges, to avoid a conflicting rewrite of
  the same `<select>` blocks.
- **No optgroup exceptions encountered** in this slice — every native
  `<select>` migrated here used a flat option list; `Select`/`Combobox` do
  not support `<optgroup>` and none was needed.

Selection rule applied: ≤ ~8 short options with no need to type-to-filter →
`Select`; many/variable-length options (provider ids, preset ids, proxy pool
names) → `Combobox`.

Validation: `go build ./...` passes (after the standard `web/dist` stub for
`//go:embed`). Svelte type-check/oxlint/e2e deferred to the consolidated
final review for the whole ui-reform wave, per explicit instruction — not run
in this pass.
