<script lang="ts">
  // Dashboard pricing editor: GET/PATCH/DELETE /api/pricing
  // (internal/handlers/dashboard/pricing.go). The server merges static
  // defaults with operator-stored overrides and answers one flat catalog;
  // this view groups it back into collapsible provider sections because the
  // catalog is large (dozens of providers, 100+ models combined) and a flat
  // list would be unscannable without one.
  import Badge from '../lib/ui/Badge.svelte'
  import Button from '../lib/ui/Button.svelte'
  import Card from '../lib/ui/Card.svelte'
  import ConfirmModal from '../lib/ui/ConfirmModal.svelte'
  import Input from '../lib/ui/Input.svelte'
  import Modal from '../lib/ui/Modal.svelte'
  import IconButton from '../lib/ui/IconButton.svelte'
  import { api } from '../api/client'
  import type { PricingCatalog, PricingRate } from '../api/types'
  import { notifications } from '../lib/notifications'

  interface ModelRow {
    provider: string
    model: string
    rate: PricingRate
  }

  let catalog = $state<PricingCatalog>({})
  let loading = $state(true)
  let search = $state('')
  // Providers the operator expanded. Starts empty — a catalog this size
  // rendered fully open is the same unscannable wall the sections exist to
  // avoid, so a provider opens on click (or automatically while searching;
  // see isOpen below).
  let openProviders = $state<Set<string>>(new Set())

  let editing = $state<ModelRow | null>(null)
  let editForm = $state({ input: '0', output: '0', cached: '0' })
  let saving = $state(false)

  let resettingRow = $state<ModelRow | null>(null)
  let confirmResetAll = $state(false)
  let resettingAll = $state(false)

  async function fetchPricing() {
    loading = true
    try {
      catalog = await api.getPricing()
    } catch (err) {
      console.log('Error fetching pricing:', err)
      notifications.error(err instanceof Error ? err.message : 'Failed to load pricing')
    } finally {
      loading = false
    }
  }

  $effect(() => {
    fetchPricing()
  })

  // Every provider's rows, sorted by model name within the provider. Built
  // once per catalog change rather than per render of the filtered view.
  let providerRows = $derived.by(() => {
    const byProvider: Record<string, ModelRow[]> = {}
    for (const [provider, models] of Object.entries(catalog)) {
      byProvider[provider] = Object.entries(models)
        .map(([model, rate]) => ({ provider, model, rate }))
        .sort((a, b) => a.model.localeCompare(b.model))
    }
    return byProvider
  })

  let providerNames = $derived(Object.keys(providerRows).sort((a, b) => a.localeCompare(b)))

  const term = $derived(search.trim().toLowerCase())

  // Providers and rows filtered by the search term, matching either the
  // provider id or the model id. A provider with no matching model under a
  // non-empty search is dropped entirely rather than shown empty.
  let filteredProviders = $derived.by(() => {
    if (!term) return providerNames
    return providerNames.filter(
      (provider) =>
        provider.toLowerCase().includes(term) ||
        providerRows[provider].some((row) => row.model.toLowerCase().includes(term))
    )
  })

  function filteredRows(provider: string): ModelRow[] {
    const rows = providerRows[provider] || []
    if (!term) return rows
    if (provider.toLowerCase().includes(term)) return rows
    return rows.filter((row) => row.model.toLowerCase().includes(term))
  }

  // A provider auto-expands while its models match a live search, so the
  // operator does not have to click into every section to find a hit; it
  // folds back once the search clears unless they opened it by hand.
  function isOpen(provider: string): boolean {
    if (term) return true
    return openProviders.has(provider)
  }

  function toggleProvider(provider: string) {
    const next = new Set(openProviders)
    if (next.has(provider)) next.delete(provider)
    else next.add(provider)
    openProviders = next
  }

  let totalModelCount = $derived(
    providerNames.reduce((sum, provider) => sum + providerRows[provider].length, 0)
  )

  // GET /api/pricing answers the merged result only — no bit says whether a
  // given rate came from the static table or an operator override (see
  // pricing.go's toPricingRate). This view cannot see the stored overrides
  // table directly, so "custom" tracks only the rows this browser session
  // itself wrote a PATCH to; a reload, or an override set from curl or a
  // previous session, reads back as "default" here.
  //
  // ponytail: add a `customized: bool` field to the GET wire shape (set from
  // db.GetPricingOverrides' presence check in the handler) to make this a
  // server fact instead of a session-local guess, if the false negative
  // turns out to matter in practice.
  let editedRows = $state<Set<string>>(new Set())

  function isCustomRate(row: ModelRow): boolean {
    return editedRows.has(`${row.provider}/${row.model}`)
  }

  function openEdit(row: ModelRow) {
    editing = row
    editForm = {
      input: String(row.rate.input ?? 0),
      output: String(row.rate.output ?? 0),
      cached: String(row.rate.cached ?? 0),
    }
  }

  function closeEdit() {
    if (saving) return
    editing = null
  }

  function parseRate(value: string): number {
    const n = Number(value)
    return Number.isFinite(n) && n >= 0 ? n : 0
  }

  async function handleSave() {
    if (!editing) return
    saving = true
    try {
      const override = {
        input: parseRate(editForm.input),
        output: parseRate(editForm.output),
        cached: parseRate(editForm.cached),
      }
      catalog = await api.patchPricing(editing.provider, editing.model, override)
      editedRows = new Set(editedRows).add(`${editing.provider}/${editing.model}`)
      notifications.success(`Pricing updated for ${editing.provider}/${editing.model}`)
      editing = null
    } catch (err) {
      console.log('Error saving pricing override:', err)
      notifications.error(err instanceof Error ? err.message : 'Failed to save pricing')
    } finally {
      saving = false
    }
  }

  function requestReset(row: ModelRow) {
    resettingRow = row
  }

  async function confirmReset() {
    const row = resettingRow
    if (!row) return
    resettingRow = null
    try {
      catalog = await api.deletePricingOverride(row.provider, row.model)
      const next = new Set(editedRows)
      next.delete(`${row.provider}/${row.model}`)
      editedRows = next
      notifications.success(`Reset ${row.provider}/${row.model} to default pricing`)
    } catch (err) {
      console.log('Error resetting pricing override:', err)
      notifications.error(err instanceof Error ? err.message : 'Failed to reset pricing')
    }
  }

  async function confirmResetAllAction() {
    resettingAll = true
    try {
      catalog = await api.resetAllPricingOverrides()
      editedRows = new Set()
      notifications.success('All pricing overrides reset to default')
    } catch (err) {
      console.log('Error resetting all pricing:', err)
      notifications.error(err instanceof Error ? err.message : 'Failed to reset all pricing')
    } finally {
      resettingAll = false
      confirmResetAll = false
    }
  }

  function formatRate(value: number | undefined): string {
    if (value === undefined || value === null) return '—'
    return `$${value.toFixed(4).replace(/0+$/, '').replace(/\.$/, '')}`
  }
