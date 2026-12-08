### UI consistency reform — M2 (combos)

Finished the UI-primitive migration for `web/src/components/combos/*` and
top-level `web/src/components/CombosView.svelte`, left incomplete by earlier
reform waves (see `.planning/UI-AUDIT-REPORT.md` /
`UI-AUDIT-REPORT-RESOLUTION.md`).

**`ComboCard.svelte`**
- 4 inline `<input type="number">` (response timeout, call budget, budget
  window, context window) → `Input.svelte` `size="sm"`.
- 4 raw `<button>` (show more/less models, judge picker, router picker,
  policy chip) → `Button` `variant="ghost"` with the `!h-auto` override
  pattern already used by `CreateComboModal`/`JailbreakView` for link-like
  buttons.
- `text-rose-*`/`bg-rose-*`/`border-rose-*` for the model-test "Dead" state
  → `red-500`, matching this file's own Alive/Dead summary badge and every
  other failed-state usage in the dashboard.
- Selection checkbox and "respect stored order" checkbox stay native: no
  `Checkbox` primitive exists in `lib/ui/` yet.

**`ComboActionsMenu.svelte`**
- Hand-rolled dropdown (own open state, document-click listener,
  Escape/Tab handling, portal, `placePanel` call) → `Menu` + `MenuItem`,
  the same primitive `ProxyPoolsView`'s "Proxy pool actions" menu and
  `ApiKeysTable`'s row menu already use. ~70 lines of duplicated
  positioning/event-wiring code removed.

**`CombosView.svelte`** (combos-folder level)
- Manual search `<input>` + hand-rolled clear button → `Input` (icon
  `search`) + `IconButton` close, same pattern as `ModelSearchBar.svelte`.
- `border-gray-300` (outside the documented palette) → `border-border` on
  the select-all checkbox.
- `w-[200px]`/`min-w-[160px]` on the bulk-strategy `Combobox` is not
  arbitrary drift: it matches `ComboCard.svelte`'s own per-row strategy
  `Combobox` (same options, same longest label "Expiry First — burn
  soonest-resetting quota"). Documented with a comment rather than
  changed, since collapsing to `flex-1` would make the two pickers render
  at different widths with no reason.

**`CreateComboModal.svelte`**
- Response-timeout and grace-period `<input type="number">` → `Input`.
- Smart-rule pattern `<input>` and rule max-members `<input type="number">`
  → `Input` `size="sm"`.
- Remove-rule, move-model-up/down, remove-model raw `<button>` →
  `IconButton` (`keyboard_arrow_up`/`keyboard_arrow_down`/`close`, same
  glyphs `MediaProviderDetail.svelte`'s reorder row already uses).
- "Show less"/"Load all" link-style raw `<button>` → `Button` with the
  same `!h-auto !p-0` override pattern used elsewhere.
- `text-rose-*`/`bg-rose-*`/`border-rose-*` draft-model-test "Dead" state
  → `red-500`, matching `ComboCard`'s identical concept.
- Exclude-member glyph (20px chip, below `IconButton`'s 28px floor) and the
  dense inline rename `<input>` (needs `autofocus`, no `Input` prop for it,
  shorter than `Input`'s own `sm` floor) documented as deliberate one-offs
  per `AGENTS.md` §6.I.2 rather than migrated.

**`CapacityAdapterSection.svelte`**
- 6 raw `<button>` (move up/down/remove, 3 per Vision/Audio chip) were two
  copies of identical markup differing only by adapter-type key. Extracted
  into one `chipReorderButtons` snippet. Not migrated to `IconButton`: its
  smallest size (28px) is taller than the chip (~20px) and would blow out
  its height — same bespoke-one-off call as the chip glyphs above.

**`ComboPickerModal.svelte` / `ModelPickerModal.svelte`**
- Manual search `<input>` (icon + raw clear `<button>`) → `Input`
  (`icon="search"`) + `IconButton` clear, the same pattern
  `ModelSearchBar.svelte` establishes for the regex/`!exclude` badge row.

**`SmartPolicyModal.svelte`**
- Confidence-threshold preset `<button>` row → `Button` with
  `variant={selected ? 'primary' : 'ghost'}`, matching
  `AddConnectionModal`/`CustomJsonFields`'s own mode-toggle pattern.
- `<input type="range">` stays native and documented: `Input.svelte` has
  no slider mode and no `lib/ui` primitive for one exists yet.

**Semantic color audit**: confirmed `Badge.svelte`'s `danger`/`error` tones
are `red-500`-based, not `rose`; every `rose-*` instance in this scope
represented the same "failed/dead" concept the rest of the dashboard marks
with `red-500`, so all were standardized rather than left as a distinct
category.

**Validation**: `go build ./...` clean; `svelte-check` 0 errors / 65
pre-existing warnings (baseline unchanged); `oxlint --deny-warnings` 0/0;
`bun test src scripts` 1167 pass / 0 fail (same count as before this
change). Combo-scoped e2e: `comboMemberAttemptCap.test.ts` 2/2 pass against
a freshly built binary. `comboOrderStrategies.test.ts` and
`combo_expiry_first.test.ts` fail identically on the pre-change base commit
in this sandbox's headless Docker/Playwright environment (bits-ui listbox
popover never becomes visible) — pre-existing environmental flake, not a
regression introduced here; left for a wider investigation outside this
PR's scope.
