### UI reform L3 — ProviderDetailView / AvailableModelsSection consistency fixes

Scope limited to `web/src/components/connections/ProviderDetailView.svelte`
and `AvailableModelsSection.svelte` per the `.planning/UI-AUDIT-REPORT.md`
ConnectionsView findings. `ProviderDetailView.svelte` (6264 lines) is not
decomposed here — that is a separate, already-flagged §6.I.4 size violation.

- Fixed: 6 `<Button size="md">` outliers in the empty-connections state now
  match `size="sm"`, used by the page everywhere else — they were an exact
  duplicate of the "Bottom Add Button" block a few hundred lines down, which
  was already `sm`. No `md` kept deliberately; none of the 6 were an isolated
  page-level primary action.
- Fixed: "Delete" (single provider node) now uses `variant="danger"` instead
  of `secondary` — it is an isolated, definitive destructive action, same
  class as "Delete Selected" a few lines below in the same file.
- Fixed: "Delete Selected (N)" now uses the `danger-soft` variant instead of
  `variant="danger"` plus a `!bg-red-500/10 ...` override — `danger-soft`
  already exists in `Button.svelte` precisely for this shape (list-level
  delete next to other secondary actions), added during the UI-reform audit
  from this exact call site plus two siblings in CliToolsView/ModelBatchBar.
- Fixed: `border-gray-300` (2 occurrences, native checkbox styling) replaced
  with `border-border`.
- Fixed: `bg-gray-900` (6 occurrences, `AvailableModelsSection.svelte`
  capability tooltips) replaced with `border-border bg-surface-3` +
  `shadow-[var(--shadow-elev)]` — the same floating-panel treatment
  `Menu.svelte` and others already use, so tooltips respond to the light/dark
  theme instead of being pinned dark.
- Decision (not changed): `text-rose-*`/`text-purple-*`/`text-orange-*` in
  `ProviderDetailView.svelte` (4 occurrences total across the whole file, not
  41 — the audit's line range overlapped with the `text-[11px]` sweep) are
  kept. Each is a narrow, independent state/category signal, not one
  "category color" convention: orange=Banned tab + hard account lock,
  purple=Mistral-only Vibe Code usage lane, rose=exhausted-quota severity
  above a plain amber cooldown. Added inline comments at each site mapping
  the color to its meaning instead of leaving it looking accidental.
- Decision: `text-[11px]` (14 occurrences) standardized to `text-xs` (the
  Tailwind default 12px scale step). These were mixed uses of the same
  element type — muted helper/secondary text under a label or input — with
  `text-xs` already used for the identical role elsewhere in the same file
  (e.g. `secondaryConnLabel`, the sort-mode label). This was not a
  case of an established internal convention; it was inconsistent sizing for
  the same element kind, so it was normalized to the standard scale rather
  than preserved.

Not touched (owned by other in-flight agents per the task boundary): native
`<select>`/`<Combobox>` sizing in `EditCompatibleNodeModal.svelte`,
`AddCompatibleNodeModal.svelte`, `CustomJsonFields.svelte`,
`AddCustomModelModal.svelte`, `AddConnectionModal.svelte`,
`ModelCapsEditorModal.svelte`.

Verified: `go build ./...`, `svelte-check` (0 errors, matches
`svelte-check-baseline.json`), `oxlint --deny-warnings` (0/0), `bun test src
scripts` (1167 pass / 0 fail, unchanged from baseline), and the 6 e2e tests
touching this surface (`providerThinkingSelector`, `mediaProviderDeeplink`,
`qoderDeviceOAuth`, `mediaAddConnection`) against a real built binary — all
pass.
