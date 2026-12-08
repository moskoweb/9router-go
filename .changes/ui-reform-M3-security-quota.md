### UI reform — SecurityPanel / UsageBreakdownTable / QuotaTrackerView re-audit (slice M3)

Follow-up to `.planning/UI-AUDIT-REPORT.md` for `SecurityPanel.svelte` (never
touched before this branch) and `UsageBreakdownTable.svelte` (never touched),
plus a critical re-read of `QuotaTrackerView.svelte`'s documented exceptions
from `.changes/ui-reform-L4-quotaproxy.md`, since that slice flagged several
raw buttons as legitimate but left them for a later pass to re-check.

**`SecurityPanel.svelte`**

1. **3 `<Select>` with no explicit `size` — set to `size="md"`.** Every sibling
   control in the same row/form is `md`-scale: the policy-list toolbar's
   `Button`s are `size="md"`, and the editor form's `Input`s default to `md`.
   `Select`'s own default is already `'md'`, so this is a no-behavior-change
   documentation of intent — a future edit to `Select`'s default can no longer
   silently resize these three call sites.
2. **4 raw `<button>` elements migrated to `IconButton`**: the policy row's
   Edit (pencil) and Delete (trash) actions, and the custom-pattern row's
   Remove (trash) action — all icon-only with no text label, exactly
   `IconButton`'s shape. The now-unused `Pencil`/`Trash2` lucide-svelte
   imports were dropped (the component already used Material Symbols glyph
   names for `IconButton`'s `icon` prop, so no new icon set was introduced).
3. **1 raw `<button>` kept, with a corrected rationale comment**: the
   detector-selection chip group (PII / Secrets / Prompt injection / Custom
   pattern) is a multi-select pressed-state chip group — several detectors
   can be active at once — not a single push-button action. `Button.svelte`'s
   fixed variant set carries no "pressed" visual state, and this is the same
   shape `TokenSaverView.svelte`'s compression-engine toggle and
   `ApiKeysTable.svelte`'s metric pills already document as a legitimate raw
   `aria-pressed` button. No color/radius drift found elsewhere in the file;
   `rounded-[10px]`/`rounded-[14px]`/`rounded-2xl`/`rounded-full` are all
   within the documented scale, and every brand color used
   (`brand-500`/`brand-600`) is a theme token, not an invented value.

**`UsageBreakdownTable.svelte`**

4. **9 raw `<button>` elements — inspected, left as a documented exception,
   not migrated.** Every one is a sortable column header: it fills its `<th>`
   cell edge-to-edge (left- or right-aligned per column), carries no button
   chrome (no border/background/fixed padding — just `headerClass()`'s
   uppercase label styling), and its own `↑`/`↓`/`↕` arrow glyph is part of
   the label text, not an icon slot. Neither `Button` (fixed centered
   icon+label layout, fixed height/padding/radius per size) nor `IconButton`
   (icon-only, no text) fits a full-width text header control — the same
   reasoning `QuotaTrackerView.svelte` documents for its own full-width
   provider-group disclosure header. Added a one-line comment above the
   `<thead>` recording this so a future pass does not re-flag the same 9
   buttons without re-deriving the reason.
5. **`<Select>` already carried `size="sm"`** (matching the `SegmentedControl`
   beside it); no native `<select>` or unsized primitive found in this file.

**`QuotaTrackerView.svelte`** (re-audit of `.changes/ui-reform-L4-quotaproxy.md`
item 4's 10 documented exceptions — `grep -n '<button'` confirmed the count
is still 10 raw buttons plus 1 comment-only match, unchanged since L4)

6. **9 of 10 exceptions confirmed genuinely correct on re-read, kept
   as-is**: the provider-filter trigger + "All providers" + per-provider menu
   rows (3, all render a provider's own `<img>` icon — `IconButton`/`MenuItem`
   only accept a Material Symbols glyph name), the provider-group disclosure
   header (1, full-width left-aligned chevron+icon+label+badge — `Sidebar`'s
   own group header uses the identical raw-button shape), the Antigravity
   ambiguous-plan-tier tooltip trigger (1, a focusable pill disclosure, not a
   push action), the ARN copy chip (1, displays the value it copies — neither
   `Button` nor `IconButton` fits a self-labelling data chip), and the three
   reset-credit / GLM-reset-card / MiniMax-check-in badge-buttons (3, carry a
   dynamic count or outcome label plus a conditional two-tone background with
   no match in `Button`'s fixed variant set).
7. **1 of 10 — the hidden-quota restore chip — had a factually wrong
   rationale, corrected without changing the migration decision.** The L4
   comment claimed the chip's label "is not known at the call site", which is
   not true: `Button`'s `children` snippet accepts any dynamic content,
   including `{quotaRow.name}`. The real reason to keep it a raw button is
   density — the chip uses `px-1.5 py-0.5` with no fixed height so several
   fit side by side in the `overflow-x-auto` hidden-quota strip; `Button`'s
   smallest size (`sm`, `h-10 sm:h-7 px-3`) would roughly double the row's
   height and fit fewer chips before scrolling. Rewrote the comment to state
   that reason (matching the density argument `ApiKeysTable.svelte`'s metric
   pills and this same file's ARN copy chip already make for their own raw
   buttons) rather than leaving a plausible-sounding but incorrect one in the
   codebase. No markup or behavior changed.
8. **No further migrations made.** Every raw button in this file was
   re-confirmed against its stated reason during this pass; none of the 10
   turned out to be "left for lack of time" rather than genuine incompatibility
   with `Button`/`IconButton`'s fixed layouts. `Select` sizes (`size="sm"`,
   3 call sites) were already correct from L4 — reconfirmed, not re-touched.

**Validation** (Docker bun/alpine toolchain — no bun/Playwright in the host
shell; Go build from the host toolchain):
`go build ./...` clean after each file's edit. `svelte-check --tsconfig
tsconfig.app.json`: 0 errors / 65 warnings (within the
`web/scripts/svelte-check-baseline.json` `totalErrors: 0` ratchet — warning
count did not increase). `oxlint --deny-warnings`: 0 warnings / 0 errors.
`bun test src scripts`: 1167 pass / 0 fail (identical to the pre-existing
baseline — no tests added, removed, or broken).

Real binary built (`CGO_ENABLED=0 go build -o 9router-go ./cmd/9router-go/`)
against this branch's `web/dist` and the e2e suites touching these three
views run against it in a real headless Chromium (Playwright 1.64.0,
chromium-headless-shell, Alpine container with the glibc-targeted Chromium
runtime libs — `glib nss nspr dbus-libs expat libxcomposite libxdamage
libxrandr mesa-gbm libxkbcommon alsa-lib pango cairo cups-libs at-spi2-core
eudev-libs libxfixes libatk-1.0 libatk-bridge-2.0 gcompat fontconfig
ttf-freefont`, plus `fc-cache -f`):
- `e2e/securityPanelDetectors.test.ts` (3/3 pass) — drives the kept detector
  chip exception (item 3) through the live editor: offered, toggles, and the
  selection round-trips through a saved policy's stored config, proving the
  chip group's behavior is unchanged by the comment correction.
- `e2e/antigravityPlanBadge.test.ts`, `e2e/antigravityQuotaCard.test.ts`,
  `e2e/autoPingSchedule.test.ts`, `e2e/planBadge.test.ts`,
  `e2e/codexPlanOrder.test.ts`, `e2e/antigravityCheckLatestModels.test.ts`
  (21/21 pass) — exercise the kept plan-tier badge/tooltip exception (item 6)
  and the auto-ping `IconButton`s beside the untouched badge-buttons.
- `e2e/unifiedControls.test.ts` (10/10 pass) — includes the "quota tracker
  header" suite asserting the provider filter panel and bulk/refresh menu
  stay functional, covering the provider-filter-trigger exception (item 6)
  end to end.

**Files**: `web/src/components/security/SecurityPanel.svelte`,
`web/src/components/analytics/UsageBreakdownTable.svelte`,
`web/src/components/QuotaTrackerView.svelte`.
