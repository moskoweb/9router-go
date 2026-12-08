### UI consistency reform — final sweep (wave N)

Closes out the remaining residue from the multi-wave UI-primitives reform
(F, G, H, I, K1-4, L1-6, M1-6). Scope was confirmed by grep against the
current tree before editing (not assumed from the prior audit), and every
raw-element exception below was verified by reading the target primitive's
actual source, per AGENTS.md §6.I.2.

#### Group 1 — files extracted in the M6 ProviderDetailView decomposition

These never passed through a dedicated UI-reform wave before now.

- **`ConnectionsCard.svelte`**: added `aria-pressed` to the email-privacy
  toggle button and `role="tablist"`/`role="tab"`/`aria-selected` to the
  Active/Error/Banned status tabs (kept as raw `<button>`s, not
  `SegmentedControl`, because each tab carries its own distinct semantic
  color — primary/red/orange — rather than one shared "selected" treatment).
- **`ConnectionRow.svelte`**: documented the proxy-dropdown trigger and its
  option rows as a genuinely different pattern (a positioned custom popover
  with option-list semantics, not `Menu`/`IconButton`'s shape) — left raw
  with an explanatory comment, no functional change.
- **`OAuthConnectModal.svelte`**: documented the seven Kiro auth-method
  picker cards as exceeding `Button`'s fixed single-row height scale (each
  card is icon + title + two-line description) — same precedent as
  `TokenSaverView`'s headroom-engine radio-card group. Left raw, no
  `!important` size override introduced.
- **`ApplyProxyModal.svelte`**: migrated the proxy-pool filter `<input
  type="search">` to `Input.svelte` (size="sm"); documented the
  rotate/unbind/per-pool picker buttons as the same two-line-card exception
  as OAuthConnectModal.

#### Group 2 — remaining manual inputs

- **`AvailableModelsSection.svelte`**: migrated the "Model ID" manual-add
  text input to `Input.svelte` (label, size="sm"). The other two `<input>`
  instances in this file are checkboxes (row selection), not text/number
  fields — out of `Input.svelte`'s scope, left as native checkboxes.
- **`QuotaTrackerView.svelte`**: migrated the custom-page-size number input
  to `Input.svelte` (size="sm").
- **`SettingsView.svelte`**: migrated all five feature-flag checkboxes
  (RTK, Caveman, Ponytail, ADHD, Require API Key) to `Toggle.svelte`, same
  precedent as the `ApiKeyPolicyModal`/`PlansView` `hardCutoff` migrations
  from earlier waves. Set `size="md"` on the provider-reset `Select`.
- **`ModelBatchBar.svelte`**: documented the header select-all checkbox as a
  genuine `Toggle.svelte` gap — `Toggle` has no tri-state/`indeterminate`
  mode, and this checkbox is genuinely three-valued (none/some/all
  selected). Left native, no functional change.
- **`FreePiConnectModal.svelte`**: documented the terms-acceptance checkbox
  as the correct semantic widget for a legal consent agreement (a switch
  would misrepresent a one-time acknowledgement as a toggleable preference).
  Left native, no functional change.
- **`ImportProviderModal.svelte`**: documented the hidden `type="file"`
  input as outside `Input.svelte`'s scope (no file-picker mode exists on
  the primitive). Left native, no functional change.
- **`cli-tools/PiModelsEditor.svelte`**: thinking-levels checkbox already
  correctly documented from an earlier wave as a native multi-select list,
  not a `Toggle`; confirmed still accurate, no change needed.
- **`combos/SmartPolicyModal.svelte`**: the `type="range"` slider was
  already correctly documented as having no `lib/ui` primitive; confirmed
  still accurate, no change needed.

#### Group 3 — remaining raw buttons in high-volume files

The large majority of counted raw `<button>`s in `QuotaTrackerView.svelte`,
`AvailableModelsSection.svelte`, `UsageBreakdownTable.svelte`,
`ModelImportPreview.svelte`, and `ApiKeysTable.svelte` were **already
correctly documented exceptions** from prior waves (sortable table-header
columns, dense metric/filter-chip rows, disclosure headers, hover-reveal row
glyphs, a provider dropdown with `<img>` triggers `Button` cannot render).
Confirmed each by reading the surrounding comment and the cited primitive's
source; no forced migrations that would have broken functionality.

Real fixes in this group:

- **`cli-tools/CliToolConfigForm.svelte`**: migrated the message-dismiss `✕`
  button and the env-var copy button to `IconButton.svelte`; migrated the
  six-way auto-compact-window picker from hand-rolled pill buttons to
  `SegmentedControl.svelte`. The Direct-Config/Manual tab pair was
  initially given `role="tab"` for a11y, then **reverted** after it broke
  `web/e2e/cliToolsPi.test.ts`'s `getByRole('button', { name: 'Manual Shell
  Setup' })` query — documented in the final comment instead.
- **`media/TtsExampleCard.svelte`**: documented the language-picker rows as
  needing `justify-content: space-between` (label + trailing group), which
  `Button`'s fixed centered template cannot express without an `!important`
  override.
- **`keys/ApiKeyPolicyModal.svelte`**: documented the three chip-remove `×`
  buttons (models/combos/connections allowlists) as a density exception —
  same reasoning as `CapacityAdapterSection`'s chip glyphs.
- **`cli-tools/HermesToolCard.svelte`**: migrated the copy-command button to
  `IconButton.svelte`; added `aria-pressed` to the profile-picker buttons
  and `aria-expanded` to the "Model Roles" disclosure header; documented the
  profile picker as needing a per-item status dot `SegmentedControl` has no
  slot for.
