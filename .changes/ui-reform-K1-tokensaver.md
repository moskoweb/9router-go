### UI reform K1 — TokenSaverView.svelte design-system compliance

- **Confirm-dialog reimplemented by hand → `ConfirmModal.svelte`.** The
  "Install [ml]" / "Remove [extra]" confirmation (`extrasConfirm` state) was a
  hand-rolled `fixed inset-0 z-50 ... bg-black/60 backdrop-blur-sm` overlay with
  no Escape handling and no overlay-click coordination with the shared escape
  stack (`escapeStack.ts`). Replaced with `ConfirmModal.svelte`, preserving the
  exact same title/message/confirmText/variant/onConfirm behavior used by
  `PricingView.svelte`/`TranslatorWorkbenchView.svelte`.
- **13 occurrences of `bg-surface-1`** (a token that does not exist in
  `web/src/index.css` — only `bg-surface`/`bg-surface-2`/`bg-surface-3` are
  defined) replaced with the correct token based on context:
  - Form controls (textareas, text/URL inputs) inside a `bg-surface-2/40`
    semi-transparent panel → `bg-surface-2`, matching `Input.svelte`'s own
    field background so the field reads the same as every other form field on
    the page.
  - Content/preview cards (the 3 "Optimal Setup" synergy cards, the RTK
    category-filter accordion panel, the RTK/Caveman test-bench result cards,
    the Caveman prompt-preview loading placeholder) → `bg-surface`, for
    contrast against the `bg-surface-2/40` panel that contains them (a flat
    surface-2-on-surface-2 would have had no visible separation).
- **2 non-existent color tokens**: `text-text-secondary` (line ~944) →
  `text-text-muted` (the closest documented secondary-text token);
  `text-secondary` (line ~961, a Material Symbols icon color inside the
  "Caveman" synergy card) → `text-info` (an existing documented status color,
  used elsewhere e.g. `SettingsView.svelte`), chosen to keep the 3 synergy-card
  icons visually distinct (RTK=`text-primary`, Caveman=`text-info`,
  ADHD=`text-success`) now that the invented token is gone.
- **4 hand-rolled pill/tab groups migrated to `SegmentedControl.svelte`**:
  RTK "Compression Intensity" (Minimal/Standard/Aggressive), Caveman
  "Terseness Intensity" (Lite/Full/Ultra/+ Wenyan variants), "Ponytail
  Strategy" (Lite/Full/Ultra), and "ADHD Style Intensity" (Full/Lite) — each
  was a `{#each} <button>` loop toggling one `xLevel === item.id` string with
  no `role="radiogroup"`/`role="radio"` wiring, the same pattern already fixed
  for the Simple/Advance mode switches and the retention/language pills in a
  prior commit (`b0da9282`). The 2 "Simple/Advance" tab-bars mentioned in the
  audit were already migrated before this branch; this pass covers the 4
  remaining intensity-pill groups the audit's "22 raw buttons" count included.
- **Uninstall `[extra]` link-button → `Button` (`variant="danger-soft"`,
  `size="sm"`)**: was a bare `<button>` styled as an underlined red link; now
  uses the tinted destructive variant designed for a row-level delete next to
  a page-level action.
- **Headroom "Setup"/"Manage" link-button → `Button` (`variant="ghost"`,
  `size="sm"`)**: was a bare underlined `<button>`.
- **3 remaining raw `<button>`s kept, with an inline comment explaining why**:
  - The RTK category-row click-through button (disclosure row, two lines of
    content: label+badge then a truncated description) — does not fit
    `Button.svelte`'s fixed single-row height scale without an `!important`
    size override, which `AGENTS.md` §6.I.2 forbids. The adjacent `IconButton`
    already owns the same toggle action with a correct accessible name; this
    button is purely a larger click target over the row's text.
  - The 2 "Compression engine" (Built-in / External proxy) radio-cards in the
    Headroom setup modal — each carries a title line plus a description line,
    which neither `SegmentedControl` (single-line label) nor `Button` (fixed
    height) can render without reinventing the component's internals. Kept as
    a hand-built `role="group"`/`aria-pressed` radio-card group using only
    documented tokens.
- **3 manually-styled text inputs → `Input.svelte`**: the Caveman "Custom
  Protected Keywords" field, and the Headroom modal's "Proxy URL" and
  "Timeout (ms)" fields. All three commit their value on blur rather than on
  every keystroke, so `Input.svelte` gained an optional `onblur` prop
  (additive, opt-in, mirrors the existing `oninput` prop) — every other
  caller of `Input` is unaffected since the prop defaults to `undefined`.

**Not touched** (out of this branch's file scope, per the audit's own
"Achados agregados" section): the 2 range sliders, 1 checkbox, and 2 number
inputs in the Cache TTL/Max Entries grid — none of these are the "3 inputs de
texto" the audit flagged, and the range/checkbox inputs have no `Input.svelte`
equivalent (native `type="range"`/`type="checkbox"` are a different control
family).

**Verification**: `go build ./...` clean; `svelte-check --tsconfig
tsconfig.app.json` → 0 errors (65 pre-existing warnings in unrelated files,
baseline unchanged); `oxlint --deny-warnings` → 0/0; `bun test src scripts` →
1167 pass / 0 fail (same count as before this branch); the 3 existing
`web/e2e/tokenSaver*.test.ts` suites (dedup, safe-cleanup, wiring) pass
against a real built binary in Chromium — 4/4 tests green, confirming the
`ConfirmModal` and `SegmentedControl`/`Input` migrations did not break the
real DOM behavior those suites exercise.
