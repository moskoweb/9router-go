### UI reform — QuotaTrackerView / quota/* / ProxyPoolsView consistency pass (slice L4)

Follow-up to the `.planning/UI-AUDIT-REPORT.md` findings for
`QuotaTrackerView.svelte` + `quota/*` and `ProxyPoolsView.svelte`. Every raw
`<button>` and `<Button>`/size inconsistency in scope was inspected
individually; some were migrated, some were documented as deliberate
divergences with a comment explaining why the primitive does not fit. No
primitive forced where it does not belong.

**`ProxyPoolsView.svelte`**

1. **Manual "Deploy Relay" dropdown (`#815`) migrated to `Menu`/`MenuItem`.**
   It duplicated `Menu.svelte`'s own outside-click/Escape/viewport-clamping
   logic by hand (`showRelayMenu` state, `relayMenuRef`, a `$effect` with a
   `mousedown` listener) right next to the "Proxy pool actions" `Menu` that
   already used the primitive correctly. The per-item brand-colored glyphs
   (orange/blue/green/teal) were dropped rather than reinvented — no other
   `Menu` call site in the dashboard (`CacheAnalyticsView`, `EndpointView`)
   colors its item icons either, and `MenuItem`'s icon tone is fixed to
   muted/pressed/danger. `bg-white`/`dark:bg-zinc-900`/`shadow-xl` went away
   with the manual markup, closing the `shadow-xl` and off-palette-surface
   findings for this file in the same change. The now-unused `showRelayMenu`
   state, `relayMenuRef`, and the outside-click `$effect` were removed.
2. **8 `size="sm"` vs. 18 unset-`size` (`md`) `Button`s — documented, not
   forced uniform.** Confirmed the split is deliberate: every `sm` button is
   this view's own dense list control surface (filter row, bulk-selection
   bar, per-row actions, matching the row's `IconButton size="sm"` controls
   beside them); every unset-`size` button is a modal footer's page-level
   Save/Cancel/Deploy pair (the four relay-deploy modals plus the
   create/confirm dialogs), which is the same `md`-default register
   `TopBar.svelte`'s own modal footers already use via
   `{#snippet footer()}`. Added a comment above the list-control block
   naming the split so a future edit does not "fix" it into one size.
3. No remaining `shadow-xl` in this file (the one instance was removed with
   item 1).

**`QuotaTrackerView.svelte`**

4. **10 raw `<button>` elements — each inspected, each left with a one-line
   rationale comment** rather than forced through `Button`/`IconButton`
   (the audit's "17 raw buttons" count a pre-`ui-reform-H` grep; by this
   branch's base commit, `IconButton`/`Button` migrations in prior slices had
   already reduced this to 10 — see `git log` for `QuotaTrackerView.svelte`):
   - Provider-filter trigger + "All providers" + per-provider menu rows (3):
     render the provider's own `<img>` icon, which neither `Button` nor
     `MenuItem`'s `icon` prop (Material Symbols glyph name only) can carry.
   - Provider-group disclosure header (1): full-width, left-aligned
     chevron+icon+label+count-badge row, the same shape `Sidebar.svelte`'s
     own group-toggle header already uses (also a raw `<button>` there), not
     `Button`'s centered icon+label+iconRight layout.
   - Antigravity ambiguous-plan-tier tooltip trigger (1): a pill-styled
     disclosure, not a `Button`/`Badge` shape — see item 6 below for the
     color itself.
   - ARN copy chip (1): displays the value it copies (truncated monospace),
     which neither `Button`'s label+icon layout nor `IconButton`'s icon-only
     square accommodates.
   - Reset-credit / GLM-reset-card / MiniMax-check-in badge-buttons (3):
     carry a dynamic count or outcome label plus a conditional two-tone
     background (available vs. none), which has no match in `Button`'s fixed
     variant set; stay as `IconButton`-adjacent custom buttons.
   - Hidden-quota restore chip (1): its own label is the quota row's
     open-ended name, not a caption known at the call site.
