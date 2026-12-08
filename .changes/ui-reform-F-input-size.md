### Fixed

- `Input.svelte` had no `size` prop while `Button`, `Select` and `Combobox`
  already exposed `sm` / `md` / `lg`. A form mixing `Input` with a `Button` or
  `Select` at `size="sm"` showed visibly mismatched row heights — the bug an
  operator reported by screenshot ("tamanhos diferentes ... fora do padrão").
- Added `size?: 'sm' | 'md' | 'lg'` to `Input.svelte`, default `'md'`. The
  exact scale, matching the real height of the sibling primitives at the same
  name:
  - `sm`: `h-10 sm:h-7` (44px on a phone below the `sm:` breakpoint, 28px from
    `sm:` up) — same deliberate responsive pair as `Button`'s `sm` (see its
    comment: a flat `h-7` reads as a chip, not a control, on a 390px
    viewport). `px-2.5 text-xs rounded-[8px]`, matching `Select`/`Combobox`'s
    `sm`.
  - `md`: `h-9 px-3 text-sm rounded-[10px]` — identical to `Button`'s `md` and
    `Select`/`Combobox`'s `md`. This is also the closest match to the
    component's pre-existing fixed `py-2.5 px-3` (~42px), so every caller that
    never passes `size` keeps its current look unchanged.
  - `lg`: `h-11 px-4 text-sm rounded-[10px]` — identical to `Button`'s `lg`
    (`Select`/`Combobox` use `px-4` too).
  - The field's own 16px-below-`sm:` text size (iOS Safari auto-zoom guard,
    present before this change) is folded into each size's class string
    rather than appended after it, so Tailwind's generated order can't let
    two `text-*` utilities at the same specificity fight for which wins.

### Usage audit (57 `<Input>` sites across 11 files)

Went file by file; applied `size="sm"` only where an `Input` sits in the same
row/toolbar as a `Button`/`Select` already at `size="sm"` (the actual source
of the visual mismatch), left everything else on the default `md`:

- **`size="sm"` added (2 sites, 1 file)**: `ModelBreakerView.svelte` — the
  "Filter model…" / "Provider…" filter bar mixes two `Input`s with
  `Button size="sm"` (`Refresh`, `Reset all`) on the same toolbar row.
- **Left on default `md` (55 sites, 10 files)**: every other `<Input>` is
  either (a) a standalone modal/form field with no competing control on the
  same row — `PricingView`'s edit-pricing modal, `ProfileSettingsView`'s
  branding/security fields, `ProxyPoolsView`'s single-pool and relay-deploy
  modals, `CreateComboModal`'s combo-name field, `AddCompatibleNodeModal` /
  `EditCompatibleNodeModal`'s connection forms, `ProviderNodeLimitsField`'s
  capacity-limit grid, `AutoPingScheduleModal`'s schedule grid,
  `SecurityPanel`'s policy editor — or (b) paired only with a `Select`/
  `Button` that itself has no explicit `size` (so it is already `md`, e.g.
  `CustomJsonFields`'s extra-field name/value pair next to a default-size
  `Select`). None of these needed a change: default `md` already matches
  their neighbors.

### Not obvious, documented here

- `CustomJsonFields.svelte` has `Button size="sm"` rows (field editor mode
  toggle, per-field "Delete", "Add field"), but those buttons are never on
  the same row as an `Input` — the `Input`s pair with a default-`md` `Select`
  one grid cell over. Left at default; adding `size="sm"` there would create
  a *new* mismatch against that `Select`, not fix one.
- `SecurityPanel.svelte`'s "Rotate master key" `Input` sits above (not beside)
  a `Button size="sm"` — stacked vertically, not a height-matching concern.
  Left at default `md`.
- Several `ProxyPoolsView.svelte` toolbars mix `Select size="sm"` /
  `Button size="sm"` controls, but none of those rows contain an `Input` —
  the `Input`s in that file live exclusively inside modal forms with
  default-size `Button`s. No `Input` in this file needed `size="sm"`.
