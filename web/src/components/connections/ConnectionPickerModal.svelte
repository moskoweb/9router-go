<script lang="ts">
  // Picker for an API key's connection allowlist (fase1-rbac backend,
  // fase8-frontend-rbac UI). Sibling of ModelPickerModal and
  // ComboPickerModal, grouped by provider instead of flat: an allowlisted
  // connection is one specific account, not a whole provider, so the groups
  // exist to make that distinction legible ("Claude: acc-1, acc-2") rather
  // than to let the operator toggle a provider as a unit.
  import { Info, Search } from 'lucide-svelte'
  import type { ProviderConnection, ProviderNode } from '../../api/client'
  import IconButton from '../../lib/ui/IconButton.svelte'
  import Input from '../../lib/ui/Input.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import ModelPill from '../combos/ModelPill.svelte'
  import ProviderArtwork from '../providers/ProviderArtwork.svelte'
  import { providerDisplayName } from '../analytics/types'
  import { emailPrivacy, formatEmailLabel } from '../../lib/privacy'
  import { parseSearchQuery, matchesSearch } from '../../lib/modelSearchFilter'

  interface Props {
    isOpen: boolean
    connections?: ProviderConnection[]
    providerNodes?: ProviderNode[]
    addedConnectionIds?: string[]
    onSelect: (id: string) => void
    onDeselect?: (id: string) => void
    onClose: () => void
  }

  let {
    isOpen,
    connections = [],
    providerNodes = [],
    addedConnectionIds = [],
    onSelect,
    onDeselect,
    onClose,
  }: Props = $props()

  let searchQuery = $state('')

  $effect(() => {
    if (isOpen) searchQuery = ''
  })

  function connectionLabel(conn: ProviderConnection): string {
    return formatEmailLabel(conn.displayName || conn.name || conn.email || conn.id, $emailPrivacy)
  }

  interface ProviderGroup {
    providerId: string
    providerLabel: string
    connections: ProviderConnection[]
  }

  // Grouped by provider, each group's own connections filtered by the search
  // query so a match inside one provider does not pull in the rest of its
  // group. Empty groups are dropped rather than shown with nothing inside.
  let groups = $derived.by((): ProviderGroup[] => {
    const parsed = parseSearchQuery(searchQuery)
    const byProvider = new Map<string, ProviderConnection[]>()
    for (const conn of connections) {
      const list = byProvider.get(conn.provider) ?? []
      list.push(conn)
      byProvider.set(conn.provider, list)
    }
    const result: ProviderGroup[] = []
    for (const [providerId, conns] of byProvider) {
      const filtered = conns.filter(
        (c) => matchesSearch(connectionLabel(c), parsed) || matchesSearch(providerId, parsed)
      )
      if (filtered.length === 0) continue
      result.push({
        providerId,
        providerLabel: providerDisplayName(providerId, providerNodes),
        connections: filtered,
      })
    }
    result.sort((a, b) => a.providerLabel.localeCompare(b.providerLabel))
    return result
  })

  function handleToggle(id: string) {
    if (addedConnectionIds.includes(id)) {
      if (onDeselect) {
        onDeselect(id)
      } else {
        onSelect(id)
      }
    } else {
      onSelect(id)
    }
  }

  function clearSearch() {
    searchQuery = ''
  }
</script>

<Modal {isOpen} {onClose} title="Connections this key may use" size="sm">
      <div class="-mt-2 flex items-center gap-2 mb-3 px-2.5 py-2 bg-brand-500/10 border border-brand-500/20 rounded-lg text-xs text-text-muted">
        <Info class="w-3.5 h-3.5 text-brand-500 shrink-0" />
        <span>
          Click to add or remove one account. This restricts the key to specific
          connections, not whole providers. The change is applied when the policy is saved.
        </span>
      </div>

      <div class="relative mb-3">
        <Input type="text" size="sm" icon="search" placeholder="Search connections..." bind:value={searchQuery} inputClass={searchQuery ? 'pr-8' : ''} />
        {#if searchQuery}
          <div class="absolute right-1 top-1/2 -translate-y-1/2">
            <IconButton icon="close" label="Clear search" size="sm" onclick={clearSearch} />
          </div>
        {/if}
      </div>

      <div class="max-h-[400px] overflow-y-auto space-y-3 custom-scrollbar">
        {#each groups as group (group.providerId)}
          <div>
            <div class="flex items-center gap-1.5 mb-1.5 sticky top-0 bg-surface py-0.5 z-10">
              <ProviderArtwork
                id={group.providerId}
                alt={group.providerLabel}
                class="w-3.5 h-3.5 object-contain rounded-sm text-[9px] leading-none font-semibold"
              />
              <span class="text-xs font-medium text-brand-500">{group.providerLabel}</span>
              <span class="text-[10px] text-text-muted">({group.connections.length})</span>
            </div>
            <div class="flex flex-wrap gap-1.5">
              {#each group.connections as conn (conn.id)}
                <ModelPill
                  label={connectionLabel(conn)}
                  value={conn.id}
                  isAdded={addedConnectionIds.includes(conn.id)}
                  onToggle={handleToggle}
                />
              {/each}
            </div>
          </div>
        {:else}
          <div class="text-center py-4 text-text-muted">
            <Search class="w-6 h-6 mx-auto mb-1 opacity-50" />
            <p class="text-xs">No connections found</p>
          </div>
        {/each}
      </div>
</Modal>
