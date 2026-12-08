### Fixed

- **ProfileSettingsView.svelte design-system consistency fixes** (UI reform
  K4, tracked in `.planning/UI-AUDIT-REPORT.md`'s ProfileSettingsView.svelte
  section):
  - All 7 `<Select>` instances that had no explicit `size` prop now set one
    explicitly (`size="md"` for the form-style Selects in Security/SSO/Routing
    sections, `size="sm"` for the Selects sitting beside `size="sm"`
    Buttons/IconButtons in the Observability, Currency, Sidebar and Usage
    dashboard sections), matching the size of their sibling controls in the
    same row/section instead of relying on `Select`'s implicit `md` default.
  - 4 `variant="outline"` `Button`s carrying ad-hoc `!important` color
    overrides (`!bg-amber-500/10`, `!bg-brand-500/10` + `!border` + `!text`)
    were replaced with real `Button.svelte` variants, after evaluating each
    action's actual risk:
    - *Retry* (storage-stats fallback): not destructive → `variant="outline"`
      with no override.
    - *Compact Database (VACUUM)*: rewrites the file in place, does not
      delete data → `variant="secondary"`, matching its row siblings "Prune
      Expired Records" / "Prune Usage History".
    - *Restart Gateway*: drops every in-flight request, genuinely risky to
      active work → `variant="danger-soft"`, the primitive this ad-hoc tint
      was reverse-engineering.
    - *Load Anti-Poisoning Preset*: only writes a template string into a
      textarea, fully reversible → `variant="secondary"`.
  - 6 raw `<button>` tags migrated to primitives: a text toggle
    ("Change Master Password") and two "Reset order" links to
    `Button variant="ghost"`; 3 icon-only password-visibility toggles to
    `IconButton` (matching the existing pattern in `LoginView.svelte` for the
    same control, including the `absolute inset-y-0 right-1 my-auto`
    placement).
  - 10 of the 62 `text-[11px]`/`text-[10px]`/`text-[14px]` occurrences
    bumped to `text-xs` (12px): specifically the labels of interactive
    controls (3 password-field labels, 4 Select labels in the retention
    grid, 2 "Preset" Select labels, 1 currency-code label beside its rate
    input) where sub-12px text hurt legibility on a control a user reads
    before acting on it.

### Not changed (audited, deliberately left as-is)

- The remaining ~52 `text-[11px]`/`text-[10px]` occurrences in
  `ProfileSettingsView.svelte` are decorative/secondary text — hint
  paragraphs under a field, dimmed section sub-labels, storage-stat value
  annotations, badges ("Server managed", "Order fixed by the layout"),
  uppercase group headers — not controls a user must read to act on. Forcing
  these to `text-xs` would be a cosmetic size bump with no legibility
  benefit, so they were left alone; not every `text-[Npx]` in this file is a
  defect.
- The 2 `text-[14px]` occurrences on the drag-handle `material-symbols-outlined`
  glyphs are untouched: per `AGENTS.md` §I.2, Material Symbols glyph sizing
  is the documented exception to the closed size scale (a glyph size, not a
  text/box scale).
- The "Retry" button in the storage-stats error state kept `variant="outline"`
  rather than moving to `danger-soft`: a failed read of diagnostic stats is
  not a destructive action, so giving it the same tinted-danger treatment as
  "Restart Gateway" would overstate its risk.
