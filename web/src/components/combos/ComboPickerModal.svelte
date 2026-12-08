<script lang="ts">
  // Picker for an API key's combo allowlist (fase1-rbac backend,
  // fase8-frontend-rbac UI). Sibling of ModelPickerModal, scoped down: a
  // combo is matched by its exact stored name, so there is no provider
  // grouping, live catalogue or caps display to carry over — just the list
  // of combos this gateway has, searchable, toggled on click.
  import { Info, Search } from 'lucide-svelte'
  import type { Combo } from '../../api/client'
  import IconButton from '../../lib/ui/IconButton.svelte'
  import Input from '../../lib/ui/Input.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import ModelPill from './ModelPill.svelte'
  import { parseSearchQuery, matchesSearch } from '../../lib/modelSearchFilter'

  interface Props {
    isOpen: boolean
    combos?: Combo[]
    addedComboNames?: string[]
    onSelect: (name: string) => void
    onDeselect?: (name: string) => void
    onClose: () => void
  }

  let {
    isOpen,
    combos = [],
    addedComboNames = [],
    onSelect,
    onDeselect,
    onClose,
  }: Props = $props()

  let searchQuery = $state('')

  $effect(() => {
    if (isOpen) searchQuery = ''
  })

  let filteredCombos = $derived.by(() => {
    const parsed = parseSearchQuery(searchQuery)
    return combos.filter((c) => matchesSearch(c, parsed))
  })

  function handleToggle(name: string) {
    if (addedComboNames.includes(name)) {
      if (onDeselect) {
        onDeselect(name)
      } else {
        onSelect(name)
      }
    } else {
      onSelect(name)
    }
  }

  function clearSearch() {
    searchQuery = ''
  }
</script>

<Modal {isOpen} {onClose} title="Combos this key may call" size="sm">
      <div class="-mt-2 flex items-center gap-2 mb-3 px-2.5 py-2 bg-brand-500/10 border border-brand-500/20 rounded-lg text-xs text-text-muted">
        <Info class="w-3.5 h-3.5 text-brand-500 shrink-0" />
        <span>Click to add or remove a combo. The change is applied when the policy is saved.</span>
      </div>

      <div class="mb-3">
        <div class="relative">
          <Input
            type="text"
            size="sm"
            icon="search"
            placeholder="Search combos..."
            bind:value={searchQuery}
            inputClass={searchQuery ? 'pr-8' : ''}
          />
          {#if searchQuery}
            <div class="absolute right-1 top-1/2 -translate-y-1/2">
              <IconButton icon="close" label="Clear search" size="sm" onclick={clearSearch} />
            </div>
          {/if}
        </div>
      </div>

      <div class="max-h-[400px] overflow-y-auto space-y-3 custom-scrollbar">
        {#if filteredCombos.length > 0}
          <div class="flex flex-wrap gap-1.5">
            {#each filteredCombos as combo (combo.id)}
              <ModelPill
                label={combo.name}
                value={combo.name}
                isAdded={addedComboNames.includes(combo.name)}
                onToggle={handleToggle}
              />
            {/each}
          </div>
        {:else}
          <div class="text-center py-4 text-text-muted">
            <Search class="w-6 h-6 mx-auto mb-1 opacity-50" />
            <p class="text-xs">No combos found</p>
          </div>
        {/if}
      </div>
</Modal>
