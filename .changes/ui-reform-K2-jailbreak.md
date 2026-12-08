### UI reform — JailbreakView.svelte consistency pass (slice K2)

Follow-up sweep of `UI-AUDIT-REPORT.md`'s `JailbreakView.svelte` findings
(22 raw buttons, 4 off-scale radii, 3 hand-rolled Card divs, 2 manual tab
bars, 11 hand-styled inputs, inline confirm/cancel links), scoped to
`web/src/components/JailbreakView.svelte` and `web/src/components/jailbreak/`
only.

**Fixed:**

1. **4 `rounded-[6px]` badges → `rounded-[8px]`.** Selected-count pill (×2),
   kind badge, provider-prefix badge. `rounded-[8px]` is the nearest radius
   on the documented control scale (`rounded-[8px]`/`[10px]`/`[14px]`/`2xl`);
   small badges read fine at that size, no layout regression.
2. **3 hand-rolled summary-strip divs → `Card`.** `rounded-[14px] border
   border-border-subtle bg-surface p-4 shadow-[var(--shadow-soft)]` replaced
   with `<Card padding="sm" class="bg-surface-2/60">`, the exact convention
   the rest of the page already uses for its other cards (How it works,
   Global exclude list) — one Card convention on the page instead of two.
3. **"Preset source" 3-tab bar (role="tablist") → `SegmentedControl`.**
   Dropped the per-option Material Symbols glyph (edit/upload_file/
   cloud_download): `SegmentedControl` has no icon slot, consistent with
   every other `SegmentedControl` migration in this codebase, none of which
   carry icons. The "Binding mode" (Single/Bulk) tab bar lower in the same
   file was already migrated in an earlier commit (`86737473`) — confirmed,
   not re-touched.
4. **5 of ~13 raw `<input type="text">` → `Input.svelte`.** Sync-source form
   (Repository or URL, Ref) and preset editor (ID, Name, Source file name).
   **The remaining ~8 were left as hand-written inputs** — they need
   `list=`/`ariaLabel=`/`onkeydown=`/`onfocus=` passthrough props that the
   `Input.svelte` on this branch does not expose yet (those props ship on
   the sibling `feat/ui-reform-L6-misc-inputs` branch, not merged into this
   worktree). Dropping the datalist suggestion, Enter-to-submit or
   outside-click combobox behavior to force a fit was judged worse than
   leaving them hand-written; revisit once `Input.svelte` gains those props.
5. **Inline Confirm/Cancel delete links → `Button variant="ghost" size="sm"`**
   with `!h-auto !p-0 !text-xs` overrides, matching the identical pattern
   `jailbreak/JailbreakKeyScope.svelte` already uses for the same decision
   (delete preset / delete key binding). Kept as inline text controls, not a
   `ConfirmModal` popup — the inline confirm-in-place UX (no popup, confirms
   next to the row it affects) reads as a deliberate choice already present
   on the sibling file, not an oversight to "fix" into a modal.
6. **Remaining raw `<button>` text links → `Button variant="ghost" size="sm"`.**
   "Clear" (×2), "Clear all", "Hide/Show payload", "Preview markdown",
   "Select all matches" — all used the same `!h-auto !p-0` override shape.
7. **2 hand-rolled preset-search dropdowns → `Combobox`.** The single-bind
   modal's "Preset" field and the bulk-arm modal's "Bind the picked ids to…"
   field each reimplemented a filtered dropdown by hand: own
   `*PresetSearch`/`*PresetDropdownOpen`/`*PresetOptions` state, a
   `document.addEventListener('click', ..., true)` outside-click handler,
   and 2 raw `<button>` per rendered row. Replaced both with `<Combobox>`
   (already used elsewhere on this page for the binding-prefix filter and
   rebind-preset picker) — `Combobox` owns its own open/filter/outside-click/
   escape-stack handling, so the dedicated outside-click `$effect` and ~70
   lines of duplicated state were deleted outright, not just hidden.
   **Result: 0 raw `<button>` elements remain in `JailbreakView.svelte`**
   (was 23 per the audit; 22 were actually present, 1 pair was a
   confirm/cancel link counted together).

**Confirmed already done, not re-touched:**

- `jailbreak/JailbreakTester.svelte`'s "Tester mode" tab bar — already
  `SegmentedControl` as of commit `05fff047` (prior to this slice).
- `JailbreakView.svelte`'s "Binding mode" (Single/Bulk) tab bar — already
  `SegmentedControl` as of commit `86737473` (prior to this slice).
- 6 icon-action buttons (preset edit/duplicate/delete, binding edit/unbind,
  remove picked file) — already `IconButton` from the earlier
  `ui-reform-I-mass-migration` slice.

**e2e: pre-existing failure, not a regression.** The only e2e suite touching
this directory (`web/e2e/personaKeyScope.test.ts`) fails at its first
assertion — clicking the "API key" `Combobox` trigger in
`jailbreak/JailbreakKeyScope.svelte` does not open its listbox via
Playwright's synthetic click (typing + ArrowDown does open it), so the
test times out waiting for `role=listbox`. Verified this is **not**
introduced by this slice: built commit `e9daa2b5` (this branch's base, before
any commit in this slice) in an isolated `git worktree`, ran the identical
Docker/Playwright toolchain against it, and got the exact same failure —
`JailbreakKeyScope.svelte` is untouched by this slice's diff
(`git diff e9daa2b5 HEAD -- web/src/components/jailbreak/JailbreakKeyScope.svelte`
is empty). This is a `Combobox`/bits-ui click-to-open defect outside this
slice's scope (`web/src/lib/ui/Combobox.svelte`), not something this PR
introduced or is positioned to fix without touching a shared primitive.

**Verification** (via the Docker bun toolchain — no bun in the host shell;
Go build from the host toolchain):
- `go build ./...` (with a `web/dist` stub) — clean.
- `svelte-check --tsconfig tsconfig.app.json` — 0 errors / 67 warnings
  (baseline `svelte-check-baseline.json` `totalErrors: 0` unaffected).
- `oxlint --deny-warnings` — 0 warnings / 0 errors.
- `bun test src scripts` — 1167 pass / 0 fail (identical count to the
  pre-slice baseline — no tests added or removed).
- `bun run build` (real Vite bundle) + `go build -o 9router-go` (real
  binary) — both succeed; the real binary was used to reproduce the e2e
  pre-existing-failure diff above.

**Files**: `web/src/components/JailbreakView.svelte` only.
