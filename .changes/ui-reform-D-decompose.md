### Changed

- Decomposed `web/src/components/connections/ProviderDetailView.svelte` from 6267 to 5528 lines by extracting three presentational/behavioral sections into their own components (no behavior or markup change — pure structural refactor):
  - `ProviderNotices.svelte` (40 lines): the Risk Notice and provider-registry notice banners shown above the Connections card. Stateless, props-only.
  - `ProviderHeader.svelte` (109 lines): back button, provider icon/name/website link, connection count, disabled badge and the provider-wide active/inactive `Toggle`. Stateless, props-only.
  - `AvailableModelsSection.svelte` (998 lines): the entire "Available Models" card, both branches (`isCompatibleNode` upstream `CompatibleModelsSection` layout vs. the registered-provider grid) — search/filter/batch toolbar, FreePi/Freebuff banners, model rows with capability icons, test/copy/disable/delete row actions, live-catalog import, check-all/sync/disable-dead-models bulk actions, suggested-models and disabled-models pill lists. All state stays owned by the parent and is threaded through as props/callbacks (~115 props) to keep the extraction behavior-neutral.
  - Removed one duplicate helper (`copyCompatibleModel`) that was functionally identical to `copyModelId`, now shared through a single `onCopyModelId` callback.

Each extracted component takes all its data as explicit props and reports user actions through callback props — no new `$state` was introduced in the children beyond one local `emailPrivacyValue` subscription inside `AvailableModelsSection` (needed because the store subscription syntax `$emailPrivacy` only works in the owning component's script, so it's re-subscribed locally instead of threading a raw store prop).

**Not done in this pass** (scope cut short per explicit instruction to prioritize landing 2+ working, build-clean sections quickly over the originally-requested 3-4):
- The "Connections" card (~800 lines: connection list, tabs, one-by-one test, proxy dropdown/apply-proxy, reorder, OAuth/device-flow modals trigger wiring) was mapped but not extracted — it carries the largest number of locally-shared `$state` variables (`connTab`, `selectedConnIds`, `activeProxyDropdownId`, `oneByOneStatuses`, etc.) and needs more careful prop-surface design than the time budget allowed.
- The "Compatible Node details" card and the "No-auth / Free Provider proxy" card (~175 lines combined) were mapped but not extracted.
- The giant OAuth/Connect modal inline markup (~340 lines, lines ~5578+) was left in place; it is a strong candidate for a future `ProviderOAuthModal.svelte` extraction but was out of scope for this pass's time budget.

Verification: `go build ./...` clean; `docker run oven/bun:1-alpine … svelte-check` reports 0 errors (baseline: 0), warning count unchanged/improved (95 warnings, same pre-existing set minus the now-merged files). No `web/dist` build was run (lint stub only, per repo convention when no full build exists).

Refs ui-reform-D-decompose (decomposition wave, parallel with button/select primitive migration in sibling `connections/` files per AGENTS.md §6.I).
