<!--
  SegmentedControl — a pill-group tab filter, one option selected at a time.
  Replaces the hand-rolled "category tabs" pattern reimplemented from raw
  buttons in at least 6 files (CliToolsView's "All Tools / CLI Agents / IDE &
  Editors / MITM Proxies" filter is the reference case this was built
  against). Each prior copy hand-wrote its own `role`/`aria-*` wiring (or, more
  often, none at all — see CliToolsView before this migration: four `<button>`
  siblings with no group semantics, so a screen reader announced four
  unrelated buttons instead of one four-way choice).

  Built on bits-ui's `RadioGroup`, not a hand-rolled roving-tabindex: the
  semantics this control needs — "exactly one of N named options, arrow-key
  roving tabindex between them, Enter/Space selects" — is precisely
  `role="radiogroup"` / `role="radio"`, and bits-ui's RadioGroup already owns
  that (RovingFocusGroup, orientation-aware arrow handling, Space/click commit)
  with no popover/portal/escape-stack involved, unlike Select/Combobox — so
  there is nothing here to coordinate with `escapeStack.ts`.
-->
<script lang="ts">
  import { RadioGroup } from 'bits-ui'

  export interface SegmentedOption {
    value: string
    label: string
    disabled?: boolean
  }

  interface Props {
    value: string
    options: SegmentedOption[]
    size?: 'sm' | 'md'
    ariaLabel?: string
    class?: string
    onChange?: (value: string) => void
  }

  let {
    value = $bindable(''),
    options,
    size = 'md',
    ariaLabel,
    class: klass = '',
    onChange
  }: Props = $props()

  // Matches the padding/text scale CliToolsView's hand-written pills used
  // (`px-3 py-1.5 text-xs`), just centralized — not a new size invented here.
  const sizes: Record<NonNullable<Props['size']>, string> = {
    sm: 'px-2 py-1 text-[11px]',
    md: 'px-3 py-1.5 text-xs',
  }

  function handleValueChange(next: string): void {
    value = next
    onChange?.(next)
  }
</script>

<RadioGroup.Root
  bind:value
  orientation="horizontal"
  aria-label={ariaLabel}
  onValueChange={handleValueChange}
  class="inline-flex items-center gap-1 rounded-xl border border-border bg-surface-2 p-1 {klass}"
>
  {#each options as option (option.value)}
    <RadioGroup.Item
      value={option.value}
      disabled={option.disabled}
      class="flex-1 sm:flex-initial rounded-lg font-semibold whitespace-nowrap transition cursor-pointer outline-none disabled:cursor-not-allowed disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-brand-500/50 {sizes[
        size
      ]} {value === option.value
        ? 'bg-surface text-brand-500 shadow-sm'
        : 'text-text-muted hover:text-text-main'}"
    >
      {option.label}
    </RadioGroup.Item>
  {/each}
</RadioGroup.Root>
