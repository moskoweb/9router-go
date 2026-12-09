### Daily Models.dev pricing sync

- Import token rates per provider and model in the daily catalog refresh. Apply
  them to new usage records and USD API-key budgets. Existing usage records
  retain their recorded costs. Explicit provider rates and free namespaces
  take precedence, and the bundled tables cover missing prices.
- Port the price sync from merged decolua/9router v0.5.131
  (`4dc4d3d292479d348b3a5f4730eb7d7523e51be4`). Preserve full model IDs so
  paid and free variants stay distinct.
- Remove the manual Pricing editor from the dashboard. Existing clients can
  continue to use the pricing API.
- Verify the Go pricing and budget tests, the dashboard build, and a live
  Models.dev refresh.