5. **3 controls with `h-11 sm:h-8` (own invented height scale) —
   realigned onto `Button`'s documented `sm` mobile-tap-target scale
   (`h-10 sm:h-7`)**, not kept as a bespoke value: the provider-filter
   trigger (`#1187`) and the three reset-credit/GLM/MiniMax badge-buttons
   (`#1546`, `#1564`, `#1587`) all sit in rows where every sibling control is
   already `size="sm"` (the row's `IconButton`s), so there was no genuine
   distinct-density reason for the taller scale — it read as drift, not
   intent, and is now flush with its row.
6. **`violet` plan-tier badge (2 class strings, 7 raw `violet-*` token
   occurrences) — kept, with the mapping documented.** It names a
   subscription plan tier (Pro/Team/Enterprise/…), a category label, not a
   status; `Badge.svelte`'s tone palette (success/warning/danger/info) is
   reserved for state (active/degraded/failed), so reusing one of those
   would misrepresent a tier as a status. Left as the dashboard's one
   decorative "plan tier" color rather than promoted into `Badge`'s tone set,
   since no second call site needs a sixth tone yet.
7. **4×`size="sm"` / 6×`size="md"` `Button`s — documented, not forced
   uniform.** Same split as `ProxyPoolsView.svelte` item 2: the pagination
   footer's `sm` buttons sit beside the page-size `Select` and `IconButton`s
   in the same dense row; the reset-credit/GLM-reset-card modal footers stay
   at `md` because a modal's Save/Redeem/Close is the dialog's page-level
   action. The one `size="sm"` *inside* a modal (the per-credit "Redeem" row
   button) is commented separately — it is a per-row list action inside a
   scrollable list, the same register as the pagination row, not the
   dialog's own footer verb.

**`quota/QuotaTable.svelte`**

8. **24 raw Tailwind color occurrences → semantic tokens.** `bg-gray-400
   dark:bg-gray-600` → `bg-surface-3` (unknown-quota neutral fill, no
   `dark:` variant needed — `surface-3` already resolves per theme via CSS
   vars), `text-green-*`/`bg-green-*` → `text-success`/`bg-success`,
   `text-yellow-*`/`bg-yellow-*` → `text-warning`/`bg-warning`,
   `text-red-*`/`bg-red-*` → `text-danger`/`bg-danger`,
   `text-blue-*`/`bg-blue-*` (credit-balance rows) → `text-info`/`bg-info`.
   Mapping follows the same three/four-state semantics `Badge.svelte`'s
   `tone` prop already encodes elsewhere (success/warning/danger neutral,
   info for a non-quota numeric value) — documented with a comment above
   `colorClassesFor`.

**Validation** (Docker bun/alpine toolchain — no bun/Playwright in the host
shell; Go build from the host toolchain):
`go build ./...` clean. `svelte-check --tsconfig tsconfig.app.json`: 0
errors / 67 warnings (identical to the `web/scripts/svelte-check-baseline.json`
`totalErrors: 0` baseline). `oxlint --deny-warnings`: 0 warnings / 0 errors.
`bun test src scripts`: 1167 pass / 0 fail (same count as the pre-existing
baseline — no tests added or removed). Real binary built
(`CGO_ENABLED=0 go build -o 9router-go ./cmd/9router-go/`) and the e2e
suites touching these views run against it in a real headless Chromium
(Playwright 1.64.0, Alpine container with the glibc-targeted Chromium build
plus its runtime libs — `glib nss nspr dbus-libs expat libxcomposite
libxdamage libxrandr mesa-gbm libxkbcommon alsa-lib pango cairo cups-libs
at-spi2-core eudev-libs libxfixes libatk-1.0 libatk-bridge-2.0 gcompat
fontconfig ttf-freefont`, plus `fc-cache -f` — the Skia font manager raised a
fatal `Not implemented` without fontconfig+fonts present):
- `e2e/unifiedControls.test.ts` (10/10 pass) — includes the "proxy pool add
  dialog" suite and the "Proxy pool actions" menu it drives via
  `pickProxyAction`, exercising the exact dropdown migrated in item 1.
- `e2e/antigravityPlanBadge.test.ts`, `e2e/antigravityQuotaCard.test.ts`,
  `e2e/planBadge.test.ts`, `e2e/autoPingSchedule.test.ts` (16/16 pass) —
  `antigravityPlanBadge.test.ts` directly asserts the violet plan-tier badge
  text/explanation this change left unchanged (item 6).

**Files**: `web/src/components/ProxyPoolsView.svelte`,
`web/src/components/QuotaTrackerView.svelte`,
`web/src/components/quota/QuotaTable.svelte`.
