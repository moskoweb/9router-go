### UI reform — connections/*: remaining hand-styled Input/Select/Combobox

Migrated the hand-styled text inputs and size-less Select/Combobox controls
remaining in `web/src/components/connections/` (excluding
`ProviderDetailView.svelte` and `AvailableModelsSection.svelte`, migrated
separately) to the shared `Input.svelte`/`Select.svelte`/`Combobox.svelte`
primitives, per `.planning/UI-AUDIT-REPORT.md`.

- `ProvidersOverviewGrid.svelte` — 1 search `<input>` → `Input size="sm"
  icon="search"`, matching the `Select size="sm"` status filter beside it
  (audit item `ProvidersOverviewGrid.svelte:79-84`).
- `AddConnectionModal.svelte` — 16 hand-styled `<input type="text|password|
  number">` fields (name, Ollama host, API key, 4× AWS credentials, DeepSeek
  cookie, OpenDesign control key, default model, Cloudflare account id, 4×
  Azure fields, priority) → `Input`, dropping the now-unused `inputCls`
  constant. The Region `Select` and Proxy Pool `Combobox` (audit item
  `AddConnectionModal.svelte:1061`) gained explicit `size="md"`.
- `EditConnectionModal.svelte` — 2 inputs (name, priority) → `Input
  size="sm"`. The credential `<input type="password">` keeps its native form:
  `autocomplete="off"`/`spellcheck="false"` are not props on `Input.svelte`.
- `ConnectionPickerModal.svelte` — 1 search field + its manual clear
  `<button>` → `Input size="sm" icon="search"` + `IconButton`.
- `ModelSearchBar.svelte` — 1 search `<input>` → `Input size="sm"
  icon="search"`.
- `AddProviderFromLinkModal.svelte` — 4 inputs (Base URL, Prefix, API key,
  Connection name) → `Input size="sm"`, matching the `SegmentedControl
  size="sm"` rows in the same card.
- `ShareProviderModal.svelte` — 3 filter inputs (capability/context/limit) →
  `Input size="sm"`, matching the `Combobox size="sm"` already in this
  modal. The bulk-row name field (`aria-label`, no visible label) and the
  note field (`maxlength="200"`) keep their native `<input>`: neither
  attribute is exposed by `Input.svelte`.
- `AddCompatibleNodeModal.svelte`, `EditCompatibleNodeModal.svelte`,
  `AddCustomModelModal.svelte` — 1 `Select` each gained explicit `size="md"`.
- `CustomJsonFields.svelte` — 3 `Select`s (HTTP Method, Authentication, extra
  field Value type) gained explicit `size="md"`.

**Deliberately left untouched** (native `<input>` kept, with the reason):
- `AddCustomModelModal.svelte` (Model ID, Context window, Max output) —
  `readonly`, `onkeydown` (paste detection), `inputmode="numeric"`,
  `aria-describedby`/`aria-invalid` are not exposed by `Input.svelte`.
- `ProviderHeaderOverridesModal.svelte` (header name/value rows) — per-row
  dynamic `aria-label` is not exposed by `Input.svelte`.
- `ModelCapsEditorModal.svelte` (numeric override field) — dynamic
  `aria-label` is not exposed.
- `ModelImportPreview.svelte` (catalogue search, page-jump) — `bind:this`
  for autofocus is not exposed by `Input.svelte`.
- Every `type="checkbox"` and `type="file"` input across the directory
  (out of scope: this pass covers text inputs and Select/Combobox size
  only).

All instances were verified against the sibling controls in the same
row/modal before choosing `sm` vs `md`, per `web/DESIGN-SYSTEM.md`.

**Verification**: `go build ./...` clean; `svelte-check` 0 errors (same
baseline as before); `oxlint --deny-warnings` 0/0; `bun test src scripts`
1167 pass / 0 fail (unchanged from baseline); e2e suites touching the
migrated files (`connectionIgnoreRateLimit`, `optionalProviderPrefix`,
`customProviderForm`, `customModelExtraBody`, `customModelEditDelete`,
`mediaAddConnection`, `selectEscapeStack`) pass against a real built binary.
Two pre-existing e2e failures (`modelImportPreview.test.ts`,
`freepiPollCadence.test.ts`, `mobileApiKeys.test.ts`) were confirmed to
fail identically on the pre-change tree and are unrelated to this change.
