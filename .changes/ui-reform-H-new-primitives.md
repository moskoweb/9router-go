### Added — IconButton / SegmentedControl primitives (ui-reform-H)

Two prior UI reform waves migrated `Button`/`Modal`/`Card`/`Badge`/`Select`/
`Combobox` into wide use, but left two gaps the migration couldn't close: a
~280-site icon-only `<button>` pattern that doesn't fit `Button.svelte`'s
label+icon layout, and a "segmented control" pill-tab filter reimplemented
from raw `<button>` siblings plus one `activeX === '...'` state variable in at
least 6 files, with no shared group semantics. Added `web/src/lib/ui/IconButton.svelte`
and `web/src/lib/ui/SegmentedControl.svelte` to close both, following the same
architectural pattern as every prior `lib/ui/` primitive: typed `Props`
interface, `$props()`, `class: klass = ''` escape hatch, a closed size scale
matching `Button`/`Select`.

**`IconButton.svelte`**
```ts
interface Props {
  icon: string
  label: string            // required, not label?: — forces an accessible name
  size?: 'sm' | 'md'        // 28px / 36px, same scale as Button/Select
  variant?: 'ghost' | 'outline' | 'danger'
  disabled?: boolean
  title?: string            // defaults to label
  class?: string
  onclick?: (e: MouseEvent) => void
}
```
`label` is deliberately required in the TypeScript interface (`label: string`,
not `label?:`) so an icon-only button with no accessible name fails to
compile rather than shipping silently — the defect class every one of the
~280 hand-written instances could introduce. Variant set is a subset of
`Button`'s: `primary`/`secondary`/`success` have no icon-only use case in any
audited call site (every real example is a dismiss, a reorder arrow, or a
destructive remove), so they were left out rather than carried along unused.

**`SegmentedControl.svelte`**
```ts
interface SegmentedOption { value: string; label: string; disabled?: boolean }
interface Props {
  value: string
  options: SegmentedOption[]
  size?: 'sm' | 'md'
  ariaLabel?: string
  class?: string
  onChange?: (value: string) => void
}
```

**bits-ui decision: `RadioGroup`, not a hand-rolled roving-tabindex.** The
package exposes `RadioGroup`, `ToggleGroup` and `Tabs` as candidates
(confirmed by reading the installed `bits-ui@2.24.0` dist, not assumed).
`RadioGroup` was chosen because a segmented control's actual semantics —
exactly one of N named options selected, arrow keys rove focus between them,
Enter/Space commits the focused one — is precisely what `role="radiogroup"`/
`role="radio"` already means, and `RadioGroup`'s `RovingFocusGroup` +
`onkeydown` implementation (`node_modules/bits-ui/dist/bits/radio-group/radio-group.svelte.js`)
already provides exactly that, with no popover/portal/escape-stack
involvement — unlike `Select`/`Combobox`, there is nothing here to register
on this project's `escapeStack.ts`. `ToggleGroup` was rejected: it models
*independent* toggles (0, 1, or many pressed at once, `aria-pressed`), which
is a different contract than "exactly one of N selected" (`aria-checked`) —
using it here would mean re-deriving single-select behavior on top of a
multi-select primitive. `Tabs` was rejected because it carries panel-switching
semantics (`tabpanel`, `aria-controls`) a filter pill never needs; forcing a
filter into `Tabs` would mean inventing an unused empty panel per option just
to satisfy its ARIA contract.

**Proof of concept — 3 real sites migrated:**
- `CliToolsView.svelte`: the "All Tools / CLI Agents / IDE & Editors / MITM
  Proxies" category filter (4 hand-written `<button>` siblings, no group
  semantics at all) → `SegmentedControl`. The full case the task brief named.
- `ModelSearchBar.svelte`: the inline "Clear search" icon button → `IconButton`.
- `AvailableModelsSection.svelte`: the model-test-error banner's "Dismiss"
  icon button → `IconButton`.

Not migrated: the other ~278 icon-only sites and 5 remaining segmented-tab
reimplementations (`ProfileSettingsView.svelte`'s reorder-up/down arrows,
`Sidebar.svelte`, `ApiKeysTable.svelte`'s sort arrows, and others) — tracked as
follow-up debt for a dedicated migration pass, same status `ui-reform-B`
left for the other 83 native `<select>` sites.

**Tests**
- `web/src/lib/ui/IconButton.test.ts` (new, bun:test, compiled-module
  assertions — no DOM in `bun test`, same technique as
  `AddCustomModelModal.test.ts`): pins `label` as required (not optional) in
  the source `Props` type, confirms `aria-label`/`title` wiring and that the
  glyph stays `aria-hidden`.
- `web/src/lib/ui/SegmentedControl.test.ts` (new, same technique): pins the
  `RadioGroup.Root`/`RadioGroup.Item` delegation, the `value`/`onChange`
  wiring, and the `aria-label` forward. Keyboard navigation itself cannot be
  asserted without a DOM, so it is covered live instead (next item).
- `web/e2e/cliToolsSegmentedControl.test.ts` (new, real Chromium via
  `web/e2e/harness.ts`): the migrated `CliToolsView` filter renders as one
  `radiogroup` of 4 `radio`s; `ArrowRight` moves focus AND the selection (bits-ui
  selects on focus during keyboard navigation, matching native radiogroup
  behavior) from "All Tools" to "CLI Agents"; selecting "MITM Proxies" actually
  filters the rendered tool grid down to the two MITM cards. All 3 pass.
- `web/e2e/cliToolsPi.test.ts` (existing suite) re-run unchanged against the
  migrated page — still green, confirming the migration didn't regress the
  page's other contracts (install-detector badges, snippet interpolation).

**Verification** (via the Docker bun/node toolchain — no bun/Playwright in the
host shell): `svelte-check --tsconfig tsconfig.app.json` 0 errors / 67 warnings
(down from 95 in the ui-reform-B baseline measurement; `web/scripts/svelte-check-baseline.json`'s
`totalErrors: 0` unaffected), `oxlint --deny-warnings` 0 warnings / 0 errors,
`bun test src scripts` 1167 pass / 0 fail, `bun test src/lib/ui` (new suites
included) 38 pass / 0 fail, `bun run build` clean, `go build ./...` and
`go vet ./...` both clean. The two new e2e suites were run against a real
`9router-go` binary built from this branch's bundle, driven by a real
Chromium (Playwright + its OS deps installed via `playwright install-deps` in
the same container run, since `oven/bun:1-alpine` has no `apt`).

**Files**: `web/src/lib/ui/IconButton.svelte` (new),
`web/src/lib/ui/IconButton.test.ts` (new),
`web/src/lib/ui/SegmentedControl.svelte` (new),
`web/src/lib/ui/SegmentedControl.test.ts` (new),
`web/e2e/cliToolsSegmentedControl.test.ts` (new),
`web/src/components/CliToolsView.svelte` (category filter migrated),
`web/src/components/connections/ModelSearchBar.svelte` (clear button migrated),
`web/src/components/connections/AvailableModelsSection.svelte` (dismiss button
migrated), `web/DESIGN-SYSTEM.md` (both primitives documented),
`AGENTS.md` (§6.I substitution table entries 6 and 7, audit counts updated).
