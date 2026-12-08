### UI reform L1 — Analytics views (Card/SegmentedControl/IconButton/Input compliance)

Brought `web/src/components/analytics/*`, `CacheAnalyticsView.svelte` and
`CompressionAnalyticsView.svelte` into compliance with the design system
documented in `AGENTS.md` §6.C/§6.I and `web/DESIGN-SYSTEM.md`, per the
2026-11 UI consistency audit (`.planning/UI-AUDIT-REPORT.md`).

- **`analytics/AnalyticsView.svelte`**: the `statsError` retry panel (the
  documented ❌ example in `AGENTS.md` §6.I.1) now uses
  `<Card padding="sm" class="border-red-500/30">` instead of a hand-rolled
  `rounded-[14px] border border-red-500/30 bg-surface` div. The Costs/Tokens
  metric switch and the `panelToggle` snippet were already migrated to
  `SegmentedControl`/`IconButton` in earlier commits on this branch
  (`0f49fd70`, `fa6cf266`) — confirmed via `git log` before re-doing that work.
- **`analytics/PeriodSelect.svelte` / `analytics/ViewSelect.svelte`**:
  normalized every interactive surface (trigger, panel, option row, and for
  PeriodSelect also the custom-window input and "Set" button) from a mix of
  `rounded-xl`/`rounded-lg`/`rounded-md` to one consistent `rounded-[10px]`,
  matching the control radius `Select`/`Button` use. Documented in code why
  both stay bespoke dropdowns instead of migrating to `lib/ui/Select.svelte`:
  `PeriodSelect` embeds a whole custom-window sub-form (input + button +
  validation message) below its option list, and `ViewSelect`'s trigger and
  rows show an icon+label pair per option — neither shape fits `Select`'s
  single-value trigger / flat-string-option contract.
- **`CacheAnalyticsView.svelte`**: replaced all 14 hand-rolled
  `rounded-2xl border border-border bg-surface p-4/p-5 shadow-sm` divs with
  `<Card>` (`padding="sm"` for the p-4 stat cards, `padding="md"` for the p-5
  panels). The hovered-trend tooltip chip's `rounded-xl` became
  `rounded-[10px]`. The "Invalidate by model" and entry-search `<input>`s were
  migrated to `Input.svelte` (`size="sm"`, `icon="search"` on the search
  field). Added in-code comments documenting the cyan/purple decorative-metric
  color mapping (cyan = cached/read tokens, purple = creation/write tokens) —
  no color change, just intent documented per the audit's note that the
  mapping looked unintentional without one.
- **`CompressionAnalyticsView.svelte`**: identical treatment — replaced all 13
  occurrences of the same hand-rolled Card shape, since this view sits beside
  Cache Analytics in the same Usage menu and the audit flagged they must read
  as the same pattern. Documented `min-w-[850px]` (the Top Savers table's
  9-column minimum legible width, scrolled horizontally below it rather than
  squished) and the two `max-w-[140px]` truncation widths (request-ID / model
  name) with in-code comments explaining their origin, per the audit's ask to
  understand before changing or leaving them. Documented the cyan (token
  count) / purple (duration/timing) decorative-metric color mapping, matching
  the convention established in `CacheAnalyticsView`.

Verification:
- `go build ./...` — clean.
- `svelte-check --tsconfig tsconfig.app.json` — 0 errors (baseline unchanged).
- `oxlint --deny-warnings` — 0 warnings, 0 errors.
- `bun test src scripts` — 1167 pass, 0 fail (same count as before this
  change).
- `bun test e2e/usageStatsViews.test.ts e2e/mobileDropdowns.test.ts
  e2e/usageRequestEconomy.test.ts` against a real built `9router-go` binary —
  9 pass, 0 fail.

No behavioral changes: this is a pure visual/markup normalization pass. No
new runtime dependency was added (`Card`, `Input`, `SegmentedControl`,
`IconButton` already existed in `web/src/lib/ui/`).
