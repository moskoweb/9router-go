import type { PricingCatalog, PricingOverridePayload } from '../types'
import { request } from '../runtime'

const pricingEndpoints = {
  // GET /api/pricing: every provider's model rates, defaults merged with the
  // operator's stored overrides (internal/handlers/dashboard/pricing.go).
  getPricing: () => request<PricingCatalog>('/api/pricing'),

  // PATCH /api/pricing: a partial override for one provider+model. The
  // server validates and writes the whole payload atomically and returns the
  // refreshed catalog, so the caller can swap the result straight in.
  patchPricing: (provider: string, model: string, override: PricingOverridePayload[string][string]) =>
    request<PricingCatalog>('/api/pricing', {
      method: 'PATCH',
      body: JSON.stringify({ [provider]: { [model]: override } } satisfies PricingOverridePayload),
    }),

  // DELETE /api/pricing?provider=&model=: resets one model's override back
  // to the default rate. Granular reset (provider+model only); see
  // resetAllPricingOverrides for the other two levels the handler supports.
  deletePricingOverride: (provider: string, model: string) =>
    request<PricingCatalog>(
      `/api/pricing?provider=${encodeURIComponent(provider)}&model=${encodeURIComponent(model)}`,
      { method: 'DELETE' }
    ),

  // DELETE /api/pricing?provider=: resets every model under one provider.
  resetProviderPricing: (provider: string) =>
    request<PricingCatalog>(`/api/pricing?provider=${encodeURIComponent(provider)}`, {
      method: 'DELETE',
    }),

  // DELETE /api/pricing (no params): resets every stored override, system-wide.
  resetAllPricingOverrides: () => request<PricingCatalog>('/api/pricing', { method: 'DELETE' }),
}

export default pricingEndpoints
