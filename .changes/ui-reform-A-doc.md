### Documentation: mandatory UI primitive usage (`AGENTS.md` §6.I, `web/DESIGN-SYSTEM.md`)

- Added `AGENTS.md` §6.I "UI Primitives — Mandatory Component Usage", documenting
  the substitution table (inline `<button>` → `Button.svelte`, hand-rolled
  `fixed inset-0` overlay → `Modal.svelte`/`ConfirmModal.svelte`, manual panel →
  `Card.svelte`, manual pill → `Badge.svelte`, native `<select>` → upcoming
  `Select`/`Combobox`), each with a real before/after code example cited from
  the current codebase (`ProviderDetailView.svelte`, `TtsExampleCard.svelte`,
  `AnalyticsView.svelte`).
- Documented the closed size scale (§6.I.2): no loose `text-[Npx]` /
  `rounded-[Npx]` / `px-N` / `py-N` / `h-N` in a view component — use a
  primitive's `size`/`variant`/`padding` prop, or fall back to the already
  documented §6.C tokens and Tailwind's standard scale.
- Documented the file-size discipline for `.svelte` view components (~600-800
  line threshold), citing `ProviderDetailView.svelte` (6,264 lines today) as
  existing, tracked debt — not resolved by this change.
- Documented the upcoming `Select`/`Combobox` primitives (built on `bits-ui`,
  landing from parallel branch `feat/ui-reform-B-primitives`), explicitly
  noting they did not exist in `web/src/lib/ui/` as of this writing and telling
  readers to verify presence and read `.changes/` for the real API before use.
- Added `web/DESIGN-SYSTEM.md`: a per-component quick reference for every
  primitive in `web/src/lib/ui/` (`Button`, `Modal`, `ConfirmModal`, `Menu` +
  `MenuItem`, `Card`, `Badge`, `DeprecatedBadge`, `Input`, `Toggle`,
  `CountedSelect`, and a placeholder section for `Select`/`Combobox`), each with
  its props table and a minimal copy-paste snippet.
- Motivation: a grep + Codegraph audit found 16 loose `text-[Npx]` values, 13
  `rounded-*` variants, 11/16 `px-N`/`py-N` variants, inconsistent button
  heights, `Button.svelte` used in only 21 files against 595 raw `<button>`
  tags, `Modal.svelte` bypassed by at least 3 hand-rolled overlays, and 85
  native `<select>` tags across 43 files — despite the design system already
  existing in `web/src/index.css` and `web/src/lib/ui/`. This is documentation
  only; no `.svelte`/`.go` behavior changed.
