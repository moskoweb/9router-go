### Connections: declare a weekly quota reset day, and sort the connection list for triage

- The Edit Connection modal (`EditConnectionModal.svelte`, shared by the
  Providers tab and the Quota Tracker) now has a "Weekly quota reset day (7-day
  window)" selector — Sunday..Saturday plus "Not declared" (null). It saves
  `resetWeekday` in the PUT body only when the value changed, same pattern as
  the existing `priority`/`ignoreRateLimit` fields. The backend contract
  (`internal/handlers/dashboard/connections.go` `HandleUpdateConnection`,
  `resetWeekday` int 0-6 or `null`) and persistence
  (`internal/models.ProviderConnection.ResetWeekday`,
  `internal/db/connections.go`) already existed; this PR is frontend-only.
- `ProviderConnection` (`web/src/api/types.ts`) gained `resetWeekday?: number |
  null`. `normalizeConnection` already spreads `...c` so no change was needed
  there to pass the field through.
- The provider detail connection list (`ProviderDetailView.svelte`) gained an
  "Ordenar por" dropdown: Priority (default), 5h quota closest/furthest from
  empty, 7-day quota closest/furthest from empty. Selecting a quota axis
  re-queries `GET /api/providers/client?provider=<id>&sort=fiveHour:asc|desc|
  sevenDay:asc|desc` (existing backend endpoint,
  `internal/handlers/dashboard/connections.go` `HandleGetProvidersClient` /
  `parseQuotaSortMode`) and reorders the already-loaded connection rows to
  match the server's resolved id order; it does not introduce a second data
  source for connection data, only an ordering.
- The reorder (up/down priority) chevrons are disabled while a quota sort is
  active, with a tooltip telling the operator to switch back to Priority to
  reorder — swapping priority by list index would be meaningless once the
  visible order no longer reflects stored priority.
- **Honesty requirement from the task, and the exact wording used in the UI**:
  this sort is a manual visualization/triage aid for the operator. It does
  **not** change which account real requests are routed to — that is decided
  by whatever rotation strategy is configured for the provider in Settings (a
  separate, backend-only concern). The dropdown carries a `title` tooltip with
  this caveat, and a `<p>` note appears under it whenever a non-default sort is
  selected, in Portuguese (matching the rest of the operator-facing copy in
  this view):
  > "Visualização manual para triagem do operador. Não garante que o
  > roteamento automático de requisições reais segue esta mesma ordem — isso
  > depende da estratégia de rotação configurada para este provider em
  > Settings."

#### Scope notes

- No new npm/Go dependency. Reused the project's own `<select>` pattern (same
  as the existing Account status filter in `QuotaTrackerView.svelte`) rather
  than introducing a new dropdown primitive; `web/src/lib/ui/CountedSelect.svelte`
  and `Menu.svelte` were reviewed but didn't fit a plain single-axis `<select>`
  better than the existing inline pattern already used elsewhere in this same
  file and in the Quota Tracker.
- Did **not** touch provider rotation strategy settings. A parallel phase
  (`fase6-real-rotation`, per the task brief) is adding real
  `expiry-urgency`/`session-urgency` rotation strategies; at the time of this
  change those strings were not present anywhere in the backend
  (`grep -rn "expiry-urgency|session-urgency" internal/ web/src/` had zero
  hits), so there was nothing to wire into a strategy dropdown yet. No
  placeholder or speculative option was added for them.
- **Validation limitation**: this environment has no `bun`/Node toolchain, so
  `bun run build`, `oxlint`, `svelte-check`/`make vet-svelte`, and the e2e
  suite in `web/e2e/` could not be run. The two changed `.svelte` files were
  reviewed manually for: Svelte 5 runes only (`$state`/`$derived`/`$derived.by`/
  `$effect`/`$props`, no `export let`, no `on:click` legacy handlers, no
  `<slot>`), balanced braces/parens/brackets (verified programmatically), and
  valid TypeScript in `<script lang="ts">` blocks by inspection. `go build
  ./...` and `go vet ./...` both pass (backend untouched by this PR, but the
  task asked to confirm the build stays green). §6.E (`svelte-check` ratchet)
  and §6.H (live e2e gate for user-visible copy changes) are both **unverified
  gaps** that must run in CI or by a maintainer with Bun before merge.
