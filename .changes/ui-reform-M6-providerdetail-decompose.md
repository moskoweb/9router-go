### Changed

- Decomposed `web/src/components/connections/ProviderDetailView.svelte` — the largest file in the frontend, previously flagged in `AGENTS.md` §6.I.4 as a file-size violation — by extracting six focused, props/callback-driven subcomponents, building on the three already extracted by earlier waves (`ProviderNotices.svelte`, `ProviderHeader.svelte`, `AvailableModelsSection.svelte`):
  - `CompatibleNodeDetailsCard.svelte` (87 lines) — the custom-node endpoint/capacity card with Add API Key / Export / Share / Edit / Delete.
  - `NoAuthProxyCard.svelte` (110 lines) — the no-auth "Free Provider" proxy-pool/rotation-strategy card.
  - `ConnectionRow.svelte` (491 lines) — one row of the Connections list (reorder chevrons, name/badges, proxy dropdown, row action menu).
  - `ConnectionsCard.svelte` (506 lines) — the whole Connections card: toolbar, one-by-one summary, display-sort control, select-all/email-privacy row, Active/Error/Banned tabs, the connection list (rendering `ConnectionRow` per entry), and the bottom Add-button row.
  - `OAuthConnectModal.svelte` (411 lines) — the "Connect {provider}" modal: Kiro's method picker and per-method forms, plus the generic device-code/OAuth-popup/manual-callback flow and provider-specific extra fields (autoclaw captcha host, cursor auto-import, gitlab PAT, iflow cookie).
  - `ApplyProxyModal.svelte` (115 lines) — the bulk Apply Proxy modal (rotate / unbind-all / filter-and-pick-one-pool).

  `ProviderDetailView.svelte` goes from 5307 to 4263 lines (−1044 lines, 20%). Pure refactor: every extracted component receives its data and callbacks as props (`$props()` / `onX` callbacks, matching the established pattern), with no CSS, copy, or business-logic change. Validated with `svelte-check` (0 errors, matching the pinned baseline), `oxlint` (0/0), `bun test` (1167/1167 pass, unchanged), and the full live-browser e2e suite (134 pass / 23 fail / 5 errors — identical to the pre-existing baseline; the 23 failures are documented and unrelated to this file).
