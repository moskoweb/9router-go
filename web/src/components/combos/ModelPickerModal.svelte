<script module lang="ts">
  import type { ResolvedPickerExtras } from './pickerExtras'
  let cachedPickerExtras: ResolvedPickerExtras | null = null
</script>

<script lang="ts">
  import { Info, Search } from 'lucide-svelte'
  import { api, type Combo, type ProviderConnection, type ProviderNode } from '../../api/client'
  import IconButton from '../../lib/ui/IconButton.svelte'
  import Input from '../../lib/ui/Input.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import ModelPill from './ModelPill.svelte'
  import ProviderArtwork from '../providers/ProviderArtwork.svelte'
  import {
    LIVE_CATALOG_PROVIDERS,
    fetchLiveProviderModels,
    resolveFilteredCombos,
    resolveFilteredGroups,
    resolveModelPickerGroups,
  } from './pickerData'
  import { EMPTY_PICKER_EXTRAS, loadPickerExtras } from './pickerExtras'
  import { emailPrivacy, formatEmailLabel } from '../../lib/privacy'
  import { parseSearchQuery } from '../../lib/modelSearchFilter'

  interface Props {
    isOpen: boolean
    target: 'combo' | 'vision' | 'audio' | 'judge' | 'router' | 'key'
    connections?: ProviderConnection[]
    combos?: Combo[]
    providerNodes?: ProviderNode[]
    modelAliases?: Record<string, string>
    customModels?: Array<{ providerAlias?: string; id: string; name?: string; type?: string }>
    disabledModels?: Record<string, string[]>
    /** Overrides the batched fetch; the provider page passes its own cache. */
    deprecations?: Record<string, unknown>
    currentComboName?: string
    addedModelValues?: string[]
    onSelect: (modelValue: string) => void
    onDeselect?: (modelValue: string) => void
    onClose: () => void
  }

  let {
    isOpen,
    target,
    connections = [],
    combos = [],
    providerNodes = [],
    modelAliases,
    customModels,
    disabledModels,
    deprecations,
    currentComboName,
    addedModelValues = [],
    onSelect,
    onDeselect,
    onClose,
  }: Props = $props()

  /**
   * Live catalogues for the CLI-tool providers, keyed by provider id. These
   * change upstream faster than the static bundle, so the picker reads them
   * from the gateway (which resolves the capability block server-side).
   */
  let liveModels = $state<Record<string, unknown[]>>({})

  // One request per active connection of each live-catalog provider, in one
  // batch, flattened and deduped by model id (upstream useLiveProviderModels).
  // A failed fetch leaves that provider on the static bundle instead of
  // emptying it.
  $effect(() => {
    if (!isOpen) return
    void fetchLiveProviderModels(connections, LIVE_CATALOG_PROVIDERS, (id) =>
      api.getConnectionModels(id)
    ).then((next) => {
      liveModels = next
    })
  })
  let searchQuery = $state('')
  let parsedQuery = $derived(parseSearchQuery(searchQuery))
  let fetchedExtras = $state<ResolvedPickerExtras>(cachedPickerExtras ?? EMPTY_PICKER_EXTRAS)

  $effect(() => {
    if (isOpen) {
      searchQuery = ''
      // Upstream parity (ComboFormModal fetchModalData): aliases drive
      // passthrough + custom-node rows; customs/disabled complete the merge.
      // One batch, one write: three chained fetches each published their own
      // $state and rebuilt the whole pill list on every settle (#61).
      void loadPickerExtras(api).then((extras) => {
        cachedPickerExtras = extras
        fetchedExtras = extras
      })
    }
  })

  let groups = $derived(
    resolveModelPickerGroups(connections, providerNodes, {
      modelAliases: modelAliases ?? fetchedExtras.modelAliases,
      customModels: customModels ?? fetchedExtras.customModels,
      disabledModels: disabledModels ?? fetchedExtras.disabledModels,
      deprecations: deprecations ?? fetchedExtras.deprecations,
      liveModels,
    })
  )
  let filteredCombos = $derived(
    resolveFilteredCombos(combos, currentComboName, searchQuery, target)
  )
  let filteredGroups = $derived(resolveFilteredGroups(groups, searchQuery, target))

  function handleToggle(val: string) {
    if (addedModelValues.includes(val)) {
      if (onDeselect) {
        onDeselect(val)
      } else {
        onSelect(val)
      }
    } else {
      onSelect(val)
    }
  }

  function clearSearch() {
    searchQuery = ''
  }

  let modalTitle = $derived(
    target === 'vision'
      ? 'Add Vision Model'
      : target === 'audio'
        ? 'Add Audio Model'
        : target === 'judge'
          ? 'Select Judge Model'
          : target === 'router'
            ? 'Select System One Router'
            : target === 'key'
              ? 'Models this key may call'
              : 'Add Model to Combo'
  )
