<script lang="ts">
  import Button from '../../lib/ui/Button.svelte'
  import type { SelectionState } from './modelListFilter'

  interface Props {
    selection: SelectionState
    busy?: boolean
    /** Compatible nodes cannot disable models; the caller hides those actions. */
    canDisable?: boolean
    /** True when at least one selected row is a custom model (deletable). */
    canDelete?: boolean
    onToggleAll: () => void
    onTest: () => void
    onDisable: () => void
    onEnable: () => void
    onDelete: () => void
    onClear: () => void
  }

  let {
    selection,
    busy = false,
    canDisable = true,
    canDelete = true,
    onToggleAll,
    onTest,
    onDisable,
    onEnable,
    onDelete,
    onClear,
  }: Props = $props()

  let active = $derived(selection.selected > 0)
</script>

<div class="flex flex-wrap items-center gap-2 rounded-lg border border-border bg-surface-2/60 px-3 py-2">
  <!-- Toggle.svelte has no tri-state mode -- this header checkbox is
       genuinely three-valued (none/some/all selected), and `indeterminate`
       is a native-input-only visual state with no equivalent prop on
       Toggle, so it stays a native checkbox per AGENTS.md §6.I.2. -->
  <label class="flex items-center gap-1.5 text-[11px] font-medium text-text-main cursor-pointer select-none">
    <input
      type="checkbox"
      checked={selection.allSelected}
      indeterminate={selection.indeterminate}
      onchange={onToggleAll}
      disabled={selection.total === 0}
      class="size-3.5 accent-brand-500 cursor-pointer disabled:cursor-not-allowed"
      aria-label="Select all visible models"
    />
    {#if active}
      <span>{selection.selected} of {selection.total} selected</span>
    {:else}
      <span>Select all ({selection.total})</span>
    {/if}
  </label>

  {#if active}
    <span class="h-3.5 w-px bg-border" aria-hidden="true"></span>

    <Button variant="secondary" size="sm" icon="science" onclick={onTest} disabled={busy} title="Send a minimal request to each selected model">
      Test selected
    </Button>

    {#if canDisable}
      <Button variant="secondary" size="sm" icon="block" onclick={onDisable} disabled={busy} title="Hide the selected models from this provider">
        Disable selected
      </Button>
      <Button variant="secondary" size="sm" icon="visibility" onclick={onEnable} disabled={busy} title="Show the selected models again">
        Enable selected
      </Button>
    {/if}

    {#if canDelete}
      <Button variant="danger" size="sm" icon="delete" onclick={onDelete} disabled={busy} title="Delete the selected custom models; registry models are disabled instead" class="!bg-transparent !text-red-500 !shadow-none hover:!bg-red-500/10 border border-border">
        Delete selected
      </Button>
    {/if}

    <Button variant="ghost" size="sm" onclick={onClear} class="ml-auto">
      Clear
    </Button>
  {/if}
</div>
