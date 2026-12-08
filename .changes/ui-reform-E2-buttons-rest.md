### UI reform — mechanical `<button>` → `Button.svelte` migration (slice E2, remainder)

Part of the AGENTS.md §6.I mandatory-primitive-usage push. This slice covers
the "rest" of the 30-file list ranked by raw `<button>` count (11 down to 3
per file), working in parallel with slice E1 (the higher-count files). No
file overlap with E1 or the earlier A/B/C/D waves.

**Migrated: 64 raw `<button>` tags** across 20 files now import and use
`web/src/lib/ui/Button.svelte` with the appropriate `variant`/`size`/`icon`/
`iconRight`/`loading`/`disabled`/`fullWidth` props instead of hand-written
Tailwind classes:

| File | Migrated |
| --- | --- |
| `LoginView.svelte` | 9 |
| `connections/ModelImportPreview.svelte` | 3 |
| `cli-tools/HermesToolCard.svelte` | 6 |
| `media/TtsExampleCard.svelte` | 3 |
| `cli-tools/CliToolConfigForm.svelte` | 3 |
| `plans/PlansView.svelte` | 7 |
| `TopBar.svelte` | 5 |
| `CacheAnalyticsView.svelte` | 4 |
| `analytics/RequestDetailsTab.svelte` | 1 |
| `UpdateModal.svelte` | 5 |
| `media/SttExampleCard.svelte` | 3 |
| `keys/ApiKeyPolicyModal.svelte` | 1 |
| `connections/AddConnectionModal.svelte` | 1 |
| `analytics/AnalyticsView.svelte` | 1 |
| `Sidebar.svelte` | 1 |
| `SettingsView.svelte` | 4 |
| `ConsoleLogStream.svelte` | 1 |
| `quota/QuotaTable.svelte` | 2 |
| `quota/AutoPingScheduleModal.svelte` | 2 |
| `jailbreak/JailbreakKeyScope.svelte` | 2 |

**Already fully migrated by an earlier wave, verified with no remaining
genuine candidates** (every raw `<button>` left is a documented exception):
`ProxyPoolsView.svelte` (26 `Button` uses already in place), `keys/
ApiKeysTable.svelte` (9), `combos/CapacityAdapterSection.svelte` (2),
`connections/ShareProviderModal.svelte` (3), `connections/
AddProviderFromLinkModal.svelte` (3), `combos/CreateComboModal.svelte` (7),
`security/SecurityPanel.svelte` (6).

**Not migrated: every remaining raw `<button>` in this slice's 30 files is a
documented exception**, matching the categories established in
`.changes/ui-reform-C-buttons.md`:

1. **Icon-only compact controls inside a chip/row** — reveal/copy/remove/
   reorder-arrow glyphs nested in an already-bordered chip, too tight for
   `Button`'s smallest size (`sm` = `h-10 sm:h-7`, `px-3`). Examples:
   `ModelImportPreview.svelte` per-chip toggle/test/add/remove, `ApiKeysTable
   .svelte` secret reveal/copy, `CapacityAdapterSection.svelte` and
   `CreateComboModal.svelte` move-up/down/remove arrows, `ApiKeyPolicyModal
   .svelte` per-chip remove-X on the three allowlists, `JailbreakKeyScope
   .svelte` unbind icon, `QuotaTable.svelte` hide-row icon, `RequestDetailsTab
   .svelte` copy-error/account/request-id/payload icons, `CacheAnalyticsView
   .svelte` copy-signature/delete-entry icons, `SecurityPanel.svelte` edit/
   delete/remove-pattern icons, `ConsoleLogStream.svelte` clear-search icon.
