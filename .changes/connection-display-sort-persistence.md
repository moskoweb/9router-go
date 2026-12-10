### Save and apply connection quota ordering

- Save the quota order on the server per provider. The dashboard restores it
  after a reload and the gateway applies it to new requests.
- Use the same remaining-quota comparison for the dashboard and the gateway.
  Keep manual priority as the tie-breaker for accounts without quota data.
- Preserve the provider's proxy settings when updating its connection strategy.
- Verified via the dashboard and through real gateway routing against mock providers.
