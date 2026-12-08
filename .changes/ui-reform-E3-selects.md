### Migrate native `<select>` to `Select`/`Combobox` primitives (ui-reform fase E3 — remaining selects slice)

Part of the UI reform wave (§6.I of `AGENTS.md`). Migrates the remaining
34-file native-`<select>` slice (after the earlier fase C wave covered 17
sites) to `lib/ui/Select.svelte` / `lib/ui/Combobox.svelte`.

- **49 native `<select>` migrated across 33 files**: 32 to `Select` (short,
  non-searchable option lists), 17 to `Combobox` (variable-length lists:
  API keys, proxy pools, presets, model catalogs, connections, plans).
- Files touched (one commit per file):
  - `web/src/components/EndpointView.svelte` — 3 selects (buyer-key preset,
    tunnel connection method, Tailscale auth mode).
  - `web/src/components/KeywordRules.svelte` — 1 select (keyword match mode).
  - `web/src/components/PlaygroundView.svelte` — 1 select → `Combobox`
    (API key to bill the turn to).
  - `web/src/components/SettingsView.svelte` — 1 select (provider health
    reset picker).
  - `web/src/components/TerminalView.svelte` — 1 select (console log level).
  - `web/src/components/TranslatorWorkbenchView.svelte` — 1 select
    (translate step, numeric value coerced to/from string).
  - `web/src/components/cli-tools/CliToolConfigForm.svelte` — 1 select →
    `Combobox` (API key picker).
  - `web/src/components/cli-tools/HermesToolCard.svelte` — 1 select →
    `Combobox` (API key picker).
  - `web/src/components/cli-tools/PiModelsEditor.svelte` — 3 selects: model
    picker → `Combobox`, context window + max tokens → `Select` (numeric
    values coerced to/from string for the component's string-only API).
  - `web/src/components/combos/ComboCard.svelte` — 2 selects: strategy →
    `Combobox` (14 options), window mode → `Select`.
  - `web/src/components/combos/CombosView.svelte` — 1 select → `Combobox`
    (bulk strategy picker, with a "Set strategy…" placeholder instead of a
    disabled first option).
  - `web/src/components/combos/CreateComboModal.svelte` — 3 selects (smart
    rule mode, smart rule effect, member sort key).
  - `web/src/components/connections/AddCompatibleNodeModal.svelte` — 1
    select (API type).
  - `web/src/components/connections/AddConnectionModal.svelte` — 2 selects:
    region → `Select`, proxy pool → `Combobox`.
  - `web/src/components/connections/CustomJsonFields.svelte` — 3 selects
    (HTTP method, auth type, per-field value type).
  - `web/src/components/connections/EditCompatibleNodeModal.svelte` — 1
    select (API type).
  - `web/src/components/connections/EditConnectionModal.svelte` — 1 select
    (weekly quota reset day).
  - `web/src/components/connections/FreebuffSessionBanner.svelte` — 1
    select → `Combobox` (model to switch to).
  - `web/src/components/connections/ModelCapsEditorModal.svelte` — 1 select
    (boolean override: Auto/Yes/No).
  - `web/src/components/connections/ModelFilterChips.svelte` — 1 select
    (sort models).
  - `web/src/components/connections/ModelImportPreview.svelte` — 1 select
    (sort the import preview list).
  - `web/src/components/connections/ProvidersOverviewGrid.svelte` — 1
    select (status filter).
  - `web/src/components/connections/ShareProviderModal.svelte` — 1 select →
    `Combobox` (connection to share a key from).
  - `web/src/components/jailbreak/JailbreakKeyScope.svelte` — 2 selects →
    `Combobox` (API key, preset for this key).
  - `web/src/components/jailbreak/JailbreakPlayground.svelte` — 1 select →
    `Combobox` (API key to resolve as).
  - `web/src/components/jailbreak/JailbreakTester.svelte` — 1 select →
    `Combobox` (API key to test as).
  - `web/src/components/keys/ApiKeyPolicyModal.svelte` — 2 selects: plan →
    `Combobox`, budget period → `Select`.
  - `web/src/components/keys/ApiKeysTable.svelte` — 1 select (sort keys).
  - `web/src/components/media/MediaProviderDetail.svelte` — 4 selects:
    model picker + connection picker → `Combobox`, search type + fetch
    format → `Select`.
  - `web/src/components/media/TtsExampleCard.svelte` — 2 selects: model
    picker → `Combobox`, output format → `Select`.
  - `web/src/components/plans/PlansView.svelte` — 1 select (budget period).
  - `web/src/components/quota/ClaudeCacheTtl.svelte` — 1 select (prompt
    cache TTL).
  - `web/src/components/settings/ModelHealthPanel.svelte` — 1 select
    (probe scope).

- **No optgroup exceptions encountered** — every native `<select>` migrated
  here used a flat option list; `Select`/`Combobox` do not support
  `<optgroup>` and none was needed.
- **Orphan `<label for>` cleanup**: every migrated field whose original
  `<label for="id">` pointed at the removed native `<select>`'s `id` was
  rewritten to a plain `<span>` (bits-ui's trigger carries its own
  `aria-label`, so the association is redundant and a dangling `for` is
  worse than none).
- **Narrow-literal `onChange` casts**: two sites bind `Select`'s
  string-typed `onChange(value: string)` to a state variable typed as a
  narrower union (`'chat' | 'responses'` in `Add/EditCompatibleNodeModal`'s
  API-type picker); both now cast the callback value back to the union,
  caught by `svelte-check` (not by `go build`).
- **Dead CSS constants removed**: `selectCls`/`selectWrapCls` in
  `AddConnectionModal.svelte` and `CustomJsonFields.svelte` had no more
  callers after their native `<select>`s were replaced.

### e2e test updates (driven by the primitive swap)

`lib/ui/Select.svelte` / `Combobox.svelte` render as a `combobox` role +
listbox popover (bits-ui), not a native `<select>`, so every e2e test that
drove a migrated control via `selectOption`/`inputValue`/`option[value=]`
had to move to `getByRole('combobox', ...)` + click-to-open + click-the-option:

- `web/e2e/pi_models.test.ts` — Pi Models picker (`PiModelsEditor.svelte`).
- `web/e2e/combo_expiry_first.test.ts` — combo strategy picker (`ComboCard.svelte`).
- `web/e2e/comboOrderStrategies.test.ts` — combo strategy picker (`ComboCard.svelte`).
- `web/e2e/personaKeyScope.test.ts` — API key / preset pickers
  (`JailbreakKeyScope.svelte`, `JailbreakPlayground.svelte`).

`web/e2e/leastBusyStrategy.test.ts` (`#fallback-strat` in
`ProfileSettingsView.svelte`) was already migrated in the fase C wave and is
untouched here.

### Validation

- `go build ./...` passes after every single-file commit (34 checkpoints).
- `svelte-check --tsconfig tsconfig.app.json` via the project's pinned
  `oven/bun:1-alpine` Docker image: **0 errors**, matching the
  `web/scripts/svelte-check-baseline.json` baseline (`totalErrors: 0`). Two
  pre-existing errors surfaced by this slice (narrow-literal `onChange`
  casts, see above) were fixed before considering the slice complete; 73
  warnings remain, all pre-existing and unrelated to this change (a11y
  click-handler warnings in `TokenSaverView.svelte`/`TopBar.svelte`, and
  `$state` locally-captured-reference warnings in
  `AutoPingScheduleModal.svelte`).
- `bunx oxlint` / `bun test src scripts` / e2e Playwright run deferred to
  the consolidated final review for the whole ui-reform wave, consistent
  with the fase C precedent — not run in this pass beyond the svelte-check
  gate explicitly requested for this slice.
