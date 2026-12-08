<!--
  ComboActionsMenu — the Test/Copy/Edit/Delete overflow menu for a combo card.

  The four actions used to sit in a labeled icon grid under the strategy
  selector; on a phone that grid was a 4-across row of small targets that
  pushed every card taller. The menu keeps the same four actions (plus their
  disabled states and the copied acknowledgement) behind one trigger, built on
  lib/ui/Menu + MenuItem — the same primitive ProxyPoolsView's "Proxy pool
  actions" menu and ApiKeysTable's row menu already use, rather than a second
  hand-rolled copy of the portal/placement/Escape wiring Menu.svelte owns.
-->
<script lang="ts">
  import Menu from '../../lib/ui/Menu.svelte'
  import MenuItem from '../../lib/ui/MenuItem.svelte'
  import type { Combo } from '../../api/client'

  interface Props {
    combo: Combo
    copiedId?: string | null
    isTesting?: boolean
    hasModels?: boolean
    onTest?: (combo: Combo) => void
    onCopy: (name: string, id: string) => void
    onEdit: (combo: Combo) => void
    onDelete: (combo: Combo) => void
  }

  let {
    combo,
    copiedId = null,
    isTesting = false,
    hasModels = true,
    onTest,
    onCopy,
    onEdit,
    onDelete,
  }: Props = $props()

  const isCopied = $derived(copiedId === combo.id)
</script>

<Menu
  label="Combo actions"
  hideLabel
  iconOnly
  compact
  triggerIcon={isTesting ? 'progress_activity' : 'more_vert'}
  minWidth="11rem"
>
  <MenuItem
    label="Test"
    icon="science"
    disabled={isTesting || !hasModels}
    onSelect={() => onTest?.(combo)}
  />
  <MenuItem
    label={isCopied ? 'Copied' : 'Copy name'}
    icon={isCopied ? 'check' : 'content_copy'}
    pressed={isCopied}
    onSelect={() => onCopy(combo.name, combo.id)}
  />
  <MenuItem label="Edit" icon="edit" onSelect={() => onEdit(combo)} />

  <div class="my-1 border-t border-border-subtle" role="separator"></div>

  <MenuItem label="Delete" icon="delete" danger onSelect={() => onDelete(combo)} />
</Menu>
