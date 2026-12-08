<script lang="ts">
  // Port of Next.js ProviderLimits/QuotaTable.js for the Go dashboard.
  import {
    formatResetTime,
    formatResetTimeDisplay,
    getRemainingPercentage,
    type NormalizedQuota,
  } from './types'
  import Button from '../../lib/ui/Button.svelte'
  import IconButton from '../../lib/ui/IconButton.svelte'

  interface Props {
    quotas?: NormalizedQuota[]
    compact?: boolean
    sortMode?: 'default' | 'remaining-asc' | 'remaining-desc'
    showSortLabel?: boolean
    onHideQuota?: ((quota: NormalizedQuota) => void) | null
  }

  let {
    quotas = [],
    compact = false,
    sortMode = 'default',
    showSortLabel = false,
    onHideQuota = null,
  }: Props = $props()

  const PAGE_SIZE = 10

  let page = $state(1)

  // `remainingPct` is the *rendered* share (0-100, or null when the row says
  // nothing). It is a separate field from the raw `remaining` the provider
  // reported, because those two are not the same number — upstream overwrites
  // one with the other, and here the raw value must survive for the hide
  // action while the percentage drives the bar, the colour and the sort.
  interface RowQuota extends NormalizedQuota {
    index: number
    remainingPct: number | null
  }

  let normalizedQuotas = $derived<RowQuota[]>(
    quotas.map((quota, index) => ({
      ...quota,
      index,
      remainingPct: getRemainingPercentage(quota),
    })),
  )

  // An unknown row sorts as -1, below every real reading (upstream parity), so
  // it never displaces a row whose percentage is actually known.
  let sortedQuotas = $derived.by<RowQuota[]>(() => {
    if (sortMode === 'remaining-asc') {
      return [...normalizedQuotas].sort(
        (a, b) => (a.remainingPct ?? -1) - (b.remainingPct ?? -1) || a.name.localeCompare(b.name),
      )
    }
    if (sortMode === 'remaining-desc') {
      return [...normalizedQuotas].sort(
        (a, b) => (b.remainingPct ?? -1) - (a.remainingPct ?? -1) || a.name.localeCompare(b.name),
      )
    }
    return normalizedQuotas
  })

  let totalPages = $derived(Math.max(1, Math.ceil(sortedQuotas.length / PAGE_SIZE)))

  $effect(() => {
    // Reset to first page when the data or sort changes
    void sortMode
    void quotas
    page = 1
  })

  $effect(() => {
    if (page > totalPages) page = totalPages
  })

  // Mapped onto this project's status tokens (index.css §6.C): unknown is
  // neutral surface text/fill rather than a status color, >70% remaining is
  // `success`, 30-70% is `warning`, below that is `danger` — the same
  // three-state semantics Badge.svelte's tone prop already encodes elsewhere
  // in the dashboard, just expressed as raw utility classes here since this
  // is a progress bar fill + text pairing, not a pill.
  function colorClassesFor(remaining: number | null) {
    // Unknown reads neutral, not danger: a quota with no reading is not a
    // drained quota, and danger would report an alarm that does not exist.
    if (remaining === null || !Number.isFinite(remaining)) {
      return {
        text: 'text-text-muted',
        bg: 'bg-surface-3',
        bgLight: 'bg-surface-3/40',
        emoji: '⚪',
      }
    }
    if (remaining > 70) {
      return {
        text: 'text-success',
        bg: 'bg-success',
        bgLight: 'bg-success/10',
        emoji: '🟢',
      }
    }
    if (remaining >= 30) {
      return {
        text: 'text-warning',
        bg: 'bg-warning',
        bgLight: 'bg-warning/10',
        emoji: '🟡',
      }
    }
    return {
      text: 'text-danger',
      bg: 'bg-danger',
      bgLight: 'bg-danger/10',
      emoji: '🔴',
    }
  }

  const cellPad = $derived(compact ? 'py-1 px-1.5' : 'py-2 px-3')
  const nameText = $derived(compact ? 'text-[11px]' : 'text-sm')
  const resetPrimary = $derived(compact ? 'text-[11px]' : 'text-sm')
  const resetSecondary = $derived(compact ? 'text-[10px] leading-tight' : 'text-xs')

  function fmtNum(n?: number): string {
    return (n || 0).toLocaleString()
  }
</script>

