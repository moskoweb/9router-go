<!--
  PeriodSelect — the window picker shared by the Usage sections.

  The Overview already had a dropdown with a custom-window input; Compression
  Analytics had a four-button strip of uppercase labels (issue #200). Both
  sections render this control now, so they read as one page and neither
  depends on how wide the header happens to be.

  The option list is a prop because the endpoints disagree on what a window may
  be: /api/usage/stats accepts custom <n>d / <n>h windows, while
  /api/analytics/compression resolves only 24h/7d/30d/all and answers anything
  else with its 24h default — so compression passes showCustom={false} rather
  than offering a control that would silently lie.

  The panel used to be centred on the trigger with `-translate-x-1/2`, which
  pushed it past both viewport edges once the header wrapped on a phone. It is
  measured against the trigger and clamped to the viewport by
  lib/ui/menuPosition instead (issue #224).

  This stays a bespoke dropdown rather than `lib/ui/Select.svelte`: the
  trigger has to show both the selected preset label AND, for a custom value,
  a small "not a preset" chip next to it (see the value chip below), and the
  panel embeds a whole custom-window form (input + Set button + validation
  message) below the option list — neither shape fits `Select`'s
  single-value trigger / flat option-list contract. The trigger and each
  option row (role="listbox"/"option") are part of that same bespoke listbox
  chrome, not a `Button`/`IconButton` shape — same documented exception as
  `ViewSelect.svelte`'s sibling trigger/rows. The custom-window input and its
  "Set" button are plain form controls, not part of the listbox semantics, so
  they use `Input`/`Button` like every other form field in this codebase.
-->
<script lang="ts">
  import { maxPanelWidth, placePanel, placementStyle } from '../../lib/ui/menuPosition'
  import { portal } from '../../lib/ui/portal'
  import Input from '../../lib/ui/Input.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import {
    PERIODS,
    normalizeCustomPeriod,
    periodLabel,
    type Period,
    type PeriodPreset,
  } from './types'

  interface Props {
    value: Period
    options?: { value: PeriodPreset; label: string }[]
    showCustom?: boolean
    busy?: boolean
    onChange?: (period: Period) => void
  }

  let {
    value,
    options = PERIODS,
    showCustom = true,
    busy = false,
    onChange = () => {},
  }: Props = $props()

  let open = $state(false)
  let customInput = $state('')
  let customError = $state('')
  let trigger: HTMLButtonElement | null = $state(null)
  let panel: HTMLDivElement | null = $state(null)
  let panelStyle = $state('')

  /** The panel's preferred width, capped against the viewport at placement. */
  const MIN_WIDTH = '16rem'

  const selectedLabel = $derived(periodLabel(value))
  const isPreset = $derived(options.some((o) => o.value === value))

  function select(next: Period) {
    onChange(next)
    open = false
    customError = ''
  }

  function applyCustom() {
    const normalized = normalizeCustomPeriod(customInput)
    if (!normalized) {
      customError = 'Enter a number of days or hours, like 14d or 12h.'
      return
    }
    select(normalized)
  }

  function place(): void {
    if (!trigger || !panel) return
    panelStyle = `${placementStyle(
      placePanel({
        align: 'right',
        rect: trigger.getBoundingClientRect(),
        panelWidth: panel.offsetWidth,
      }),
    )};max-width:${maxPanelWidth()};min-width:min(${MIN_WIDTH}, ${maxPanelWidth()})`
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      open = false
      trigger?.focus()
      return
    }
    // A menu left open behind the next control makes the following focusable
    // element unreachable, so Tab closes it instead.
    if (event.key === 'Tab') open = false
  }

  $effect(() => {
    if (!open) return
    function handleDocClick(e: MouseEvent): void {
      const target = e.target as HTMLElement | null
      if (!trigger?.contains(target) && !panel?.contains(target)) open = false
    }
    function reposition(): void {
      place()
    }
    document.addEventListener('click', handleDocClick)
    document.addEventListener('keydown', onKeydown)
    window.addEventListener('resize', reposition)
    window.addEventListener('scroll', reposition, true)
    return () => {
      document.removeEventListener('click', handleDocClick)
      document.removeEventListener('keydown', onKeydown)
      window.removeEventListener('resize', reposition)
      window.removeEventListener('scroll', reposition, true)
    }
  })

  $effect(() => {
    if (open && panel) place()
  })
</script>

<div class="relative flex w-full items-center gap-1.5 sm:w-auto sm:self-auto">
  <button
    bind:this={trigger}
    type="button"
    disabled={busy}
    aria-haspopup="listbox"
    aria-expanded={open}
    onclick={() => (open = !open)}
    onkeydown={onKeydown}
    class="inline-flex items-center gap-2 rounded-[10px] border border-border bg-surface px-3 py-1.5 text-xs font-medium text-text-main shadow-sm transition-colors hover:bg-surface-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500/50 disabled:opacity-50 sm:text-sm"
  >
    <span>{selectedLabel}</span>
    {#if !isPreset}
      <span class="rounded-md bg-surface-3 px-1.5 py-0.5 font-code text-[10px] text-text-muted">{value}</span>
    {/if}
    <span class="material-symbols-outlined text-[16px] text-text-muted" aria-hidden="true">
      {open ? 'expand_less' : 'expand_more'}
    </span>
  </button>

  {#if open}
    <div
      use:portal
      bind:this={panel}
      role="listbox"
      aria-label="Time window"
      tabindex="-1"
      style={panelStyle}
      onkeydown={onKeydown}
      class="fixed z-50 rounded-[10px] border border-border bg-surface p-1.5 shadow-[var(--shadow-elev)]"
    >
      {#each options as o (o.value)}
        <button
          type="button"
          role="option"
          aria-selected={value === o.value}
          onclick={() => select(o.value)}
          class="flex w-full items-center justify-between rounded-[10px] px-3 py-2 text-left text-xs text-text-main transition-colors hover:bg-surface-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500/50 sm:text-sm"
        >
          <span>{o.label}</span>
          {#if value === o.value}
            <span class="material-symbols-outlined text-[16px] text-brand-500" aria-hidden="true">check</span>
          {/if}
        </button>
      {/each}

      {#if showCustom}
        <div class="mt-1 border-t border-border-subtle px-3 pt-2 pb-1">
          <label for="custom-period" class="text-[11px] font-medium text-text-muted">Custom window</label>
          <div class="mt-1.5 flex items-center gap-1.5">
            <Input
              id="custom-period"
              type="text"
              size="sm"
              placeholder="14d"
              bind:value={customInput}
              onkeydown={(e) => e.key === 'Enter' && applyCustom()}
              class="min-w-0 flex-1"
              inputClass="font-code {customError ? 'ring-1 ring-red-500 border-red-500/40' : ''}"
            />
            <Button variant="primary" size="sm" onclick={applyCustom} class="shrink-0">
              Set
            </Button>
          </div>
          {#if customError}
            <p id="period-custom-error" class="mt-1.5 text-[11px] text-red-600 dark:text-red-400" role="alert">
              {customError}
            </p>
          {:else}
            <p class="mt-1.5 text-[11px] text-text-muted">Days or hours, for example 14d or 12h.</p>
          {/if}
        </div>
      {/if}
    </div>
  {/if}

  {#if busy}
    <span class="h-2 w-2 animate-ping rounded-full bg-brand-500" aria-hidden="true"></span>
  {/if}
</div>