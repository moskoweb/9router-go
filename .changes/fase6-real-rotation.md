### Real quota-urgency account rotation (fase6-real-rotation)

- Added two new real `RotateStrategy` values consumed by
  `ChatHandler.applyConnectionStrategy` (`internal/handlers/chat/connections.go`):
  `"expiry-urgency"` (orders candidate connections of the same provider by
  closeness to losing their 7-day/weekly quota at its next reset) and
  `"session-urgency"` (same idea, scoped to the 5-hour session window). Unlike
  the pre-existing `?sort=fiveHour|sevenDay` parameter on
  `GET /api/providers/client` (display-only) and the expiry-first COMBO
  strategy (`internal/handlers/chat/expiry_first.go`, which only reorders a
  combo's model fallback chain), these two strategies change which connection
  is actually dialed for an ordinary, non-combo chat/completion request —
  the real dispatch path, via `getBestConnectionWithContext`.
- New file `internal/handlers/chat/connection_urgency.go`:
  `orderConnectionsByQuotaUrgency` reuses the existing
  `ScoreExpiryFirstQuotas`/`ParseConnectionQuotaWindows`/`QuotaWindowFraction`
  scoring primitives from `expiry_first.go` — no parallel quota-parsing logic
  was written. A connection with no readable window of the requested kind
  ranks neutral (never first, never last outright); an exhausted window
  always ranks last. Same rank mapping as `OrderByExpiryFirstScores`, adapted
  from ranking model names to ranking `*models.ProviderConnection`.
- No schema change: both strings are accepted by the existing free-text
  `rotateStrategy` field already read by `connRotationStrategy`
  (`internal/db/settings.go` / `internal/db/settings_parse_maps.go`). An
  operator sets it the same way `round-robin`/`random`/`least-busy` are set
  today, via `Repo.SetProviderStrategy(provider, db.ProviderStrategy{RotateStrategy: "expiry-urgency"})`
  or the `providerStrategies.<provider>.rotateStrategy` settings key.
- Design decision, documented at `isAffinityEligibleStrategy`
  (`internal/handlers/chat/session_affinity.go`): the two urgency strategies
  are deliberately NOT session-affinity-eligible. Session affinity exists to
  keep a multi-turn conversation glued to one account for prompt-cache
  warmth; the urgency strategies exist to re-evaluate, on every opportunity,
  which account is closest to wasting quota at its reset. Pinning a session
  to "whichever account was most urgent when the session started" would
  defeat the whole point the moment a sibling account becomes more urgent
  mid-conversation. They fall into the same default (non-eligible) bucket as
  `random`.
- Integration test `internal/integration/expiry_urgency_rotation_test.go`
  (`TestExpiryUrgencyRotation_DispatchesToTheMostUrgentAccountFirst`,
  `TestSessionUrgencyRotation_DispatchesToTheMostUrgentAccountFirst`): boots
  the real router, seeds two deepseek connections behind two independent fake
  upstreams with different `data.quotas` payloads, sets the provider's
  rotation strategy via `Repo.SetProviderStrategy`, fires one ordinary
  (non-combo) `/v1/chat/completions` request, and asserts via
  `upstream.Count()` that only the more-urgent account's fake upstream
  received the request. Verified to fail against the pre-change code (both
  strategies falling through to the `default` DB-priority-order case) before
  the fix, and pass after.
