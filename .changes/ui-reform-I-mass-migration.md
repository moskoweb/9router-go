### UI reform — mass migration to IconButton / SegmentedControl (slice I)

`ui-reform-H` introduced two new `lib/ui/` primitives (`IconButton.svelte`,
`SegmentedControl.svelte`) and migrated 3 proof-of-concept call sites. This
slice sweeps the rest of `web/src/components/` for every real instance of
each pattern and migrates it, following the same discipline every prior
`ui-reform-*` wave used: one commit per migrated file (or small group), no
primitive forced where it does not fit.

**Migrated: 60 `IconButton` instances across 25 files** (24 newly touched
in this slice; `ModelSearchBar.svelte` and `AvailableModelsSection.svelte`
had already picked up their one instance each in `ui-reform-H`):

`CacheAnalyticsView.svelte` (2 — copy signature, delete entry),
`CompressionAnalyticsView.svelte` (1 — copy request id),
`analytics/RequestDetailsTab.svelte` (3 — copy error, copy account, copy
request id), `analytics/ProviderTopologyCard.svelte` (3 — zoom in/out, fit
view), `combos/ComboCard.svelte` (1 — reset judge to Auto),
`connections/ModelCapsEditorModal.svelte` (1 — reset field to Auto),
`connections/ProviderHeaderOverridesModal.svelte` (1 — remove header row),
`JailbreakView.svelte` (6 — preset edit/duplicate/delete, binding
edit/unbind, remove picked file), `jailbreak/JailbreakKeyScope.svelte` (1 —
unbind for this key), `LoginView.svelte` (3 — show/hide password, three
password fields), `PricingView.svelte` (2 — reset to default, edit
pricing), `ProfileSettingsView.svelte` (4 — sidebar and usage-panel
reorder-up/down arrows), `ProxyPoolsView.svelte` (3 — test/edit/delete
pool row), `QuotaTrackerView.svelte` (7 — auto-ping toggle/schedule,
refresh/edit/delete connection, prev/next page), `TokenSaverView.svelte` (8
— 5 settings-disclosure chevrons, 1 filter-category disclosure chevron;
plus the RTK/Caveman mode `SegmentedControl` work below, counted
separately), `TopBar.svelte` (1 — mobile menu toggle),
`analytics/AnalyticsView.svelte` + `analytics/UsageDashboard.svelte` (2 —
the shared `panelToggle` snippet, one definition each),
`connections/AddProviderFromLinkModal.svelte` (1 — reveal/hide API key),
`connections/ProviderDetailView.svelte` (2 — connection row reorder
up/down), `media/MediaProviderDetail.svelte` (6 — connection reorder
up/down, two clear-input buttons, test model, copy model id),
`media/TtsExampleCard.svelte` (1 — clear input), `quota/QuotaTable.svelte`
(1 — hide quota row), `CommandPalette.svelte` (1 — pin/unpin a nav row).

**Migrated: 17 `SegmentedControl` instances across 11 newly touched files**
(`CliToolsView.svelte` already had its one instance from `ui-reform-H`):

