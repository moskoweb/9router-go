### UI reform L6 — misc manually-styled inputs/selects migrated to primitives

Part of the ongoing `web/src/lib/ui/` primitive-adoption sweep (`AGENTS.md`
§6.I). Migrated every hand-rolled text input, search field and
Card/Button/SegmentedControl reimplementation found in this batch's file
list to the shared primitives, so each control's height/radius/padding comes
from one source instead of being repeated ad hoc per view.

- **`web/src/lib/ui/Input.svelte`**: extended with `list`, `minlength`,
  `maxlength`, `step`, `inputmode`, `ariaLabel` and `onkeydown` passthrough
  props, needed by the migrations below (datalist-backed model/pattern
  fields, password `minlength`, numeric rate-limit fields, Enter-to-search).

- **`PlaygroundView.svelte`** (1 Input, 1 Card): Model field (`<input
  list=...>`) → `Input size="sm"`, matching the `Combobox size="sm"` API-key
  picker beside it; conversation log (`rounded-[14px]` div) → `Card
  padding="sm"`. Reply-view toggle was already `SegmentedControl`.
- **`KeywordRules.svelte`** (1 Input, 1 Button): draft keyword `<input>` →
  `Input`; raw "Add" `<button>` → `Button variant="outline"`.
- **`LoginView.svelte`** (4 Inputs): setup/confirm/must-change/login password
  fields → `Input type="password"`; full-page loading spinner
  (`border-b-2 animate-spin`) → the same `material-symbols-outlined
  animate-spin progress_activity` glyph `Button`'s `loading` state uses, for
  one visual "spinner" across the app. Dropped the dead `data-login-focus`
  attribute (not read by any selector).
- **`SkillsView.svelte`** (3 Cards, 1 Input, 2 Buttons): the 3 top-level
  panels (prompt banner, GitHub search, "More on GitHub") → `Card
  padding="sm"`; GitHub search field → `Input size="sm" icon="search"`;
  "Search" button → `Button variant="primary" size="sm"`; copy-prompt button
  → `Button`.
- **`ConsoleLogStream.svelte`** (1 Input, 1 IconButton): search-lines
  `<input type="search">` + custom icon span → `Input size="sm"
  icon="search"`; hand-rolled clear (×) button → `IconButton icon="close"`.
- **`cli-tools/CliToolConfigForm.svelte`** (9 Inputs): base URL, custom API
  key (×2), primary/sonnet/opus/haiku model fields, custom compact-window
  number → `Input size="sm"`.
- **`cli-tools/HermesToolCard.svelte`** (3 Inputs): endpoint, default model,
  per-role model override → `Input size="sm"`.
- **`cli-tools/PiModelsEditor.svelte`**: no manually-styled inputs found;
  `Combobox`/`Select` already carry explicit `size="sm"`. No changes.
- **`keys/ApiKeysTable.svelte`** (1 Input): keys/tokens search field →
  `Input size="sm" icon="search"`, matching the `Select size="sm"` sort
  picker beside it.
- **`keys/ApiKeyPolicyModal.svelte`** (13 Inputs): key name; 5 rate-limit
  numbers (rpm/tpm/rph/rpd/concurrency); lifetime token quota; queue
  timeout; cost/token period budgets; alert %; context limit; expiry
  `datetime-local`; model-allowlist pattern draft — all → `Input size="sm"`.
- **`media/MediaWebView.svelte`** (2 Inputs): Create Combo name, Manage Combo
  name → `Input` (using its built-in `label` prop).
- **`plans/PlansView.svelte`** (10 Inputs, 3 Cards): plan name, description,
  5 rate limits, budget USD, token budget, alert % → `Input`; empty state /
  plans table wrapper / editor form wrapper (`rounded-[14px]` divs) →
  `Card`.
- **`settings/ModelHealthPanel.svelte`** (2 Inputs): check-interval minutes,
  disable-after threshold number fields → `Input size="sm"`, matching the
  `Select size="sm"` scope picker in the same grid.
- **`analytics/RequestDetailsTab.svelte`** (1 Input): request-filter search
  field → `Input size="sm" icon="search"`.

Verified with `go build ./...`, `make vet-svelte` (svelte-check ratchet: 0
unresolved identifiers, 0 errors against a 0-error baseline), `bunx oxlint
--deny-warnings` (0/0), `bun test src scripts` (1167 pass / 0 fail, same
count as before this change), and the e2e suites touching these files
(`playground.test.ts`, `playgroundMarkdown.test.ts`, `skillsSearch.test.ts`,
`cliToolsPi.test.ts`) against a real built binary — all green. `bulkKeys.test.ts`
and `logoutNoLogin.test.ts` fail identically on the unmodified base commit
(confirmed in a throwaway worktree), so they are pre-existing environment
flakiness unrelated to this change.
