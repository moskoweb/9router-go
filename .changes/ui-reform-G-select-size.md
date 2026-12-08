### Fix inconsistent Select/Combobox sizing beside their already-sized siblings (ui-reform fase G)

Part of the UI reform wave (§6.I of `AGENTS.md`). The earlier fase C/E3
native-`<select>` migrations (`.changes/ui-reform-C-selects.md`,
`.changes/ui-reform-E3-selects.md`) landed every instance with its default
`size` (`md`, 36px) because the default looked fine evaluated in isolation —
without checking whether a sibling control on the same row/bar/form already
carried an explicit `size="sm"` (28px). The visible symptom reported: form
fields of visibly different heights sitting side by side in the same
interface.

Audited the ~22 files flagged by the detection script (any `<Select>`/
`<Combobox>` without an explicit `size=` prop) one at a time, reading the
full surrounding context (same row, same filter bar, same compact form) to
decide whether a sibling control was already pinned to `sm`.

**6 real inconsistencies fixed, 6 instances, one commit per file:**

- `web/src/components/connections/EditConnectionModal.svelte` — weekly
  quota reset day `Select`, sibling native inputs/Buttons in this modal are
  all `text-xs`/`size="sm"` (28px) → added `size="sm"`.
- `web/src/components/connections/ShareProviderModal.svelte` — connection
  `Combobox` in the single-scope credential picker, sibling native inputs in
  the same card are `text-xs py-1.5` (28px) → added `size="sm"`.
- `web/src/components/connections/ProvidersOverviewGrid.svelte` — status
  filter `Select`, sitting in the same search bar as a `py-1.5 text-xs`
  search input (28px) → added `size="sm"`.
- `web/src/components/keys/ApiKeyPolicyModal.svelte` — Plan `Combobox` and
  Period `Select`, the entire policy form around them uses `text-xs px-3
  py-2` compact native inputs (28px) → added `size="sm"` to both.
- `web/src/components/analytics/UsageBreakdownTable.svelte` — breakdown
  view `Select`, sitting beside a compact `px-3 py-1` Costs/Tokens segmented
  toggle in the same row → added `size="sm"`.
- `web/src/components/settings/ModelHealthPanel.svelte` — probe-scope
  `Select`, sibling "Check every"/"Disable after" number inputs in the same
  grid are `text-xs py-1.5` (28px) → added `size="sm"`.

**Reviewed and left unchanged (default `md` is already correct — no
sibling at `sm` competes on the same row/form):** `EditCompatibleNodeModal`,
`AddCompatibleNodeModal`, `CustomJsonFields`, `AddCustomModelModal`,
`ProviderDetailView` (both existing Selects already correctly sized — one
solo card field at default, one `sm` beside the Ordenar-por sort control),
`AddConnectionModal`, `KeywordRules`, `ProfileSettingsView` (7 of its 11
Selects are solo vertical form fields with no competing sibling; the other
4 already carry `size="sm"` in the one genuinely compact grid), `PlansView`,
`SettingsView` (Select sits beside a `size="md"` Button), `EndpointView`
(3 Selects, all solo full-page form fields), `SttExampleCard`,
`TtsExampleCard`, `MediaProviderDetail`, `NoAuthProxyCard` (both Select and
Combobox are solo vertical fields, mutually consistent), `SecurityPanel`
(all 3 Selects are solo form fields next to `Input` at default size, or
beside a `size="md"` Button).

**No correlated bug found**: no leftover native `<select>` was discovered
beside an already-migrated `Select`/`Combobox` during this audit — the fase
C/E3 migrations were complete for every file touched here.

### Validation

- `go build ./...` passes (stub `web/dist/index.html` for `//go:embed`,
  per standard procedure for a Go-only change).
- `svelte-check --tsconfig tsconfig.app.json` via the project's pinned
  `oven/bun:1-alpine` Docker image: **0 errors**, matching
  `web/scripts/svelte-check-baseline.json` (`totalErrors: 0`); 67
  pre-existing warnings, none related to this change.
- `bunx oxlint --deny-warnings`: 0 warnings, 0 errors across 383 files.
