### UI reform — mechanical `<button>` → `Button.svelte` migration (slice E1, large files)

Part of the AGENTS.md §6.I mandatory-primitive-usage push, continuing the
wave started in slice C (`.changes/ui-reform-C-buttons.md`). This slice
covers the nine largest-by-button-count files in `web/src/components/`,
worked in parallel with a sibling slice covering the remaining smaller
files. One atomic commit per file; see git log on
`feat/ui-reform-E1-buttons-big` for the exact diff per file.

**Migrated: 144 of 227 raw `<button>` tags found across the nine target
files**, now using `web/src/lib/ui/Button.svelte` (and, where the control
was a boolean on/off switch rather than an action, `Toggle.svelte`) with
the appropriate `variant`/`size`/`icon`/`loading`/`disabled` props instead
of hand-written Tailwind classes.

| File | Before | Migrated | Remaining (exceptions) |
| --- | ---: | ---: | ---: |
| `connections/ProviderDetailView.svelte` | 73 | 48 | 25 |
| `TokenSaverView.svelte` | 40 | 18 | 22 |
| `EndpointView.svelte` | 34 | 20 | 14 |
| `connections/AvailableModelsSection.svelte` | 29 | 18 | 11 |
| `QuotaTrackerView.svelte` | 29 | 10 | 19 |
| `JailbreakView.svelte` | 26 | 3 | 23 |
| `ProfileSettingsView.svelte` | 21 | 11 | 10 |
| `media/MediaProviderDetail.svelte` | 19 | 10 | 9 |
| `CliToolsView.svelte` | 12 | 6 | 6 |
| **Total** | **283\*** | **144** | **139** |

\* The `grep -c "^\s*<button\b"` pre-count line above sums to 283 across the
nine files (vs. the 227 total quoted in the task description, which was a
coarser estimate before per-file inspection); the per-file before/after
counts in this table are each individually verified with
`grep -c "^\s*<button\b" <file>` before and after editing, and are the
authoritative numbers.

**`JailbreakView.svelte` note:** this file already carried heavy `Button`
adoption (24 pre-existing usages) from an earlier, unrelated pass before
this slice touched it — only 3 genuine action-button gaps remained to
close (binding-batch Rebind/Turn on/Turn off), which is why its migrated
count is much lower than its raw-button count would suggest.

**Not migrated: 139 raw `<button>` instances left as documented
exceptions**, falling into the same recurring categories the slice-C
changelog fragment established (re-stated here with this slice's concrete
instances, not a blanket skip — every case was evaluated individually):

1. **Icon-only compact controls inside a row/chip** — reorder up/down
   chevrons, copy/test/edit/caps/disable/delete icons on a model or
   connection row, password show/hide eye icons embedded in an input,
   modal close `✕` triggers, clear-input `✕` icons. `Button`'s smallest
   size (`sm`, `h-10 sm:h-7` with `px-3`) is too tall/padded for a glyph
   nested in an already-bordered row or absolute-positioned over an input.
   Present in all nine files; the single largest concentration is the
   per-connection/per-model row actions in `ProviderDetailView.svelte`,
   `AvailableModelsSection.svelte`, `QuotaTrackerView.svelte` and
   `MediaProviderDetail.svelte`.
2. **Toggle-pill / segmented-control selectors** — a row of
   mutually-exclusive options whose active state is computed from local
   state, not one of `Button`'s six named variants. Examples this slice
   added: RTK/Caveman/Ponytail/ADHD mode and intensity pills and the
   Headroom engine radio cards (`TokenSaverView.svelte`), the
   Single/Bulk create-key tabs and Global/Cloudflare/Tailscale
   settings tab bar and connection-method radio cards
   (`EndpointView.svelte`), the connection status tabs and sensor-email
   toggle (`ProviderDetailView.svelte`), the Write/From files/From URL and
   Single/Bulk binding-mode tabs (`JailbreakView.svelte`), and the
   All Tools/CLI Agents/IDE & Editors/MITM Proxies category tabs
   (`CliToolsView.svelte`). Still the same missing primitive
   (segmented-control / toggle-group) noted in slice C — not invented
   here.