- **`settings/ModelHealthPanel.svelte`**: migrated the Refresh and Save
  buttons to `Button.svelte`; migrated the master-switch and auto-enable
  checkboxes to `Toggle.svelte`.
- **`media/MediaProviderDetail.svelte`**: only one raw-button instance
  remains (the email-privacy toggle), already correctly documented from an
  earlier wave — confirmed, no change needed.
- **`connections/ModelFilterChips.svelte`**: added `aria-pressed` to the
  capability/status filter chips; documented the density exception
  (`Button`'s smallest size is both taller and wider than these chips).
- **`connections/FreebuffSessionBanner.svelte`**: added `aria-pressed` to
  the account-switch chips; documented both raw buttons (account chips and
  the switch-model action) as carrying banner-local dynamic tones computed
  from session status, not one of `Button`'s fixed variants.
- **`connections/AddConnectionModal.svelte`**: added `aria-pressed` and
  `role="group"` to the Mistral usage-lane (Vibe/API) radio-card pair; same
  two-line-card exception as Group 1's OAuth method picker.

#### Group 4 — Select/Combobox missing `size`

- **`connections/NoAuthProxyCard.svelte`**: set `size="sm"` on the Proxy
  Pool `Select` (matches the card's `Button size="sm"` sibling).
- **`JailbreakView.svelte`**: set `size="md"` on the two remaining
  `Combobox` instances (`bindPresetId`, `bulkArmPresetId`) — matches the
  surrounding modal's `Button size="md"` siblings. (5/7 Selects/Comboboxes
  in this file were already fixed in wave K2; these were the 2 stragglers.)
- **`SettingsView.svelte`**: set `size="md"` on the provider-reset `Select`
  (covered in Group 2's commit, listed here for completeness against the
  original scope list).

All four Select/Combobox instances without an explicit `size` prop
(confirmed via a full-repo scan before and after) are now sized.

#### Fixed during validation

- **`AvailableModelsSection.svelte`**: a missing `Input` import (introduced
  by this sweep's own edit) caused 3 `svelte-check` errors; fixed before
  shipping.
- **`CliToolConfigForm.svelte`**: the `role="tab"` addition to the
  Direct-Config/Manual tab pair broke 2 e2e assertions
  (`web/e2e/cliToolsPi.test.ts`) that query the buttons by their *implicit*
  `button` role and accessible name. Reverted that one attribute change;
  kept the rest of the IconButton/SegmentedControl migrations in the same
  file.

#### Decision: OAuth/radio-card "linha inteira clicável" pattern

Searched for an existing migrated precedent (`grep -rn
"w-full.*text-left.*border" web/src/components/`) before deciding. Found
none migrated to `Button` anywhere in the codebase — every two-line card
pattern (OAuthConnectModal's Kiro method picker, ApplyProxyModal's
rotate/unbind/pool rows, AddConnectionModal's Mistral usage-lane cards,
TokenSaverView's headroom-engine group) is consistently left as a raw
`<button>` with a comment citing AGENTS.md §6.I.2: `Button`'s fixed
single-row height scale (`h-7`/`h-9`/`h-11`) cannot fit two lines of content
(title + description) without an `!important` override of the component's
own size, which the design system explicitly forbids. This sweep followed
that established precedent rather than inventing a new one, and added
`aria-pressed`/`role="group"` where state semantics were missing.

#### Confirmed real limitations (left raw, documented)

- `Toggle.svelte` has no tri-state/`indeterminate` mode
  (`ModelBatchBar.svelte`'s select-all checkbox).
- `Input.svelte` has no file-picker mode (`ImportProviderModal.svelte`'s
  hidden file input) and no range/slider mode (`SmartPolicyModal.svelte`'s
  threshold slider, documented in an earlier wave).
- `SegmentedControl.svelte`'s `option.label` is a plain string with no icon
  slot (`CliToolConfigForm.svelte`'s Direct-Config/Manual tabs) and no
  per-item status-dot slot (`HermesToolCard.svelte`'s profile picker).
- `Button.svelte`'s template is a fixed `justify-center` row with no prop to
  express `space-between` layout (`TtsExampleCard.svelte`'s language rows).
- A checkbox is the semantically correct widget for a one-time legal
  consent acknowledgement, not a `Toggle` (`FreePiConnectModal.svelte`).

#### Validation

- `go build ./...`: clean throughout.
- `svelte-check --tsconfig tsconfig.app.json`: **0 errors** (baseline 0,
  ratchet passes: "0 unresolved identifiers, 0 errors (baseline 0)").
- `oxlint --deny-warnings`: **0 warnings, 0 errors** (394 files, 116 rules).
- `bun test src scripts`: **1167 pass, 0 fail** (same count as the baseline
  before this sweep).
- `bun run e2e` (real gateway binary + Chromium, full suite): **134 pass /
  23 fail / 5 errors** — exactly matches the known baseline. The 23
  failures are the same pre-existing, previously-documented ones (combo
  strategy pickers, bulk API-key create, free-pi device-flow polling,
  persona per-key scope, Pi models editor save, logout-when-disabled,
  import-from-/models preview) — confirmed by running the suite twice
  (before and after the `role="tab"` fix) and diffing the failing-test
  names; the only difference between runs was the 2 `cliToolsPi.test.ts`
  failures this sweep introduced and then fixed.

No regressions. No functionality changed in any "left raw, documented" case.