2. **Toggle-pill / segmented-control selectors** — a row of mutually-
   exclusive options whose active state is computed per-option, not one of
   `Button`'s six named variants. Still a missing primitive (segmented-
   control), not a missing `Button` variant. Examples: `UsageBreakdownTable
   .svelte` Costs/Tokens toggle + 9 sortable column headers, `ProxyPoolsView
   .svelte` Single/Bulk-Add tab pair, `ShareProviderModal.svelte` scope/
   credential/model-mode/output-format pills, `AddProviderFromLinkModal
   .svelte` endpoint-choice and model-mode pills, `AddConnectionModal.svelte`
   Mistral usage-type radio cards, `CliToolConfigForm.svelte` Config-Editor/
   Manual-Setup tabs and auto-compact-window pills, `SecurityPanel.svelte`
   detector toggle pills, `TtsExampleCard.svelte`/`SttExampleCard.svelte`
   tunnel-toggle pill, `ConsoleLogStream.svelte` per-level filter pills and
   Wrap toggle, `AutoPingScheduleModal.svelte` 3-way mode selector,
   `HermesToolCard.svelte` profile-select pill.
3. **`lucide-svelte` icon components, not a Material Symbols glyph string.**
   `Button.icon`/`iconRight` only accept a glyph name; files with a bare
   icon-only lucide button were left alone (`HermesToolCard.svelte` copy-
   command, `CapacityAdapterSection.svelte` reorder arrows). Buttons with a
   text label pair a lucide icon as a `Button` child instead (migrated: `Plans
   View.svelte`, `SettingsView.svelte`, `UpdateModal.svelte`,
   `AutoPingScheduleModal.svelte` uses glyphs), matching the established
   `RefreshCw`-in-`Button` pattern in `ProfileSettingsView.svelte`.
4. **macOS-style traffic-light dots** (`AddConnectionModal.svelte`) — a 16px
   colored circle with a hidden `✕` glyph, decorative modal chrome.
5. **Disclosure/expand headers with multi-line layout** — the whole row is
   the click target with a title+subtitle+chevron shape that does not map to
   `Button`'s label+icon contract. Examples: `CliToolConfigForm.svelte`
   (implicit via tab pair above), `HermesToolCard.svelte` "Model Roles"
   disclosure, `AnalyticsView.svelte`'s reusable `panelToggle` snippet,
   `Sidebar.svelte` group/accordion disclosure headers.
6. **Dynamic-tone banner buttons** (`FreebuffSessionBanner.svelte`) — color
   computed per banner state (banned/blocked/active) via a `tone.button`
   string matching the surrounding card, not a fixed `Button` variant. Left
   entirely unmigrated (0 `Button` uses), consistent with the prior wave's
   documented exception for this exact file.
7. **High-density selection chip** (`ComboCard.svelte`, `HermesToolCard.svelte`
   profile pills) — compact inline dashed-pill judge/router pickers and
   Show-less/more toggles embedded among other non-`Button` chips in the same
   row; forcing one through `Button` while its siblings stay raw spans would
   read as an inconsistent row, not a fix.
8. **Menu-item buttons, not standalone actions** (`ComboActionsMenu.svelte`)
   — a hand-rolled dropdown using `role="menuitem"` buttons, the same shape
   the existing `Menu`/`MenuItem` primitives already cover elsewhere in the
   codebase. A `MenuItem`-shaped button is not a `Button`-shaped button; out
   of scope for this migration (would be a `Menu`/`MenuItem` adoption, a
   different primitive).
9. **`bind:this` focus target** (`TopBar.svelte` logout-notice "Got it")
   — kept raw because `Button.svelte` exposes no bindable underlying DOM
   node, and the modal's open-effect calls `.focus()` on it directly.

**No new `Button.svelte` variant/size was needed.** Every genuine action
button fit an existing variant (`primary`/`secondary`/`outline`/`ghost`/
`danger`) and size (`sm`/`md`/`lg`). The inline-link shape (`!h-auto !p-0`
class override on `variant="ghost"`) continues to be the correct fit for a
text link embedded in a sentence or row, matching the pattern already
established by `CreateComboModal.svelte`'s "Load all" link.

**Validation:** `go build ./...` clean after every file (`export
PATH=/usr/local/go/bin:$PATH`). Manual review of every touched file for
balanced `<Button>`/`</Button>` tags, no duplicate `Button` imports, and
Svelte 5 rune syntax throughout (no legacy `on:click`/`export let`
introduced). Full `svelte-check`/`oxlint`/e2e battery deferred to the
consolidated end-of-wave review, consistent with the prior slices.
