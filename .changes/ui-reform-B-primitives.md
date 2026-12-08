### Added — Select/Combobox primitives on bits-ui (ui-reform-B)

Added `bits-ui@^2.24.0` (headless, Svelte-5-native; the library shadcn-svelte
wraps — not the shadcn-svelte generator) as the foundation for two new
reusable primitives in `web/src/lib/ui/`: `Select.svelte` (short option list,
no search) and `Combobox.svelte` (long option list with search). The codebase
audit found 85 native `<select>` tags across 43 files and no generic
reusable dropdown primitive (`CountedSelect.svelte` /
`components/analytics/ViewSelect.svelte` are both hand-built and scoped to one
specific use case). Migrating the rest of the design system to shadcn-svelte
was explicitly declined — `Button`/`Modal`/`Card`/`Badge` in `lib/ui/` are
already solid and just need wider adoption, a separate phase — but Select and
Combobox had no reusable component to adopt, so bits-ui was brought in for
this one gap only.

**API** (same style as `Button`/`Modal`: typed `Props` interface, `$props()`,
`class: klass = ''` escape hatch, `size` scale matching `Button`):

```ts
interface SelectOption { value: string; label: string; disabled?: boolean }
interface Props {
  value: string
  options: SelectOption[]
  placeholder?: string
  size?: 'sm' | 'md' | 'lg'
  disabled?: boolean
  class?: string
  ariaLabel?: string          // added beyond the brief — bits-ui's trigger
                               // carries no visible label of its own, same
                               // role a native <select>'s aria-label plays
  onChange?: (value: string) => void
}
```

`Combobox.svelte` adds `emptyMessage` and always searches (no `searchable`
toggle — bits-ui's Combobox and Select are different primitives, not one
primitive with a flag, so there was nothing to gate). bits-ui's Combobox does
**not** filter its own item list; the filtering (case-insensitive substring
match against the label) is this wrapper's job and lives in
`web/src/lib/ui/comboboxFilter.ts` so it is unit-testable without a DOM.

**Escape-stack integration (the part that needed care).** bits-ui keeps its
own escape-layer stack (`globalThis.bitsEscapeLayers`), entirely separate from
this project's `web/src/lib/ui/escapeStack.ts` (what `Modal.svelte` uses).
Both add a `document` `keydown` listener and neither stops propagation to the
other. Without an explicit fix, opening a `Select` on top of a `Modal` would
fire **both** stacks on one Escape press — bits-ui closes the Select, and the
Modal's already-registered handler closes the Modal too, since neither stack
knows the other exists. Fixed by having `Select`/`Combobox` also call this
project's own `pushEscapeHandler` while their popover is open, which puts them
on top of the *shared* stack the same way a Modal nested over another Modal
already works. Verified live (see below), not just read from source.

**Portalling** is bits-ui's own (`Select.Portal`/`Combobox.Portal` to
`<body>`), so neither new component touches `lib/ui/portal.ts`;
`menuPosition.ts` is likewise untouched — bits-ui's floating-ui-based
`Content` positioning replaces it for these two components only.

**Proof of concept — 2 real sites migrated** (not all 85; one is the ask):
- `ProviderDetailView.svelte`: both "Thinking: …" `<select>`s (short list, no
  search) → `Select`.
- `AddCustomModelModal.svelte`: "Model type" `<select>` (rendered inside
  `Modal.svelte`) → `Select`. This is also what the escape-stack fix is
  verified against, since it is a Select genuinely nested inside a Modal.

**Verification done in this phase** (via the Docker bun toolchain — no bun in
the host shell): `svelte-check --tsconfig tsconfig.app.json` 0 errors / 95
warnings (same as before this change; `web/scripts/svelte-check-baseline.json`
unaffected), `oxlint --deny-warnings` 0 warnings / 0 errors, `go build ./...`
and `go vet ./...` both clean. A real `9router-go` binary was built against
the new bundle and driven with a real Chromium through the existing
`web/e2e/` harness:
- `e2e/providerThinkingSelector.test.ts` rewritten (native-`<select>` locators
  `selectOption`/`inputValue` → `getByRole('combobox')` click +
  `getByRole('listbox')`/`getByRole('option')`) — passes end to end, including
  the settings-persistence and page-reload assertions the original covered.
- A new `e2e/selectEscapeStack.test.ts` proves the nested-Modal case
  explicitly: Select opened inside the Add Custom Model modal, first Escape
  closes only the Select popover (Modal still visible), second Escape closes
  the Modal. A second case proves full keyboard selection (open, ArrowDown,
  Enter) end to end.
- `src/lib/ui/comboboxFilter.test.ts` (new, bun:test, no DOM): 10 cases
  covering empty/whitespace query, case-insensitive substring match, no
  matches, disabled options staying in filtered results, non-mutation, and
  `labelForValue` resolution/fallback.
- `src/components/connections/AddCustomModelModal.test.ts` (existing suite)
  updated for the one assertion that read the native `<select>`'s `disabled`
  wiring directly from the compiled output; the underlying condition
  (editing/saving/bulkSaving/testing) is unchanged, only how Svelte wires it to
  a component prop instead of a DOM attribute.

**Pending for the consolidated review pass** (per the wave-level decision to
defer heavy validation): the full `bun test src scripts` suite and
`ratchet:svelte` were not re-run end-to-end here (only `svelte-check` directly
and the touched test files); the other 83 native `<select>` sites are
untouched and still native.

**Bundle size** (`cd web && bun run build && du -sh dist`, measured via the
Docker bun toolchain, same machine/container both times):

| | `dist/` total | JS bundle (raw) | JS bundle (brotli) |
|---|---|---|---|
| Before (no bits-ui) | 5.1M | 1762.96 KB | 334.49 KB |
| After (bits-ui + Select + Combobox + 2 real usages) | 5.3M | 1870.65 KB | 361.65 KB |
| Delta | +0.2M | +107.69 KB (+6.1%) | +27.16 KB (+8.1%) |

This is the accepted, explicit tradeoff from the task brief: usability
(search, keyboard nav, a11y) over a "slightly weaker" bundle number, not
optimized away at the cost of the UX this was brought in for.

**Files**: `web/package.json`, `web/bun.lock` (bits-ui dependency),
`web/src/lib/ui/Select.svelte`, `web/src/lib/ui/Combobox.svelte`,
`web/src/lib/ui/comboboxFilter.ts` (new),
`web/src/lib/ui/comboboxFilter.test.ts` (new),
`web/src/components/connections/ProviderDetailView.svelte` (2 selects
migrated), `web/src/components/connections/AddCustomModelModal.svelte` (1
select migrated), `web/src/components/connections/AddCustomModelModal.test.ts`
(1 assertion updated for the new wiring), `web/e2e/providerThinkingSelector.test.ts`
(rewritten for the new control), `web/e2e/selectEscapeStack.test.ts` (new).
