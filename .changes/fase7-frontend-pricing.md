### feat(dashboard): add the Pricing editor view for GET/PATCH/DELETE /api/pricing

The backend pricing editor (`internal/handlers/dashboard/pricing.go`) shipped
complete and tested, but the dashboard had no screen for it — an operator
could only read/correct per-model rates with curl or another HTTP client.
This adds the Svelte 5 screen.

#### New component (`web/src/components/PricingView.svelte`)

- Fetches `GET /api/pricing` on mount and groups the flat
  `{provider: {model: rate}}` response into collapsible provider sections —
  the catalog returned by this deployment's `providerPricing` table spans
  multiple providers and 100+ models combined, so a flat unindexed list would
  be unscannable.
- Each model row shows input/output/cached per-1M rates and an edit button
  that opens `lib/ui/Modal.svelte` with `input`/`output`/`cached`
  `lib/ui/Input.svelte` number fields. `reasoning`/`cache_creation` are
  intentionally left out of the form: the handler accepts them on PATCH for
  wire compatibility but does not persist them yet (no `pricing_overrides`
  column — see `pricingRateFields` in `pricing.go`), so exposing editable
  fields that silently do not save would mislead the operator.
- Save does `PATCH /api/pricing` with only that provider+model's partial
  override and swaps the catalog with the response in place (no extra GET).
- A per-row "Reset to default" button (shown once a row is `custom`) calls
  `DELETE /api/pricing?provider=&model=` via `ConfirmModal`'s confirmation
  only for the destructive all-reset case; a single-row reset is one click
  since reverting one rate back to the shipped default is not destructive
  enough to warrant a second confirmation, unlike the global reset below.
- A global "Reset All to Default" button requires `ConfirmModal` confirmation
  (`DELETE /api/pricing` with no query params) because it discards every
  operator override in one irreversible action.
- A search box filters by provider id or model id; providers auto-expand
  while a search is active so a match is never hidden inside a collapsed
  section.

#### `custom` vs `default` badge: a session-local heuristic, documented as such

`GET /api/pricing` answers only the merged result — no field says whether a
given rate came from the static table or a stored override
(`toPricingRate` in `pricing.go` does not carry that bit). The view cannot
see `db.GetPricingOverrides()`'s existence check directly, so the `custom`
badge only tracks rows this browser session itself wrote a PATCH to; a page
reload, or an override set from curl or a previous session, reads back as
`default`. Marked with a `ponytail:` comment in the component proposing the
real fix (a `customized: bool` field on the wire shape) if the false
negative ever matters in practice.

#### New API client endpoints (`web/src/api/endpoints/pricing.ts`)

`getPricing()`, `patchPricing(provider, model, override)`,
`deletePricingOverride(provider, model)`, `resetProviderPricing(provider)`,
`resetAllPricingOverrides()`. New wire types `PricingRate`,
`PricingCatalog`, `PricingOverridePayload` added to `web/src/api/types.ts`.

#### Routing and navigation

- New `ActiveTab` value `'pricing'`, route `/dashboard/pricing`
  (`web/src/lib/router.ts`: `TAB_ROUTES`, `ROUTE_TO_TAB`, and the substring
  fallback in `pathToTab`).
- New sidebar entry "Pricing" (icon `payments`) in the "Advanced Features"
  group of `web/src/lib/nav.ts`, next to Security/Persona/Plans — it is an
  operator-facing correction surface in the same register as those, not a
  provider-connection or usage-analytics page.
- `App.svelte`: imports `PricingView`, adds its `pageMeta` title/description,
  and renders it for `activeTab === 'pricing'`.

#### Validation limitation (no `bun` in this environment)

This environment has no `bun`, so `svelte-check`/`vite build`/the
`svelte-check` ratchet (AGENTS.md §6.E) could not be run, and the client
weight/first-paint budgets (§6.F/§6.G) could not be measured. Verification
done instead:

- Manual brace-count review of every edited/created `.svelte`/`.ts` file:
  `{#if}`/`{/if}`, `{#each}`/`{/each}`, and component open/close tag counts
  all balance (verified with a small Python tag-counter, cross-checked by
  eye for the two `<ConfirmModal ... />` self-closing cases the naive regex
  mis-flagged on first pass).
- Confirmed no legacy Svelte 3/4 syntax (`export let`, `on:click`, `<slot>`)
  in the new component.
- Confirmed every `../lib/ui/X.svelte` import resolves to an existing file
  (`find web/src/lib/ui -iname 'X.svelte'`).
- `go build ./...` and `go vet ./...` pass (web/dist stubbed per the AGENTS.md
  lint recipe, since no frontend build exists in this environment).
- `go test ./internal/handlers/dashboard/... ./internal/pricing/... ./internal/db/...`
  passes unchanged (no Go files were touched; this confirms the environment
  itself is healthy, not a regression check for this PR).

A real `cd web && bun run build && make vet-svelte && bun run e2e` pass is
still required before merge, per AGENTS.md §6.E/§6.H, in an environment with
`bun` available.
