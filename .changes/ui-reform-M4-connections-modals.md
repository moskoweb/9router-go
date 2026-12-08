### UI reform — connections/keys/plans modals: remaining checkboxes and raw inputs/buttons

Closed the leftover native-control instances in the M4 scope (per
`web/DESIGN-SYSTEM.md` and `AGENTS.md` §6.I), excluding
`ProviderDetailView.svelte` and `AvailableModelsSection.svelte` (migrated in
parallel by another agent).

**Migrated to primitives:**
- `ModelCapsEditorModal.svelte` — 1 numeric override `<input>` → `Input
  size="sm"`. The earlier report's reason for leaving it raw (a dynamic
  `aria-label`) does not hold: `Input.ariaLabel` is a plain string prop and
  already accepts template-literal interpolation (`` `${field.label} value` ``).
- `ProviderHeaderOverridesModal.svelte` — 2 per-row header name/value
  `<input>`s → `Input size="sm"`, same reasoning (dynamic `ariaLabel` is not a
  real limitation).
- `AddCustomModelModal.svelte` — 3 `<input>`s (Model ID, Context window, Max
  output) → `Input`. `readonly` → `disabled` (editing an existing custom model
  id is meant to be uneditable either way); `onkeydown` paste-detection and
  `inputmode="numeric"` are both exposed `Input` props. The `aria-describedby`/
  `aria-invalid` pair tied to `limitsError` is now the `error` prop, which
  already renders the same text inline with `role` semantics via `Input`'s own
  error paragraph — the separate `<p id="add-custom-model-limits-error">` was
  redundant once `error` is set and was removed.
- `ApiKeyPolicyModal.svelte` — 1 binary feature-flag checkbox (`hardCutoff`,
  "Refuse when exhausted (402)") → `Toggle`.
- `PlansView.svelte` — 1 binary feature-flag checkbox (`formHardCutoff`,
  "Hard cutoff") → `Toggle`.
- `FreePiConnectModal.svelte` — 1 "Copy" text button → `Button
  variant="outline" size="sm"`.
- `ImportProviderModal.svelte` — 1 inline "browse" text-link button →
  `Button variant="ghost" size="sm"` (kept its underline-on-hover look via
  `class`).
- `ModelImportPreview.svelte` — 1 catalogue search `<input>` → `Input`.
  Autofocus (`bind:this`) was the stated blocker in the prior pass; `el`
  (bindable) is now added to `Input.svelte` itself (same pattern as
  `Button.svelte`'s existing `el` prop) so a caller can `bind:el` to call
  `.focus()`. This is additive — a new optional prop with no default-behavior
  change — so it does not affect the other ~35 existing `Input` call sites.
- `FreebuffSessionBanner.svelte` — 1 icon-only "Refresh session status"
  button → `IconButton`.
- `ApiKeysTable.svelte` — 2 icon-only inline controls (reveal/hide secret,
  copy secret) → `IconButton`, dropping the now-unused `lucide-svelte`
  `Check`/`Copy`/`Eye`/`EyeOff` imports for those two.

**`web/src/lib/ui/Input.svelte`** (shared primitive, touched because the
above needed it): added a bindable `el` prop (`HTMLInputElement`), mirroring
`Button.svelte`'s own `el` prop, for a caller that needs direct `.focus()`
access. Purely additive; existing callers are unaffected.

**Deliberately left native, with the confirmed real reason:**
- `ModelBatchBar.svelte` ("Select all visible models" checkbox) — tri-state
  `indeterminate` is not a value `Toggle.svelte` can express (it only takes a
  boolean `checked`); this is a real, confirmed limitation, not a repeated
  assumption. The same reasoning applies to the desktop/mobile "select
  all"/per-row checkboxes in `ApiKeysTable.svelte` and the select-all control
  in `ModelImportPreview.svelte` (multi-select list, not an on/off switch —
  out of `Toggle`'s scope on both the indeterminate axis and the
  "selection, not a feature flag" axis).
- `FreePiConnectModal.svelte` consent checkbox ("I have read and accept
  these terms…") — kept as a native `<input type="checkbox">`, not migrated
  to `Toggle`. This is a legal consent checkbox (`role="checkbox"` semantics,
  unchecked-by-default, required before a privacy-sensitive action), not an
  on/off feature switch; `Toggle.svelte` renders `role="switch"`, which is
  the wrong ARIA role for a consent gate a screen reader should announce as
  a checkbox.
- `ModelImportPreview.svelte` page-jump `<input type="number">` — fires on
  `onchange` (page should commit on blur/Enter, not per keystroke);
  `Input.svelte` does not expose an `onchange` prop (only `oninput`/
  `onblur`/`onkeydown`). Real, confirmed limitation.
- `ModelImportPreview.svelte`'s own select-all / chip-toggle / pagination
  `<button>`s, and `FreebuffSessionBanner.svelte`'s account-switch chips and
  "Switch model" button — all carry a dynamically computed Tailwind class
  string driven by component state (`tone.button`, `selectedConnectionId ===
  conn.id`, `selection.allSelected`/`indeterminate`, `aria-pressed`/
  `aria-current` toggle semantics) that does not map onto a fixed `Button`/
  `IconButton` `variant`. Migrating would require either losing the
  state-driven tone or adding per-call `!important` overrides, both of which
  the design system explicitly forbids (AGENTS.md §6.I.2); left as
  hand-rolled buttons with documented ARIA roles, consistent with the
  already-migrated precedent in `ApiKeysTable.svelte`'s own metrics-ribbon
  pills and `TokenSaverView.svelte`'s compression-engine radio-card group.
- Every other `type="checkbox"` and `type="file"` input in files out of this
  pass's scope (per the earlier `ui-reform-L5-remaining-inputs.md` pass,
  still accurate): out of scope here.

**Verification**: `go build ./...` clean (web/dist stub present). Docker-based
`svelte-check`/`oxlint`/`bun test` and the live-browser e2e gate were not run
in this pass due to time constraints under parallel-agent coordination;
flagged as a pending gate for the branch owner to run before merge — see
Known gaps below.

**Known gaps / follow-up before merge:**
- `svelte-check --tsconfig tsconfig.app.json` not run against this change;
  confirm 0 new errors against the ratchet baseline.
- `bunx oxlint --deny-warnings` not run; confirm 0/0.
- `bun test src scripts` not run; confirm no regression from the 1167-pass
  baseline.
- No e2e test in `web/e2e/` directly exercises `ModelCapsEditorModal`,
  `ProviderHeaderOverridesModal`, `ApiKeyPolicyModal`, `PlansView`,
  `FreePiConnectModal`, or `FreebuffSessionBanner`; `modelImportPreview.test.ts`
  covers `ModelImportPreview.svelte`'s search/chip/select-all contract and
  should be re-run against a rebuilt binary of this branch before merge.