{#if quotas && quotas.length > 0}
  <div class="space-y-2">
    <div class="flex items-center justify-between gap-2">
      <div class="text-[10px] text-text-muted">
        {sortedQuotas.length} quota{sortedQuotas.length > 1 ? 's' : ''}
      </div>
      {#if showSortLabel}
        <div
          class="rounded-md border border-border-subtle bg-surface-2 px-2 py-1 text-[10px] text-text-muted"
        >
          Sorted by account remaining
        </div>
      {/if}
    </div>

    <div class="space-y-px">
      {#each sortedQuotas.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE) as quota (
        `${quota.name}-${quota.index}`
      )}
        {@const isUnlimited = quota.unlimited === true}
        {@const isCreditBalance = quota.isCreditBalance === true}
        {@const isUnknown = quota.remainingPct === null}
        {@const colors = isCreditBalance
          ? {
              text: 'text-info',
              bg: 'bg-info',
              bgLight: 'bg-info/10',
              emoji: '💰',
            }
          : colorClassesFor((quota.colorPercentage as number | undefined) ?? quota.remainingPct)}
        {@const countdown = formatResetTime(quota.resetAt)}
        {@const resetDisplay = (quota.emptyMessage as string | undefined) || formatResetTimeDisplay(quota.resetAt)}
        {@const recurring = quota.recurring !== false}
        {@const countdownLabel = recurring ? `in ${countdown}` : `expires in ${countdown}`}

        <div
          class="flex flex-col sm:flex-row items-start sm:items-center gap-2 border-b border-border-subtle/60 hover:bg-surface-2/60 transition-colors {cellPad}"
        >
          <!-- Name -->
          <div class="flex w-full sm:w-36 min-w-0 items-center gap-1.5">
            <span class="text-[10px] shrink-0">{colors.emoji}</span>
            <span class="{nameText} font-medium text-text-main truncate">
              {quota.name}
            </span>
          </div>

          <!-- Progress + used/total -->
          <div class="min-w-0 w-full sm:flex-1 {compact ? 'space-y-1' : 'space-y-1.5'}">
            {#if !isUnlimited && !isCreditBalance && !isUnknown}
              <div
                class="{compact ? 'h-1' : 'h-1.5'} rounded-full overflow-hidden border {colors.bgLight} {quota.remainingPct ===
                0
                  ? 'border-border-subtle'
                  : 'border-transparent'}"
              >
                <div
                  class="h-full transition-all duration-300 {colors.bg}"
                  style:width="{Math.min(quota.remainingPct ?? 0, 100)}%"
                ></div>
              </div>
            {/if}

            <div
              class="flex items-center justify-between gap-1 min-w-0 {compact
                ? 'text-[10px]'
                : 'text-xs'}"
            >
              <span
                class="text-text-muted truncate"
                title={isUnlimited
                  ? `${fmtNum(quota.used)} used · Unlimited`
                  : isCreditBalance
                    ? `Credit balance: ${(quota.total || 0).toFixed(2)} ${quota.currency || ''}`
                    : `${fmtNum(quota.used)} / ${(quota.total || 0) > 0 ? fmtNum(quota.total) : '∞'}`}
              >
                {isUnlimited
                  ? `${fmtNum(quota.used)} used · Unlimited`
                  : isCreditBalance
                    ? `Credit: ${(quota.total || 0).toFixed(2)} ${quota.currency || ''}`
                    : `${fmtNum(quota.used)} / ${(quota.total || 0) > 0 ? fmtNum(quota.total) : '∞'}`}
              </span>
              <span
                class="font-medium shrink-0 {isUnlimited
                  ? 'text-success'
                  : isCreditBalance
                    ? 'text-info'
                    : colors.text}"
              >
                {isUnlimited ? 'Unlimited' : isCreditBalance ? '' : isUnknown ? '—' : `${quota.remainingPct}%`}
              </span>
            </div>
          </div>

          <!-- Reset time -->
          <div class="min-w-0 w-full sm:w-auto shrink">
            {#if countdown !== '-' || resetDisplay}
              {#if compact}
                <div
                  class="{resetPrimary} text-text-main font-medium truncate"
                  title={resetDisplay || ''}
                >
                  {countdown !== '-' ? countdownLabel : resetDisplay}
                </div>
              {:else}
                <div class="min-w-0 space-y-0.5">
                  {#if countdown !== '-'}
                    <div class="{resetPrimary} text-text-main font-medium truncate">
                      {countdownLabel}
                    </div>
                  {/if}
                  {#if resetDisplay}
                    <div class="{resetSecondary} text-text-muted truncate">
                      {resetDisplay}
                    </div>
                  {/if}
                </div>
              {/if}
            {:else}
              <!-- No timestamp and no countdown: the provider did not say when
                   this window resets. "N/A" read as "not applicable", which is
                   a different claim from "the reset time is missing". -->
              <div class="{resetPrimary} text-text-muted italic">Reset time unknown</div>
            {/if}
          </div>

          <!-- Hide action -->
          {#if typeof onHideQuota === 'function'}
            <IconButton
              icon="visibility_off"
              label="Hide quota {quota.name}"
              size="sm"
              title="Hide this quota row"
              onclick={() => onHideQuota?.(quota)}
              class="shrink-0"
            />
          {/if}
        </div>
      {/each}
    </div>

    {#if totalPages > 1}
      <div class="rounded-md border border-border-subtle bg-surface-2 px-2 py-1.5">
        <div class="flex items-center justify-between gap-2 text-[10px] text-text-muted">
          <span>
            Showing {(page - 1) * PAGE_SIZE + 1}-{Math.min(page * PAGE_SIZE, sortedQuotas.length)}
            of {sortedQuotas.length}
          </span>
          <span>
            Page {page} / {totalPages}
          </span>
        </div>
        <div class="mt-1.5 flex items-center justify-end gap-1">
          <Button variant="outline" size="sm" onclick={() => (page = Math.max(1, page - 1))} disabled={page === 1} class="!h-6 !text-[10px]">
            Prev
          </Button>
          <Button variant="outline" size="sm" onclick={() => (page = Math.min(totalPages, page + 1))} disabled={page === totalPages} class="!h-6 !text-[10px]">
            Next
          </Button>
        </div>
      </div>
    {/if}
  </div>
{/if}
