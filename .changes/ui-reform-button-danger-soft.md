### Added

- `Button.svelte` gained a `danger-soft` variant (tinted `bg-danger/10` with
  `text-danger` and a hairline border), centralizing a pattern that three
  separate files (`CliToolsView.svelte`, `connections/ProviderDetailView.svelte`,
  `connections/ModelBatchBar.svelte`) were each reinventing with an
  `variant="outline"` + `!bg-red-500/10 !text-red-600` override. Found during
  the page-by-page UI consistency audit (`.planning/UI-AUDIT-REPORT.md`).
  Existing call sites are not migrated in this fragment — follow-up work can
  swap the `!important` overrides for `variant="danger-soft"` directly.
