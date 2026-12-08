### UI reform: migrate remaining manual overlays to `Modal.svelte` and manual panels to `Card.svelte` (wave 2)

Part of the §6.I "UI Primitives — Mandatory Component Usage" reform. This
slice picks up the modals and cards left over after the first modals/cards
wave (`.changes/ui-reform-C-modals-cards.md`), scoped to `connections/`,
`combos/`, `keys/`, `TopBar.svelte`, `QuotaTrackerView.svelte` and the
`analytics/` card targets.

#### Modals migrated to `Modal.svelte` (19 dialogs across 15 files)

- `connections/ModelCapsEditorModal.svelte` — the per-model capability editor.
- `connections/EditConnectionModal.svelte` — shared edit-connection dialog
  (Providers tab and Quota Tracker).
- `connections/ExportKeysModal.svelte` — export stored keys for a provider.
- `connections/ProviderHeaderOverridesModal.svelte` — per-provider custom
  outbound headers.
- `connections/FreePiConnectModal.svelte` — Free Pi GitHub device-code sign-in.
- `connections/ConnectionPickerModal.svelte` — API key connection allowlist
  picker.
- `combos/ComboPickerModal.svelte` — API key combo allowlist picker.
- `combos/ModelPickerModal.svelte` — model picker shared by combos/vision/
  audio/judge/router/key targets (dynamic title derived from `target`).
- `connections/ModelImportPreview.svelte` — "Preview Fetch Models" staging
  panel (see exception below).
- `connections/AddConnectionModal.svelte` — single/bulk Add Connection dialog.
- `TopBar.svelte` — "Donate" and "Logout is not required" notice (2 dialogs).
- `keys/ApiKeyPolicyModal.svelte` — the API key policy editor.
- `QuotaTrackerView.svelte` — "Redeem a Claude/Codex reset credit" and
  "Redeem a GLM reset card" (2 dialogs).
- `connections/ProviderDetailView.svelte` — "Risk Notice", "Connect
  {provider}" (OAuth/Antigravity/Kiro device flows), and "Apply Proxy"
  (3 dialogs; the proxy dropdown's own `fixed inset-0` click-away backdrop at
  line ~4598 is not a dialog and was left alone).

All manual backdrop/Escape-key handlers (`pushEscapeHandler` effects,
`<svelte:window onkeydown>`, inline `onclick={(e) => e.target === e.currentTarget && ...}`)
were removed in favor of `Modal.svelte`'s shared `escapeStack` (topmost-dialog
Escape, overlay click-to-close, background-scroll lock).

#### Cards migrated to `Card.svelte` (panels)

- `connections/ProviderDetailView.svelte`: "Compatible Node details", "Free
  Provider" (no-auth proxy panel), "Connections" panel (3 panels).
- `connections/AvailableModelsSection.svelte`: both branches of the "Available
  Models" card (compatible-node layout and registered-provider grid).
- `LoginView.svelte`: the login/setup-wizard panel.
- `analytics/SummaryKpiCards.svelte`: all 6 KPI tiles.
- `analytics/UsageDashboard.svelte`: the per-card stat tiles in the lifetime
  detail block.
- `analytics/ComboFlowCard.svelte`: the combo-flow panel (see exception
  below).
- `analytics/AnalyticsView.svelte`: the "Recent Requests" fixed-height panel.

#### Documented exceptions (not forced into the primitive)

- `ModelCapsEditorModal.svelte`, `ProviderHeaderOverridesModal.svelte`: title +
  subtitle header moved to the top of the body, same shape as the C-wave
  exceptions — `Modal.svelte`'s header slot only accepts a plain string
  `title` + glyph `icon`.
- `ExportKeysModal.svelte`: dynamic title (`Export Keys — {providerName}`)
  passed as a template-literal `title` prop; fits the plain-string slot
  without exception.
- `ModelImportPreview.svelte`: fixed header/toolbar/action-row/footer with a
  single scrolling chip grid in the middle (460+ model catalogs). Rendered at
  `size="full"` with `showTrafficLights={false}` and a `-m-6 flex h-[75vh]
  flex-col` wrapper that overrides Modal's own body padding/scroll, because
  the header needs a live result-count badge beside the title (no header
  snippet exists) and the footer needs running totals + pagination that
  Modal's single `justify-end` footer row does not fit without stretching.
- `keys/ApiKeyPolicyModal.svelte`: header carries the key's id as a secondary
  line under the title (kept in body, same shape as above). The Save button
  lives in the `footer` snippet, which renders outside the `<form>` element
  Svelte does not let a snippet nest inside — it calls `save()` directly via
  `onclick` instead of a `type="submit"` + `form="id"` association.
- `combos/ModelPickerModal.svelte`, `combos/ComboPickerModal.svelte`,
  `connections/ConnectionPickerModal.svelte`: the info banner and search bar
  are kept in the body (not a header snippet) since they are part of the
  picker's own interaction, not decoration; only the traffic-lights/title
  chrome was replaced by `Modal.svelte`'s own header.
- `ProviderDetailView.svelte` "Connect {providerName}" (OAuth modal): the body
  has conditional branches (Kiro method picker, device-code flow, manual
  callback) ending in an inline Cancel/Connect button row deep inside one
  `{#if}` branch; kept as body content rather than forced into the `footer`
  snippet, since the buttons' behavior and visibility depend on which
  sub-flow is active.
- `ProviderDetailView.svelte` "Compatible Node details" card: header is a
  title+URL block on the left against a five-button action cluster on the
  right — wider than Card's single-line title+action row — so the whole
  header stays as body content inside a plain `<Card>` wrapper.
- `analytics/ComboFlowCard.svelte`: `Card.svelte` has no attribute
  passthrough (no `role`/`aria-label`), so the `role="region"
  aria-label="Combo flow"` landmark moved from the removed `<section>` onto a
  plain `<div>` nested one level inside `<Card padding="none">`. The `.cf-*`
  styles in `index.css` already carry their own padding, so the Card wrapper
  uses `padding="none"`.

#### Scope note

This slice covers `connections/`, `combos/`, `keys/`, `TopBar.svelte`,
`QuotaTrackerView.svelte`, `LoginView.svelte` and the `analytics/` card
targets — the remainder of the C-wave's documented scope split. No other
areas were touched.

#### Verification

- `go build ./...` passes after every file (web/dist stub per AGENTS.md §7
  note; no Go source touched).
- Manual brace/div-depth balance check (`{#if}`/`{#each}`/`{#snippet}` and
  `<div>`/`</div>` counts) on every touched file, matching counts before and
  after each edit.
- `bun`/`svelte-check`/`bun run e2e` are unavailable in this sandbox (no `bun`
  binary); deferred to the consolidated final review across all parallel
  slices of this wave, per instruction.
