### UI reform M5 — jailbreak/misc leftover primitive migration

Closed the remaining 1-3 pending instances per file left over from earlier
UI-consistency waves in 8 files, per `AGENTS.md` §6.I / `web/DESIGN-SYSTEM.md`.

- **`jailbreak/JailbreakKeyScope.svelte`**, **`jailbreak/JailbreakPlayground.svelte`**,
  **`jailbreak/JailbreakTester.svelte`**: the one hand-written "Model id"
  `<input>` in each migrated to `Input.svelte` (`size="sm"`,
  `inputClass="font-code"`, `list=` forwarded via the existing prop).
  `JailbreakTester.svelte`'s already-migrated "Tester mode" `SegmentedControl`
  was left untouched. Its 4 starter-probe pill buttons (`PROBES`) migrated to
  `Button variant="ghost"` with a `rounded-full border-dashed` override — same
  `hover:!border-primary hover:!text-primary` `!important` pattern already used
  by `PlansView.svelte`/`AvailableModelsSection.svelte` for a Button-shaped
  pill that needs a non-default radius/border.
- **`analytics/PeriodSelect.svelte`**: the custom-window `<input>` and its
  "Set" `<button>` migrated to `Input`/`Button`. The trigger and option rows
  stay a bespoke `role="listbox"`/`role="option"` dropdown — documented in the
  existing header comment as the same exception `ViewSelect.svelte`'s sibling
  trigger/rows already carry (neither fits `Select`'s flat string-option
  contract); only the plain form controls below the listbox were in scope.
- **`cli-tools/PiModelsEditor.svelte`**: the "Add" button (has a visible text
  label, so `Button` not `IconButton`) and the per-model remove button
  (icon-only → `IconButton`) migrated. The "image input" and "reasoning"
  checkboxes are genuine on/off feature flags → migrated to `Toggle.svelte`.
  The "Thinking levels" checkboxes are **not** migrated and documented in
  code: they are a multi-select list (which of 7 levels this model supports),
  not independent binary switches — `Toggle` models one on/off state per
  instance, and picking one level does not toggle a standalone flag the way
  image-input/reasoning do. Kept as native checkboxes.
- **`CliToolsView.svelte`**: the tool search `<input>` migrated to
  `Input.svelte` (`size="sm"`, `icon="search"`), dropping the unused
  `lucide-svelte` `Search` import. The two env-var copy controls (one with a
  visible "Copy Export Commands" label → `Button`, one icon-only per-row copy
  → `IconButton`) migrated, dropping the now-unused `Check`/`Copy`
  `lucide-svelte` imports in favor of the `check`/`content_copy` Material
  Symbols glyphs `Button`/`IconButton` already use elsewhere in this file's
  sibling views (`EndpointView.svelte`, `QuotaTrackerView.svelte`).
- **`CommandPalette.svelte`**: the search `<input>` and "Search" `<button>`
  migrated to `Input`/`Button`. `Input.svelte` exposes no bindable element
  ref, so the post-open autofocus (`requestAnimationFrame`) switched from
  `bind:this` to a native `document.querySelector('#command-palette-search')`
  lookup by id — the same pattern `LoginView.svelte`'s password-field
  autofocus already uses for the identical reason. The per-row "open result"
  button is **not** migrated: it is a multi-line row (icon + label + hint +
  group badge) where the whole row is the click target, the same documented
  `Button`-shape exception as `ui-reform-C-buttons.md`'s point 5
  (disclosure/multi-line row headers) — left as a native `<button>`.
- **`Sidebar.svelte`**: the "copy install command" button is an isolated
  action (not a disclosure row), migrated to `Button variant="ghost"`. The
  other two pending buttons — the labelled-group fold toggle and the
  accordion fold toggle — were re-confirmed as the same whole-row-is-the-
  click-target disclosure exception already documented for this exact file in
  `ui-reform-I-mass-migration.md` (point 2) and `ui-reform-E2-buttons-rest.md`
  (point 5): the chevron is decoration on top of the row, not a second
  control, so neither qualifies for `IconButton`. No new migration needed;
  confirmed legitimate and left as-is.

**Exceptions carried over, documented, not migrated:**
1. `PeriodSelect.svelte` trigger/option-row listbox chrome (bespoke, same
   shape as `ViewSelect.svelte`).
2. `PiModelsEditor.svelte` thinking-level checkboxes (multi-select list, not
   binary switches).
3. `CommandPalette.svelte` per-result-row button (multi-line disclosure-style
   row, `Button`-shape exception).
4. `Sidebar.svelte` group/accordion fold headers (whole-row disclosure,
   chevron is decoration — re-confirmed, not new).

Verification:
- `go build ./...` — clean.
- `svelte-check --tsconfig tsconfig.app.json` — 0 errors, 65 warnings
  (unchanged baseline, all pre-existing in files outside this slice's scope).
- `oxlint --deny-warnings` — 0 warnings, 0 errors.
- `bun test src scripts` — 1167 pass, 0 fail (same count as before this
  change).
- `bun run e2e` against a real built `9router-go` binary for this branch:
  `cliToolsPi.test.ts` (7 tests), `commandPalette.test.ts` (8 tests),
  `sidebarVisibility.test.ts` (4 tests) — all pass. `personaKeyScope.test.ts`
  failed in the sandboxed Docker/Playwright harness used for this
  verification; reproduced the identical failure against a binary built from
  the pre-change base commit (`9b304348`, no code changes from this slice),
  confirming it is a pre-existing environment issue in this sandbox, not a
  regression introduced here.

No behavioral changes: pure markup/primitive normalization. No new runtime
dependency (`Input`, `Button`, `IconButton`, `Toggle` already existed in
`web/src/lib/ui/`).
