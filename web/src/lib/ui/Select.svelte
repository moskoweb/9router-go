<!--
  Select — a thin wrapper over bits-ui's `Select` primitive for the short-list
  case: a handful of options, no search needed. It is the direct replacement
  for a native `<select>` (see e.g. ProviderDetailView's "Thinking:" picker).

  bits-ui owns the open/close state, keyboard navigation (arrows, Home/End,
  typeahead, Enter/Space to select), focus management, and portalling the
  panel to `<body>` (its `Select.Portal` does the same job as this project's
  own `lib/ui/portal.ts`, so this component does not need that utility
  itself). What this wrapper owns is strictly the look: the trigger and panel
  are styled with this project's own design tokens (bg-surface, border-border,
  text-text-main, rounded-[10px]) so the control reads as a native primitive
  of this design system, not as an unstyled headless library escaping through.

  Escape: bits-ui keeps its OWN escape-layer stack (`globalThis.bitsEscapeLayers`),
  entirely separate from this project's `escapeStack.ts` (used by `Modal`).
  Both stacks add their own `document` `keydown` listener, and neither stops
  propagation of the real event (bits-ui clones the event before handing it to
  its own callback, specifically so it cannot reach outside its own stack) —
  so without the explicit `pushEscapeHandler` call below, opening this Select
  on top of a Modal would fire BOTH stacks on one Escape press: bits-ui closes
  the Select, and the Modal's still-registered handler (pushed earlier, when
  the Modal opened) closes the Modal too, since nothing in either stack knows
  about the other. Registering an entry on this project's shared stack while
  the popover is open makes it the topmost entry there as well, so the
  project's own listener calls this Select's close instead of the Modal's —
  exactly how a second `Modal` nested over a first one already works. bits-ui's
  own stack still runs independently and closes the popover a second time,
  which is a harmless no-op once `open` is already false.
-->
<script lang="ts">
  import { Select as SelectPrimitive } from 'bits-ui'
  import { pushEscapeHandler } from './escapeStack'

  export interface SelectOption {
    value: string
    label: string
    disabled?: boolean
  }

  interface Props {
    value: string
    options: SelectOption[]
    placeholder?: string
    size?: 'sm' | 'md' | 'lg'
    disabled?: boolean
    class?: string
    /** Accessible name for the trigger, same role a native `<select>`'s label
        or `aria-label` plays — bits-ui's trigger carries no visible label of
        its own. */
    ariaLabel?: string
    onChange?: (value: string) => void
  }

  let {
    value = $bindable(''),
    options,
    placeholder = 'Select…',
    size = 'md',
    disabled = false,
    class: klass = '',
    ariaLabel,
    onChange,
  }: Props = $props()

  const sizes: Record<NonNullable<Props['size']>, string> = {
    sm: 'h-7 px-2.5 text-xs rounded-[8px]',
    md: 'h-9 px-3 text-sm rounded-[10px]',
    lg: 'h-11 px-4 text-sm rounded-[10px]',
  }

  let open = $state(false)

  const current = $derived(options.find((o) => o.value === value))

  function handleValueChange(next: string): void {
    value = next
    onChange?.(next)
  }

  // See the header comment: this is what keeps Escape from also closing a
  // Modal this Select happens to be nested inside.
  $effect(() => {
    if (!open) return
    return pushEscapeHandler(() => {
      open = false
    })
  })
</script>

<SelectPrimitive.Root
  type="single"
  bind:value
  bind:open
  {disabled}
  items={options}
  onValueChange={handleValueChange}
>
  <SelectPrimitive.Trigger
    aria-label={ariaLabel}
    class="inline-flex w-full items-center justify-between gap-2 border border-border bg-surface font-medium text-text-main shadow-sm transition-colors hover:bg-surface-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500/50 disabled:cursor-not-allowed disabled:opacity-50 {sizes[
      size
    ]} {klass}"
  >
    <span class="truncate">{current?.label ?? placeholder}</span>
    <span class="material-symbols-outlined shrink-0 text-[16px] text-text-muted" aria-hidden="true">
      expand_more
    </span>
  </SelectPrimitive.Trigger>

  <SelectPrimitive.Portal>
    <SelectPrimitive.Content
      class="z-50 max-h-[min(20rem,var(--bits-select-content-available-height))] w-[var(--bits-select-anchor-width)] min-w-[8rem] overflow-y-auto rounded-[10px] border border-border bg-surface p-1 shadow-[var(--shadow-elev)]"
      sideOffset={4}
    >
      {#each options as option (option.value)}
        <SelectPrimitive.Item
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
        </SelectPrimitive.Item>
      {/each}
    </SelectPrimitive.Content>
  </SelectPrimitive.Portal>
</SelectPrimitive.Root>
