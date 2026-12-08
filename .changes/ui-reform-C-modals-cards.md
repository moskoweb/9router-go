### UI reform: migrate manual overlays to `Modal.svelte` and manual panels to `Card.svelte` (modals/cards slice)

Part of the §6.I "UI Primitives — Mandatory Component Usage" reform. This slice
covers `web/src/components/media/`, `web/src/components/analytics/`,
`web/src/components/cli-tools/`, `UpdateModal.svelte`, `ChangelogModal.svelte`,
and the overlay-only portions of `EndpointView.svelte` and `CliToolsView.svelte`.

#### Modals migrated to `Modal.svelte` (10 dialogs)

- `TtsExampleCard.svelte`: "Select Language" picker.
- `MediaWebView.svelte`: "Create Combo" and "Manage Combo" dialogs (web search /
  web fetch tab).
- `MediaProviderDetail.svelte`: "Add Connection" and "Edit Connection" dialogs.
- `RequestDetailsTab.svelte`: the request payload detail dialog.
- `HermesToolCard.svelte`: "Manual Configuration" dialog.
- `UpdateModal.svelte`: the update/changelog dialog (the non-dismissible
  "Disconnected" full-screen state is kept as a bespoke overlay — see exception
  below).
- `ChangelogModal.svelte`: the full change log dialog.
- `EndpointView.svelte`: "Create API Key", "Bulk Keys Created", "API Key
  Created", "Tunnel Settings" (tabbed), "Disable Cloudflare Tunnel", "Disable
  Tailscale" — 6 dialogs.
- `CliToolsView.svelte`: the per-tool configuration detail dialog.

All manual backdrop/Escape-key handlers were removed in favor of
`Modal.svelte`'s shared `escapeStack` (topmost-dialog-only Escape, overlay
click-to-close, background-scroll lock).

#### Cards migrated to `Card.svelte` (panels)

- `MediaProviderDetail.svelte`: Connections panel, Models panel, Config panel,
  and the generic Example Playground panel (4 panels) now use `Card`.
  `TtsExampleCard.svelte` and `HermesToolCard.svelte` already used `Card`
  before this slice; no change needed there beyond the modal work above.

#### Documented exceptions (not forced into the primitive)

- `UpdateModal.svelte` "Disconnected Overlay": kept as a bespoke full-screen
  `fixed inset-0` block, not a `Modal`. It is a terminal, non-dismissible state
  (the server has actually stopped) — `Modal`'s Escape/overlay-click-to-close
  semantics do not fit a screen the user cannot back out of.
- `RequestDetailsTab.svelte` detail dialog: the original header carried a
  status dot + provider badge + account chip + combo chip alongside the title.
  `Modal.svelte`'s header slot only accepts a plain string `title` + glyph
  `icon` (no header snippet), so that row was kept as the first element of the
  body instead of being forced into the title string.
- `ChangelogModal.svelte`: the original header also carried a "GitHub
  Releases" link beside the close button; moved to the top of the body for the
  same reason (no header snippet).
- `EndpointView.svelte` "Tunnel Settings": a two-level header (title row + a
  3-tab bar) with a footer whose content depends on the active tab. The tab
  bar is kept as the first element of the scrollable body; the footer
  `{#snippet footer()}` keeps its per-tab branch.
- `CliToolsView.svelte` tool detail dialog: header carries an icon/image badge,
  a status pill next to the name, and a description line — kept in the body
  for the same header-slot-shape reason as above.

#### Scope note

`EndpointView.svelte` and `CliToolsView.svelte` were touched for their overlay
sections only, per the parallel-work split for this reform wave — the rest of
both files (slated for decomposition by another phase) was left untouched.
`connections/`, `combos/`, and `keys/` were explicitly out of scope (owned by
sibling branches in this wave) and were not touched.

#### Verification

- `go build ./...` passes (with `web/dist` stub per AGENTS.md §7 note; no Go
  source touched).
- Manual review: every migrated dialog's `<div>`/`{#if}`/`{#snippet}` block
  counts verified balanced via a small Python stack-scan per file (fast,
  scriptable substitute for a full `svelte-check` pass, which is deferred to
  the consolidated final review for this reform wave per explicit instruction).
- Full `svelte-check` / `bun run e2e` / oxlint are deferred to the consolidated
  final review across all three parallel slices of this wave, per instruction.