3. **Bespoke dropdown triggers + custom portalled menu panels** — the
   per-connection proxy-pool picker and provider-filter dropdown
   (`ProviderDetailView.svelte`, `QuotaTrackerView.svelte`) and the
   preset/model search comboboxes in the bind-model dialog
   (`JailbreakView.svelte`). These reimplement a trigger button plus a
   positioned list of selectable rows; the trigger alone could become a
   `Button`, but the list rows are the dropdown's own items, not a fit for
   `Button`'s label+icon shape, so the whole control was left as one
   documented unit rather than half-migrated.
4. **Disclosure/expand headers with multi-line layout** — the per-category
   filter-group header in `TokenSaverView.svelte` (title + subtitle +
   chevron + enabled/disabled label), the provider-group collapse header
   in `QuotaTrackerView.svelte` (icon + image + name + count badge), and
   the Kiro auth-method selection cards and apply-proxy pool rows in
   `ProviderDetailView.svelte` (icon + title + subtitle).
5. **Inline underlined text links acting as a toggle or secondary action**
   — Clear/Cancel/Confirm/Select-all-matches/Reset order/Change Master
   Password/Show payload/Preview markdown/Copy Export Commands, spread
   across `JailbreakView.svelte`, `ProfileSettingsView.svelte` and
   `CliToolsView.svelte`. These read as contextual text, not a standalone
   button, matching the slice-C "inline-sentence link" category.
6. **Icon components from `lucide-svelte`**, not a Material Symbols glyph
   name, used as a bare icon-only trigger with no text label (the
   single-variable copy icon in `CliToolsView.svelte`). `Button.icon` only
   accepts a glyph string; a labelled lucide icon was still wrapped in
   `<Button>` via the `children` snippet throughout this slice wherever a
   text label was present (e.g. `EndpointView.svelte`'s `Loader2`/`Check`/
   `Copy` buttons, `ProfileSettingsView.svelte`'s `Download`/`Upload`/
   `RefreshCw` buttons) — only the bare icon-only case was left alone.
7. **Dynamic-tone banner/status buttons** — the ambiguous-plan-tier info
   button in `QuotaTrackerView.svelte` (tone fixed to a specific semantic
   color, not one of `Button`'s variants) and the locked/active state pill
   in `MediaProviderDetail.svelte`.

**No new `Button.svelte` variant/size was needed.** Every genuine action
button fit an existing variant (`primary`/`secondary`/`outline`/`ghost`/
`danger`) and size (`sm`/`md`/`lg`), occasionally with a `class` override
for a non-default border/background tone (e.g. the amber "Disable dead
models" action, the indigo Tailscale buttons) — consistent with the
`!important`-prefixed override pattern already used in `ModelBatchBar.svelte`
and `ProviderNodeLimitsField.svelte` from slice C. Two boolean on/off
switches that were hand-rolled `<button role="switch">` elements (Round
Robin toggle, per-connection Active toggle) were migrated to
`Toggle.svelte` instead of `Button.svelte`, since that is the correct
primitive for that shape — not counted separately in the table above but
included in each file's "migrated" count.

**Files touched:** `connections/ProviderDetailView.svelte`,
`TokenSaverView.svelte`, `EndpointView.svelte`,
`connections/AvailableModelsSection.svelte`, `QuotaTrackerView.svelte`,
`JailbreakView.svelte`, `ProfileSettingsView.svelte`,
`media/MediaProviderDetail.svelte`, `CliToolsView.svelte`.

**Validation:** `go build ./...` clean after every single-file commit (no
Go source was touched; this slice is `web/` only). Manual review of every
touched file for balanced `<Button>`/`</Button>` tags (verified with
`grep -o "<Button\b"` / `grep -o "</Button>"` counts matching per file),
no duplicate `Button`/`Toggle` imports, and Svelte 5 rune syntax throughout
(no legacy `on:click` / `export let` introduced). `bun` was not available
in this environment, so `svelte-check` / `oxlint` / `bun run build` / the
e2e battery were not run here — deferred to the consolidated end-of-wave
review per the same explicit instruction slice C recorded, and because a
sibling in-flight branch (`feat/ui-reform-B-primitives`) is landing the
`Select`/`Combobox` primitives referenced in AGENTS.md §6.I.3, which this
slice deliberately did not touch.
