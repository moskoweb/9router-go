### Weekly quota reset day: declare, prioritize, and sort by it

- **New `resetWeekday` column on `providerConnections`** (SQLite and
  PostgreSQL, additive via `goOnlyColumns`/`postgresAdditiveColumns`): an
  operator-declared day of the week (0=Sunday..6=Saturday, matching Go's
  `time.Weekday`) a connection's 7-day quota window resets on. NULL means
  "unknown," a distinct state from "resets Sunday." `models.ProviderConnection.ResetWeekday`
  exposes it as `*int`; `Repo.SetConnectionResetWeekday` validates 0-6 or nil.
  The existing generic `PUT /api/connections/{id}` handler now accepts
  `resetWeekday` in its payload — no new endpoint, since a general-purpose
  connection update already existed.

- **Expiry-first routing fallback** (`internal/handlers/chat/expiry_first.go`):
  `EstimateWeeklyReset(weekday, now)` estimates the next occurrence of a
  declared weekday (noon UTC anchor — the real reset hour is unknown, only
  the day is declared, and noon gives "today" a genuine two-way split rather
  than almost always rolling to next week). The quota-window builder
  (`ParseConnectionQuotaWindows`, factored out of
  `resolveProviderTokenmaxxingQuotas` so the dashboard sort below can reuse
  it) fills a weekly window's `ResetAt` from this estimate **only** when the
  provider's API reported none. A real `resets_at` from the API is never
  overwritten.

- **Auto-ping scheduler priority** (`internal/schedule/scheduler.go`): when
  more than one connection of the same provider is due in the same `Tick`,
  connections whose estimated weekly reset is ≤48h away are now visited
  first, via `dueConnectionsByUrgency` — a deterministic sort of
  `cfg.Schedules`' keys, replacing Go's unordered map iteration. **Design
  decision**: this scheduler fires one independent ping per connection with
  no shared budget to ration (unlike a worker pool), so there is no
  meaningful "mutual exclusion between accounts" to build — every due
  connection is still pinged in the same tick regardless of order. What
  ordering buys is that a mid-loop abort (context cancellation, a future
  per-tick cap) drops the least urgent connections first instead of
  whichever ones a map iteration visited last. `Config` gained
  `ResetWeekdays map[string]*int`, populated via
  `ConfigSourceWithResetWeekdays` decorating the settings-backed
  `ConfigSource` with one batched `Repo.ResetWeekdaysForProvider` query per
  provider per tick (not one query per connection).

- **Dashboard manual sort** (`internal/handlers/dashboard/connections.go`):
  `GET /api/providers/client` (the existing paginated connections listing —
  no new endpoint) now accepts `?sort=fiveHour:asc|desc` and
  `?sort=sevenDay:asc|desc`, alongside the existing `priority`/`provider`
  sort. Reuses `chat.ParseConnectionQuotaWindows` and
  `chat.QuotaWindowFraction` so "closest to running out" matches exactly
  what expiry-first routing would prioritize. Connections with no window of
  the requested kind always sort last, regardless of direction.

**Tests**: `internal/handlers/chat/estimate_weekly_reset_test.go` (every
weekday, noon-cutoff boundary, year rollover), `internal/db/connections_reset_weekday_test.go`
(0/6/nil round-trip, out-of-range rejected without mutating the stored
value), `internal/handlers/chat/expiry_first_reset_weekday_test.go` (fallback
fires only when `ResetAt` is absent, never overwrites a real one, session
windows excluded), `internal/schedule/scheduler_urgency_order_test.go`
(urgency ordering, due-before-not-due invariant, end-to-end `Tick` ping
order), `internal/handlers/dashboard/providers_client_quota_sort_test.go`
(asc/desc for both criteria, unmatched connections sort last).
