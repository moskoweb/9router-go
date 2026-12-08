### UI reform — EndpointView.svelte consistency fixes (slice K3)

Fixes every finding the UI consistency audit (`.planning/UI-AUDIT-REPORT.md`,
"EndpointView.svelte" section) recorded against this one file.

**14 raw `<button>` tags migrated** to the shared primitives:

- 2 hand-rolled tab bars, each reimplementing the same pill pattern from raw
  `<button>` siblings, replaced with `SegmentedControl.svelte`:
  - Create API Key modal's Single/Bulk switch.
  - Tunnel Settings modal's Global/Cloudflare/Tailscale switch — this one also
    dropped a manual `role="tablist"`/`role="tab"`/`aria-selected` wiring in
    favor of `SegmentedControl`'s `role="radiogroup"`/`role="radio"` (built on
    bits-ui's `RadioGroup`), and dropped the per-tab icon (Settings/CloudUpload/
    Shield) since `SegmentedControl`'s options are label-only, matching every
    other call site in the codebase.
- 10 icon-only buttons (copy URL/key/origin, show/hide token or auth key,
  reset mapping service to default) migrated to `IconButton.svelte`, each with
  a required accessible `label`.
- 2 text buttons ("Enable" inline-link style) migrated to `Button.svelte`
  (`variant="ghost"`, `!h-auto !p-0` to keep the inline-link visual).

**3 `<Select>` instances given an explicit `size="md"`** (Issue-with preset,
Connection Method, Authentication) — the view already mixes `Button size="sm"`
and `size="md"` across its forms, and `md` is what the Select sat beside in
each case.

**3 manually-styled text inputs migrated to `Input.svelte`** (Key Name, Token
budget, Context limit in the Create API Key form) — the same form already used
the `Select` primitive for its preset picker, so the raw `<input>` fields were
the one inconsistency left in that dialog.

**Tailscale brand color (indigo) kept, documented, de-force-bracketed**: the
two `<Button variant="primary">` instances in the Tailscale auth flow
("Open login page", "Connect Tailscale") used
`class="!bg-indigo-600 hover:!bg-indigo-700"`. Verified against the built
`dist/assets/*.css` that Tailwind v4 emits `.bg-indigo-600{...}` after
`.bg-brand-500{...}` (same CSS specificity, later in source order wins), so
the `!important` force-brackets were unnecessary — dropped to a plain
`class="bg-indigo-600 hover:bg-indigo-700"`. This is a deliberate exception,
not drift: indigo is Tailscale's own brand color, used only inside the
Tailscale tab/section of this view, the same way a "Sign in with Google"
button keeps Google's colors. Documented inline (code comments at every
indigo use site) and in `web/DESIGN-SYSTEM.md` under a new "Documented
exceptions to the brand palette" section, so a future audit does not flag it
as an accidental departure from `brand-500` again.

**Fixed an e2e test broken by the SegmentedControl migration**:
`web/e2e/bulkKeys.test.ts`'s `openBulkTab()` helper looked up the Bulk tab by
`getByRole('button', { name: 'Bulk' })`; it is now a `role="radio"` (bits-ui
`RadioGroup`), matching the same fix already applied to the Proxy Pools and
Playground Single/Bulk migrations in prior `ui-reform-*` slices
(`unifiedControls.test.ts`).

**Verified, out of scope**: `bulkKeys.test.ts`'s `bulkSubmit()` helper
(`getByRole('button', { name: 'Create keys' })`) times out independently of
this change — reproduced identically against unmodified `main`. Root cause:
an earlier migration (`9a38b5f3`, "migrate 20 buttons to Button.svelte")
replaced the button's `aria-label="Create keys"` with `title="Create keys"`;
since the button carries visible text ("Create N"), its accessible name now
resolves to that text rather than the title, and the test's locator never
matches. Confirmed via a manual Playwright script that both `SegmentedControl`
migrations in this file (Create Key modal, Tunnel Settings modal) render and
switch tabs correctly, with correct `aria-checked` state. Left unfixed:
outside the 4 findings assigned to this file, and the pre-existing bug
predates this change.

**Verification**: `go build ./...` clean. `svelte-check --tsconfig
tsconfig.app.json`: 0 errors (baseline 0, pinned by the ratchet). `oxlint
--deny-warnings`: 0 warnings, 0 errors. `bun test src scripts`: 1167 pass, 0
fail (same count as before this change). Manual Playwright verification
against a built `9router-go` binary for both migrated `SegmentedControl`
instances (tab switching, `aria-checked`, nested form visibility).
