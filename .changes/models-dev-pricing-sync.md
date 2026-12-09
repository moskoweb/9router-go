### Daily Models.dev pricing sync

The existing daily catalog refresh now imports token rates per provider and model.
New usage records and USD API-key budgets use the refreshed rates. Earlier usage
records retain their recorded costs. Explicit provider rates and free namespaces
take precedence, and the bundled tables cover missing prices.

Ports the price sync from merged decolua/9router v0.5.131
(`4dc4d3d292479d348b3a5f4730eb7d7523e51be4`). The Go sync preserves full model IDs
so paid and free variants stay distinct.
