### Added

- Dashboard UI for the per-API-key combo and connection allowlists
  (`GET/PUT /api/keys/{id}/combos`, `GET/PUT /api/keys/{id}/connections`),
  which already shipped and were tested backend-only (fase1-rbac). The policy
  modal (`web/src/components/keys/ApiKeyPolicyModal.svelte`) gains two new
  sections, "Combo access" and "Connection access", built exactly like the
  existing "Model access" section they sit next to: a picker-first button, a
  removable-chip list, Reload, and an empty list reads as "no restriction —
  allow everything". Both lists are fetched on modal open
  (`hasLoadedCombos`/`hasLoadedConnections`, mirroring `hasLoadedModels`) and
  the save path refuses to write until both have actually loaded, so a failed
  read can never silently erase a real restriction.
- `web/src/components/combos/ComboPickerModal.svelte`: a scoped-down sibling
  of `ModelPickerModal` that lists the gateway's existing combos by exact
  name (no provider grouping, no live catalogue, no caps — a combo allowlist
  entry is just a stored name).
- `web/src/components/connections/ConnectionPickerModal.svelte`: a sibling
  picker that lists connections grouped by provider, because a connection
  allowlist entry is one specific account rather than a whole provider — the
  chip list on the modal also groups by provider ("Claude: acc-1, acc-2") so
  this distinction is visible, not just enforced.
- `api.getApiKeyCombos`/`api.setApiKeyCombos` and
  `api.getApiKeyConnections`/`api.setApiKeyConnections` in
  `web/src/api/endpoints/keys.ts`, matching the existing
  `getApiKeyModels`/`setApiKeyModels` signature and wire shape
  (`{id, combos: string[]}` / `{id, connections: string[]}`, PUT accepting
  the same shape). New `ApiKeyCombosResponse`/`ApiKeyConnectionsResponse`
  types in `web/src/api/types.ts`.

No backend change: the routes, handlers, and repo methods
(`internal/handlers/dashboard/apikeys_combos.go`,
`apikeys_connections.go`) already existed and already had passing tests.

### Validation limitation

This environment has no `bun`/`npm install` toolchain available for the
frontend (`svelte-check`, `vite build`, `bun run build` could not be run).
Verified instead by: reading the full diff for Svelte 5 rune compliance
(`$state`/`$derived`/`$derived.by`/`$effect`/`$props`, no legacy `export let`
or `on:click`), manually balancing every `{#if}/{:else}/{/if}` and
`{#each}/{:else}/{/each}` block, and confirming every relative import in the
new/changed files resolves to a real file on disk. `go build ./...` and
`go vet ./...` pass (unrelated to this change, but confirm nothing on the Go
side regressed). The existing combo/connection allowlist handler tests
(`TestApiKeyCombosRouteRoundTrip`, `TestApiKeyConnectionsRouteRoundTrip`, and
their "unknown key" siblings) still pass. A follow-up with the frontend
toolchain available should run `make vet-svelte` and the manual UI check
before this reaches users.

Refs fase8-frontend-rbac
