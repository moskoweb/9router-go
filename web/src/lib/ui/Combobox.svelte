<!--
  Combobox — a thin wrapper over bits-ui's `Combobox` primitive for the
  many-options case: a model picker, a provider list, anything long enough
  that scanning it beats scrolling it. This is the only primitive in this
  project that filters a list by typed text; see `Select.svelte` for the
  short, non-searchable case.

  bits-ui's Combobox does NOT filter the item list itself — it only tracks
  `inputValue` and exposes it, and uses `items` for typeahead-while-closed /
  form-autofill matching. The filtering itself (which items render, in what
  order) is this wrapper's job, same as every other combobox built on
  bits-ui/Melt-UI upstream. The filter here is a case-insensitive substring
  match against the label; that is the same rule CountedSelect and ViewSelect
  apply nowhere (they have no search), so there is no existing convention to
  diverge from.

  Escape and portalling: see Select.svelte's header for why bits-ui's own
  escape-layer stack is separate from this project's `escapeStack.ts` (used by
  Modal), and why that makes an explicit `pushEscapeHandler` call necessary
  here too — otherwise a Combobox opened inside a Modal would close both on
  one Escape press.
-->
<script lang="ts">
  import { untrack } from 'svelte'
  import { Combobox as ComboboxPrimitive } from 'bits-ui'
  import { filterOptionsByLabel, labelForValue } from './comboboxFilter'
  import { pushEscapeHandler } from './escapeStack'

  export interface ComboboxOption {
    value: string
    label: string
    disabled?: boolean
  }

  interface Props {
    value: string
    options: ComboboxOption[]
    placeholder?: string
    size?: 'sm' | 'md' | 'lg'
    disabled?: boolean
    ariaLabel?: string
    class?: string
    emptyMessage?: string
    onChange?: (value: string) => void
  }

  let {
    value = $bindable(''),
    options,
    placeholder = 'Search…',
    size = 'md',
    disabled = false,
    ariaLabel,
    class: klass = '',
    emptyMessage = 'No results found',
    onChange,
  }: Props = $props()

  const sizes: Record<NonNullable<Props['size']>, string> = {
    sm: 'h-7 px-2.5 text-xs rounded-[8px]',
    md: 'h-9 px-3 text-sm rounded-[10px]',
    lg: 'h-11 px-4 text-sm rounded-[10px]',
  }

  let open = $state(false)
  // The input's own typed text. Seeded from the current value's label so the
  // field shows something meaningful before the user has touched it, same as
  // a native <select>'s trigger shows the selected option's label. Read inside
  // untrack: this is a one-time seed, not a binding to `options`/`value`.
  let search = $state(untrack(() => labelForValue(options, value)))

  const selectedLabel = $derived(labelForValue(options, value))
  const filtered = $derived(search === selectedLabel ? options : filterOptionsByLabel(options, search))

  $effect(() => {
    if (!open) search = selectedLabel
  })

  function handleValueChange(next: string): void {
    value = next
    search = labelForValue(options, next) || next
    onChange?.(next)
  }

  function handleOpenChange(next: boolean): void {
    open = next
    // Closing without a pick (blur, Escape, outside click) should snap the
    // field back to the selected option's label rather than leave a stray
    // search string displayed as if it had been committed.
    if (!next) {
      search = labelForValue(options, value)
    }
  }

  // See the header comment: this is what keeps Escape from also closing a
  // Modal this Combobox happens to be nested inside.
  $effect(() => {
    if (!open) return
    return pushEscapeHandler(() => {
      open = false
    })
  })
</script>

<ComboboxPrimitive.Root
  type="single"
  bind:value
  bind:open
  inputValue={search}
  {disabled}
  items={options}
  onValueChange={handleValueChange}
  onOpenChange={handleOpenChange}
>
  <div class="relative w-full min-w-0">
    <ComboboxPrimitive.Input
      {placeholder}
      aria-label={ariaLabel}
      onclick={() => (open = true)}
      oninput={(e: Event) => (search = (e.currentTarget as HTMLInputElement).value)}
      class="w-full border border-border bg-surface font-medium text-text-main shadow-sm transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500/50 disabled:cursor-not-allowed disabled:opacity-50 {sizes[
        size
      ]} {klass}"
    />
    <span
      class="material-symbols-outlined pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 text-[16px] text-text-muted"
      aria-hidden="true"
    >
      {open ? 'expand_less' : 'expand_more'}
    </span>
  </div>

  <ComboboxPrimitive.Portal>
    <ComboboxPrimitive.Content
      class="z-50 max-h-[min(20rem,var(--bits-combobox-content-available-height))] w-[var(--bits-combobox-anchor-width)] min-w-[8rem] overflow-y-auto rounded-[10px] border border-border bg-surface p-1 shadow-[var(--shadow-elev)]"
      sideOffset={4}
    >
      {#if filtered.length === 0}
        <p class="px-2.5 py-2 text-sm text-text-muted">{emptyMessage}</p>
      {:else}
        {#each filtered as option (option.value)}
          <ComboboxPrimitive.Item
            value={option.value}
            label={option.label}
            disabled={option.disabled}
            class="flex cursor-pointer items-center justify-between gap-2 rounded-[8px] px-2.5 py-1.5 text-sm text-text-main outline-none transition-colors data-disabled:cursor-not-allowed data-disabled:opacity-50 data-highlighted:bg-surface-2"
          >
            {#snippet children({ selected })}
              <span class="truncate">{option.label}</span>
              {#if selected}
                <span class="material-symbols-outlined shrink-0 text-[16px] text-brand-500" aria-hidden="true">
                  check
                </span>
              {/if}
            {/snippet}
          </ComboboxPrimitive.Item>
        {/each}
      {/if}
    </ComboboxPrimitive.Content>
  </ComboboxPrimitive.Portal>
</ComboboxPrimitive.Root>
