<script lang="ts">
  // Extracted from ProviderDetailView.svelte: the "Apply Proxy" modal — rotate
  // one-to-one across active pools, unbind all, or filter and pick a single
  // pool. Pure presentational — the parent owns the bulk-apply state (done
  // count, abort flag) and every handler.
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Input from '../../lib/ui/Input.svelte'
  import type { ProxyPool } from '../../api/client'

  interface Props {
    isOpen: boolean
    onClose: () => void
    connectionCount: number
    isApplyingProxy: boolean
    activeProxyPoolsCount: number
    onApplyProxyRotate: () => void
    onApplyProxyPool: (poolId: string | null) => void
    proxyPoolSearch: string
    onProxyPoolSearchInput: (v: string) => void
    filteredProxyPools: ProxyPool[]
    proxyPoolsCount: number
    applyProxyDone: number
  }

  let {
    isOpen,
    onClose,
    connectionCount,
    isApplyingProxy,
    activeProxyPoolsCount,
    onApplyProxyRotate,
    onApplyProxyPool,
    proxyPoolSearch,
    onProxyPoolSearchInput,
    filteredProxyPools,
    proxyPoolsCount,
    applyProxyDone
  }: Props = $props()
</script>

<!-- 3. Apply Proxy Modal -->
<Modal {isOpen} {onClose} title={`Apply Proxy (${connectionCount} connections)`} size="lg">
      <!-- Modal's own body already scrolls (max-h-[calc(85vh-100px)] overflow-y-auto),
           so the pool list rides that instead of a second nested scroll region. -->
      <!-- The rotate/unbind/per-pool picks below are kept as raw <button>s
           (not Button): each is a two-line card (icon + title + description),
           and Button's fixed single-row height scale cannot fit that without
           an !important size override, which the design system forbids
           (AGENTS.md §6.I.2) -- same reasoning as OAuthConnectModal's Kiro
           method picker. -->
      <div class="space-y-2">
        <button
          type="button"
          onclick={onApplyProxyRotate}
          disabled={isApplyingProxy || activeProxyPoolsCount === 0}
          class="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left border border-border hover:bg-surface-2 transition-colors disabled:opacity-50 cursor-pointer"
        >
          <span class="material-symbols-outlined text-primary text-lg">sync_alt</span>
          <div>
            <div class="text-xs font-medium text-text-main">One-to-one (rotate)</div>
            <div class="text-xs text-text-muted">Distribute active proxy pools round-robin</div>
          </div>
        </button>

        <button
          type="button"
          onclick={() => onApplyProxyPool(null)}
          disabled={isApplyingProxy}
          class="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left border border-border hover:bg-surface-2 transition-colors cursor-pointer"
        >
          <span class="material-symbols-outlined text-red-500 text-lg">link_off</span>
          <div>
            <div class="text-xs font-medium text-text-main">None (unbind all)</div>
            <div class="text-xs text-text-muted">Remove proxy pool from connections</div>
          </div>
        </button>

        <Input
          type="search"
          value={proxyPoolSearch}
          oninput={(e) => onProxyPoolSearchInput((e.currentTarget as HTMLInputElement).value)}
          placeholder="Filter {proxyPoolsCount} pools by name or URL"
          disabled={isApplyingProxy}
          size="sm"
          ariaLabel="Filter proxy pools by name or URL"
        />

        {#each filteredProxyPools as pool}
          <button
            type="button"
            onclick={() => onApplyProxyPool(pool.id)}
            disabled={isApplyingProxy || !pool.isActive}
            class="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left border border-border hover:bg-surface-2 transition-colors disabled:cursor-not-allowed disabled:opacity-50 cursor-pointer"
          >
            <span class="material-symbols-outlined text-text-muted text-lg">lan</span>
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <div class="text-xs font-medium text-text-main truncate">{pool.name}</div>
                {#if !pool.isActive}
                  <span class="text-[10px] text-text-muted">(inactive)</span>
                {/if}
              </div>
              <div class="text-xs text-text-muted break-all sm:truncate">{pool.proxyUrl}</div>
            </div>
          </button>
        {:else}
          <p class="py-6 text-center text-xs text-text-muted">No proxy pool matches “{proxyPoolSearch}”.</p>
        {/each}
      </div>
  {#snippet footer()}
    <p class="mr-auto text-xs text-text-muted" aria-live="polite">
      {#if isApplyingProxy}
        Applying {applyProxyDone} / {connectionCount}…
      {:else}
        {filteredProxyPools.length} of {proxyPoolsCount} pools
      {/if}
    </p>
    <Button variant="secondary" size="sm" onclick={onClose}>
      {isApplyingProxy ? 'Stop' : 'Cancel'}
    </Button>
  {/snippet}
</Modal>
