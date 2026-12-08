<script lang="ts">
  import { parseSearchQuery } from '../../lib/modelSearchFilter'
  import IconButton from '../../lib/ui/IconButton.svelte'
  import Input from '../../lib/ui/Input.svelte'

  interface Props {
    value: string
    onSearch: (query: string) => void
    placeholder?: string
  }

  let { value = $bindable(''), onSearch, placeholder = 'Search models (id or name)...' }: Props = $props()

  // Same badge vocabulary as the combo model picker: an operator who
  // learned "/regex/" there should not have to relearn it here.
  let parsed = $derived(parseSearchQuery(value))

  function clear() {
    value = ''
    onSearch('')
  }
</script>

<div class="relative">
  <Input
    type="text"
    size="sm"
    icon="search"
    {placeholder}
    bind:value
    oninput={() => onSearch(value)}
    inputClass="pr-24"
  />
  <div class="absolute right-2 top-1/2 -translate-y-1/2 flex items-center gap-1">
    {#if parsed.isRegex}
      <span class="text-[10px] px-1 py-0.2 rounded bg-brand-500/10 text-brand-500 font-mono font-medium">regex</span>
    {:else if parsed.negativeTerms.length > 0}
      <span class="text-[10px] px-1 py-0.2 rounded bg-amber-500/10 text-amber-500 font-mono font-medium">!exclude</span>
    {/if}
    {#if value}
      <IconButton icon="close" label="Clear search" size="sm" onclick={clear} />
    {/if}
  </div>
</div>