</script>

{#if loading}
  <div class="mx-auto flex w-full max-w-5xl flex-col gap-4 px-1 sm:gap-6 sm:px-0">
    <div class="h-16 rounded-[14px] bg-surface border border-border-subtle animate-pulse"></div>
    <div class="h-64 rounded-[14px] bg-surface border border-border-subtle animate-pulse"></div>
  </div>
{:else}
  <div class="mx-auto flex w-full max-w-5xl flex-col gap-4 px-1 sm:gap-6 sm:px-0">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
      <div class="min-w-0">
        <p class="text-sm text-text-muted mt-1">
          Per-million-token rates by provider and model. {providerNames.length} provider{providerNames.length === 1
            ? ''
            : 's'}, {totalModelCount} model{totalModelCount === 1 ? '' : 's'}.
        </p>
      </div>
      <Button
        size="sm"
        variant="danger"
        onclick={() => (confirmResetAll = true)}
        disabled={totalModelCount === 0}
      >
        <span class="material-symbols-outlined text-[16px]">restart_alt</span>
        Reset All to Default
      </Button>
    </div>

    <Card>
      <div class="relative mb-4 max-w-md">
        <span
          class="material-symbols-outlined text-[18px] text-text-muted absolute left-3 top-1/2 -translate-y-1/2"
          >search</span
        >
        <input
          type="text"
          bind:value={search}
          placeholder="Search providers or models..."
          class="w-full pl-9 pr-4 py-1.5 text-xs rounded-xl bg-surface border border-border text-text-main placeholder:text-text-muted focus:outline-none focus:border-brand-500 transition-colors"
        />
      </div>

      {#if providerNames.length === 0}
        <div class="text-center py-10">
          <p class="text-text-main font-medium mb-1">No pricing data available</p>
          <p class="text-sm text-text-muted">The pricing catalog is empty.</p>
        </div>
      {:else if filteredProviders.length === 0}
        <div class="text-center py-10">
          <p class="text-text-main font-medium mb-1">No providers or models match "{search}"</p>
          <Button variant="secondary" size="sm" onclick={() => (search = '')}>Clear search</Button>
        </div>
      {:else}
        <div class="flex flex-col divide-y divide-black/[0.04] dark:divide-white/[0.05]">
          {#each filteredProviders as provider (provider)}
            {@const rows = filteredRows(provider)}
            {@const expanded = isOpen(provider)}
            <div class="py-2">
              <button
                type="button"
                onclick={() => toggleProvider(provider)}
                aria-expanded={expanded}
                class="w-full flex items-center gap-2 px-1 py-2 rounded-lg hover:bg-surface-2 transition-colors cursor-pointer"
              >
                <span
                  class="material-symbols-outlined text-[18px] transition-transform duration-150 {expanded
                    ? 'rotate-90'
                    : ''}">chevron_right</span
                >
                <span class="text-sm font-semibold text-text-main">{provider}</span>
                <Badge size="sm">{rows.length} model{rows.length === 1 ? '' : 's'}</Badge>
              </button>

              {#if expanded}
                <div class="pl-7 pr-1 flex flex-col divide-y divide-black/[0.03] dark:divide-white/[0.04]">
                  {#each rows as row (row.model)}
                    {@const custom = isCustomRate(row)}
                    <div class="flex flex-col gap-2 py-2.5 sm:flex-row sm:items-center sm:justify-between">
                      <div class="min-w-0 flex-1">
                        <div class="flex items-center gap-2 flex-wrap">
                          <p class="text-sm font-medium text-text-main truncate">{row.model}</p>
                          {#if custom}
                            <Badge variant="primary" size="sm">custom</Badge>
                          {:else}
                            <Badge size="sm">default</Badge>
                          {/if}
                        </div>
                        <p class="text-xs text-text-muted mt-0.5">
                          in {formatRate(row.rate.input)} / out {formatRate(row.rate.output)}
                          {#if row.rate.cached}
                            / cached {formatRate(row.rate.cached)}
                          {/if}
                          <span class="text-text-muted/70"> per 1M tokens</span>
                        </p>
                      </div>
                      <div class="flex items-center justify-end gap-1 shrink-0">
                        {#if custom}
                          <IconButton icon="restart_alt" label="Reset to default" size="sm" onclick={() => requestReset(row)} />
                        {/if}
                        <IconButton icon="edit" label="Edit pricing" size="sm" onclick={() => openEdit(row)} />
                      </div>
                    </div>
                  {/each}
                </div>
              {/if}
            </div>
          {/each}
        </div>
      {/if}
    </Card>
  </div>
{/if}

<Modal
  isOpen={editing !== null}
  title={editing ? `Edit Pricing — ${editing.provider}/${editing.model}` : 'Edit Pricing'}
  onClose={closeEdit}
  size="sm"
>
  <div class="flex flex-col gap-4">
    <p class="text-xs text-text-muted">Rates are $ per 1M tokens.</p>
    <Input label="Input" type="number" min="0" bind:value={editForm.input} />
    <Input label="Output" type="number" min="0" bind:value={editForm.output} />
    <Input
      label="Cached"
      type="number"
      min="0"
      bind:value={editForm.cached}
      hint="Rate for cache-hit input tokens. Leave 0 if the model has no cache discount."
    />
    <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
      <Button fullWidth onclick={handleSave} disabled={saving} loading={saving}>
        Save
      </Button>
      <Button fullWidth variant="ghost" onclick={closeEdit} disabled={saving}>Cancel</Button>
    </div>
  </div>
</Modal>

<ConfirmModal
  isOpen={resettingRow !== null}
  title="Reset Pricing"
  message={resettingRow
    ? `Reset ${resettingRow.provider}/${resettingRow.model} to its default pricing? Your override will be discarded.`
    : ''}
  confirmText="Reset"
  variant="danger"
  onClose={() => (resettingRow = null)}
  onConfirm={confirmReset}
/>

<ConfirmModal
  isOpen={confirmResetAll}
  title="Reset All Pricing"
  message="Reset every provider override back to the default rates? This cannot be undone."
  confirmText="Reset All"
  variant="danger"
  loading={resettingAll}
  onClose={() => (confirmResetAll = false)}
  onConfirm={confirmResetAllAction}
/>