`ProxyPoolsView.svelte` (1 — Single/Bulk Add form tabs),
`jailbreak/JailbreakTester.svelte` (1 — Body/Answer/Scope tester mode),
`JailbreakView.svelte` (1 — Single/Bulk bind-modal tabs),
`PlaygroundView.svelte` (1 — Markdown/Raw reply view),
`connections/ModelImportPreview.svelte` (1 — All/Not added/Added state
filter, with the per-option count folded into the label the same way
`CliToolsView`'s reference migration did),
`analytics/AnalyticsView.svelte` + `analytics/UsageBreakdownTable.svelte` (2
— the Costs/Tokens metric toggle, same shape in both files),
`connections/AddProviderFromLinkModal.svelte` (2 — per-link endpoint choice
Keep-stored/Use-link, per-link model mode Auto-fetch/Specified/None),
`connections/ShareProviderModal.svelte` (3 — link scope, credential scope,
output format), `connections/ProviderDetailView.svelte` (1 — free-tier
proxy rotation strategy None/Round-robin/Random),
`TokenSaverView.svelte` (5 — RTK Simple/Advance mode, RTK raw-output
retention Never/On-failures/Always, Caveman Simple/Advance mode, Caveman
system-prompt language English/Bahasa Indonesia).

**Regressions found and fixed before closing this slice.** Running the e2e
suite before and after this migration (diffing the two failure lists,
commit `63301531` vs this branch's tip) surfaced 6 tests that passed on the
pre-migration commit and failed on this branch — a real regression class,
not pre-existing flake, confirmed by the exact-match diff:

1. **`IconButton` had no `aria-expanded` prop.** Five disclosure chevrons in
   `TokenSaverView.svelte` (RTK/Headroom/Caveman/Ponytail/ADHD
   settings-toggle) and the `panelToggle` snippet shared by
   `AnalyticsView.svelte`/`UsageDashboard.svelte` silently dropped
   `aria-expanded` when migrated — `IconButton.svelte` simply had no slot
   for it. `e2e/usageDetailsPanels.test.ts` caught it (expected
   `aria-expanded="false"`, got `null`). Fixed by adding an optional
   `expanded?: boolean` prop to `IconButton.svelte` that renders
   `aria-expanded` only when set (a dismiss/remove/copy button never wants
   the attribute at all, so it stays optional rather than always-on), then
   threading it through all 7 call sites.
2. **`e2e/playgroundMarkdown.test.ts` targeted `getByRole('button', { name:
   'Raw' })`.** `PlaygroundView.svelte`'s reply-view toggle moved to
   `SegmentedControl` (bits-ui `RadioGroup`), so each option is
   `role="radio"` now, not `role="button"`. Fixed the test selector.
3. **`e2e/unifiedControls.test.ts` targeted `getByRole('tab', { name:
   'Bulk Add' })` / `'Single'` with `aria-selected`.** `ProxyPoolsView`'s
   single/bulk form pills moved to `SegmentedControl`, so each option is
   `role="radio"` with `aria-checked`, not `role="tab"` with
   `aria-selected`. Fixed 3 assertions across 2 tests in that file; a 4th
   test in the same file (`provider connections page > renders without a
   script error after the action collapse`) was failing only as a cascade
   from the browser session the prior test left closed, and cleared once
   the selector fix landed.

**Verification method for "is this failure pre-existing or a regression".**
Built `63301531` (the commit immediately before this slice's first commit)
in an isolated git worktree, ran the identical Docker toolchain
(`web-build`, `go build`, `bun run e2e`) against it, and diffed the
normalized failure-name list against this branch's run. The baseline run
produced the same 23 failures both before any fix and after all fixes
landed on this branch — confirming those 23 are pre-existing defects
unrelated to this slice (documented in this repo's `CHANGELOG.md`/tracked
issues already, not introduced here) and that this slice's final state
introduces exactly zero new failures.

**Exceptions — documented, not migrated** (every decision made per-file, not
a blanket skip):

1. **High-density chip actions using `lucide-svelte` icons, not a Material
   Symbols glyph.** `IconButton.icon` only accepts a glyph name string.
   `combos/CapacityAdapterSection.svelte` (model-chip move-up/down/remove),
   `combos/CreateComboModal.svelte` (rule remove, member exclude,
   move-up/down/remove), `connections/ModelImportPreview.svelte` (chip
   test/add/remove), `keys/ApiKeysTable.svelte` (reveal/copy secret),
   `combos/ModelPill.svelte` (already a documented hot-path exception from
   `ui-reform-C`). Same class `ui-reform-C` point 3 already named; still
   out of scope for a label-string-only primitive.
2. **Disclosure headers where the whole row is the click target, and the
   chevron reads as decoration on top of it, not a second control.**
   `connections/ProviderNodeLimitsField.svelte`, `Sidebar.svelte`'s group
   and accordion headers, `media/MediaProviderDetail.svelte`'s
   emailPrivacy toggle (carries a visible text label at `sm:` width) — the
   button already has a text label, so it is not icon-only and does not
   qualify for `IconButton` at all.
3. **Multi-option pill groups with a per-option icon or a two-line
   label+description, which `SegmentedControl.options` (label-string only)
   cannot carry without dropping information.**
   `cli-tools/CliToolConfigForm.svelte` (Configuration Editor / Manual Shell
   Setup, each with a `lucide-svelte` icon), `JailbreakView.svelte`'s
   preset-source Write/From-files/From-URL 3-up grid (icon per tile),
   `EndpointView.svelte`'s tunnel-settings Global/Cloudflare/Tailscale tabs
   (icon per tab, different accent color per tab),
   `TranslatorWorkbenchView.svelte`'s file tabs (a live status dot/spinner
   rendered inside each tab), `quota/AutoPingScheduleModal.svelte`'s
   Off/On-reset/Schedule mode picker (icon per option),
   `TokenSaverView.svelte`'s Ponytail/ADHD level pills and headroom-engine
   Built-in/External toggle (per-option `title` tooltip the control would
   otherwise lose, or a two-line label+description headroom-engine needs).
4. **Multi-select toggle groups, not a single-select radio group.**
   `keys/ApiKeysTable.svelte`'s Active/Requests/Tokens/Unused metric-ribbon
   pills (each cycles its own 3-state sort independently — pressing one does
   not deselect another), `ConsoleLogStream.svelte`'s level-mute chips and
   wrap toggle, `security/SecurityPanel.svelte`'s detector toggles
   (`formDetectors.includes(id)` — an array of independently-included ids,
   not one selected value).
5. **Route/page navigation, not a value selector.** `TopBar.svelte`'s
   `activeTab` is which dashboard page is mounted — a different semantic
   (`tablist`/`tabpanel` navigation) than `SegmentedControl`'s
   `radiogroup`/`radio` single-value-selection contract, per AGENTS.md
   §6.I.1 entry 7's own navigation carve-out.
6. **`connections/ProviderDetailView.svelte`'s connTab Active/Error/Banned
   filter** — each option renders a different accent color
   (brand/red/orange) and the Banned option carries an extra icon, which a
   closed `SegmentedControl` variant set does not expose per-option.
7. **`connections/AddCompatibleNodeModal.svelte`'s provider-type radio
   cards** — already a hand-built `role="radiogroup"`/`role="radio"` pair
   with a two-line label+summary per card; `SegmentedControl`'s pill shape
   is for a single-line label, so forcing this through it would lose the
   summary line that is half the card's point.
8. **`combos/SmartPolicyModal.svelte`'s confidence-threshold presets
   (50/60/70/80/95%)** — a quick-fill shortcut list for a numeric `<input
   type="range">`, not a persisted single-select state in its own right.

**Verification** (via the Docker bun/node toolchain — no bun/Playwright in
the host shell, Go build from the host toolchain): `svelte-check
--tsconfig tsconfig.app.json` 0 errors / 67 warnings (identical to the
`ui-reform-H` baseline — `web/scripts/svelte-check-baseline.json`'s
`totalErrors: 0` unaffected), `oxlint --deny-warnings` 0 warnings / 0
errors, `bun test src scripts` 1167 pass / 0 fail (same count as the
`ui-reform-H` baseline — no tests were added or removed by this slice),
`go build ./...` clean. The full e2e suite (`bun run e2e`, real
`9router-go` binary built from this branch's bundle, real Chromium via
Playwright 1.64.0) ran twice after the regression fixes: 134 pass / 23 fail
/ 5 errors across 157 tests, both runs producing the exact same 23
pre-existing failure names as the `63301531` baseline run (see the
regressions section above for the method). Zero new e2e failures in the
final state.

**Files**: `web/src/lib/ui/IconButton.svelte` (added optional `expanded`
prop), 24 files in `web/src/components/` migrated to `IconButton`, 11 files
in `web/src/components/` migrated to `SegmentedControl` (3 files — `JailbreakView.svelte`,
`ProxyPoolsView.svelte`, `TokenSaverView.svelte`, `analytics/AnalyticsView.svelte`,
`connections/AddProviderFromLinkModal.svelte`, `connections/ProviderDetailView.svelte`
— carry both primitives), `web/e2e/playgroundMarkdown.test.ts` and
`web/e2e/unifiedControls.test.ts` (selector fixes for the SegmentedControl
role change).