</script>

<Modal {isOpen} {onClose} title={modalTitle} size="sm">
      <!-- Info bar -->
      <div class="-mt-2 flex items-center gap-2 mb-3 px-2.5 py-2 bg-brand-500/10 border border-brand-500/20 rounded-lg text-xs text-text-muted">
        <Info class="w-3.5 h-3.5 text-brand-500 shrink-0" />
        <span>
          {target === 'key'
            ? 'Click to add or remove a model. The change is applied when the policy is saved.'
            : 'Click to add, click again to remove. Changes are saved automatically.'}
        </span>
      </div>

      <!-- Search -->
      <div class="mb-3">
        <div class="relative">
          <Input
            type="text"
            size="sm"
            icon="search"
            placeholder="Search models (e.g. claude -haiku, !embed, /regex/)..."
            bind:value={searchQuery}
            inputClass="pr-24"
          />
          <div class="absolute right-2 top-1/2 -translate-y-1/2 flex items-center gap-1">
            {#if parsedQuery.isRegex}
              <span class="text-[10px] px-1 py-0.2 rounded bg-brand-500/10 text-brand-500 font-mono font-medium">regex</span>
            {:else if parsedQuery.negativeTerms.length > 0}
              <span class="text-[10px] px-1 py-0.2 rounded bg-amber-500/10 text-amber-500 font-mono font-medium">!exclude</span>
            {/if}
            {#if searchQuery}
              <IconButton icon="close" label="Clear search" size="sm" onclick={clearSearch} />
            {/if}
          </div>
        </div>
      </div>

      <!-- Categories & Models List -->
      <div class="max-h-[400px] overflow-y-auto space-y-3 custom-scrollbar">
        <!-- Combos section - always first -->
        {#if filteredCombos.length > 0}
          <div>
            <div class="flex items-center gap-1.5 mb-1.5 sticky top-0 bg-surface py-0.5 z-10">
              <span class="text-xs font-medium text-brand-500">Combos</span>
              <span class="text-[10px] text-text-muted">({filteredCombos.length})</span>
            </div>
            <div class="flex flex-wrap gap-1.5">
              {#each filteredCombos as combo (combo.id)}
                <ModelPill
                  label={combo.name}
                  value={combo.name}
                  isAdded={addedModelValues.includes(combo.name)}
                  onToggle={handleToggle}
                />
              {/each}
            </div>
          </div>
        {/if}

        <!-- Provider sections -->
        {#each filteredGroups as group (group.id)}
          <div>
            <div class="flex items-center gap-1.5 mb-1.5 sticky top-0 bg-surface py-0.5 z-10">
              <ProviderArtwork
                id={group.id}
                alt={group.name}
                class="w-3.5 h-3.5 object-contain rounded-sm text-[9px] leading-none font-semibold"
              />
              <span class="text-xs font-medium text-brand-500">
                {formatEmailLabel(group.name, $emailPrivacy)}
              </span>
              <span class="text-[10px] text-text-muted">
                ({group.models.length})
              </span>
            </div>
            <div class="flex flex-wrap gap-1.5">
              {#each group.models as model (model.value)}
                <ModelPill
                  label={model.name}
                  value={model.value}
                  isAdded={addedModelValues.includes(model.value)}
                  vision={model.caps.vision}
                  reasoning={model.caps.reasoning}
                  deprecated={model.deprecated}
                  onToggle={handleToggle}
                />
              {/each}
            </div>
          </div>
        {/each}

        {#if filteredCombos.length === 0 && filteredGroups.length === 0}
          <div class="text-center py-4 text-text-muted">
            <Search class="w-6 h-6 mx-auto mb-1 opacity-50" />
            <p class="text-xs">No models found</p>
          </div>
        {/if}
      </div>
</Modal>
