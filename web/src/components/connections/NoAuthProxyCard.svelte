<script lang="ts">
  // Extracted from ProviderDetailView.svelte: the "Free Provider" card shown
  // for a no-auth provider (NoAuthProxyCard upstream parity) — proxy pool
  // selector, rotation strategy and the custom-headers shortcut. Pure
  // presentational — the parent owns the proxy/rotation state and the save
  // handler.
  import Card from '../../lib/ui/Card.svelte'
  import Select from '../../lib/ui/Select.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import SegmentedControl from '../../lib/ui/SegmentedControl.svelte'
  import type { ProxyPool } from '../../api/client'

  type RotateStrategy = 'none' | 'round-robin' | 'random'

  interface Props {
    savedFreeProxy: boolean
    freeProxyPoolId: string
    isSavingFreeProxy: boolean
    freeRotateStrategy: RotateStrategy
    activeProxyPools: ProxyPool[]
    onFreeProxyChange: (newPool: string, newRotate: RotateStrategy) => void
    onOpenHeaderOverrides: () => void
  }

  let {
    savedFreeProxy,
    freeProxyPoolId,
    isSavingFreeProxy,
    freeRotateStrategy,
    activeProxyPools,
    onFreeProxyChange,
    onOpenHeaderOverrides
  }: Props = $props()
</script>

<!-- Free Provider: NoAuthProxyCard -->
<Card>
<div class="flex flex-col gap-4">
  <div class="flex items-start gap-3">
    <span class="material-symbols-outlined text-[20px] text-primary mt-0.5">lock_open</span>
    <div class="flex-1 min-w-0">
      <p class="text-sm font-medium text-text-main">No authentication required</p>
      <p class="text-xs text-text-muted mt-0.5">
        This provider is ready to use. Optionally route requests through a proxy pool to bypass IP-based limits.
      </p>
    </div>
    {#if savedFreeProxy}
      <span class="px-2 py-0.5 rounded text-xs bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30">
        Saved
      </span>
    {/if}
  </div>

  <!-- Proxy Pool Selector -->
  <div class="flex flex-col gap-1.5">
    <label for="free-proxy-pool" class="text-sm font-medium text-text-main">Proxy Pool</label>
    <Select
      value={freeProxyPoolId}
      size="sm"
      disabled={isSavingFreeProxy || freeRotateStrategy !== 'none'}
      ariaLabel="Proxy Pool"
      options={[
        { value: 'none', label: 'None (direct)' },
        ...activeProxyPools.map((pool) => ({ value: pool.id, label: pool.name })),
      ]}
      onChange={(next: string) => onFreeProxyChange(next, freeRotateStrategy)}
    />
    {#if freeRotateStrategy !== 'none'}
      <p class="text-xs text-text-muted">
        Pool selector is ignored when rotation is active — all active pools are used.
      </p>
    {/if}
  </div>

  <!-- Rotation Strategy -->
  <div class="flex flex-col gap-1.5">
    <span class="text-sm font-medium text-text-main">Rotation Strategy</span>
    <SegmentedControl
      value={freeRotateStrategy}
      ariaLabel="Rotation Strategy"
      options={[
        { value: 'none', label: 'None (single pool)' },
        { value: 'round-robin', label: 'Round-robin', disabled: activeProxyPools.length < 2 },
        { value: 'random', label: 'Random', disabled: activeProxyPools.length < 2 },
      ]}
      onChange={(v) => onFreeProxyChange(freeProxyPoolId, v as RotateStrategy)}
    />
    {#if activeProxyPools.length < 2}
      <p class="text-xs text-text-muted">
        Need at least 2 active proxy pools for rotation.
      </p>
    {/if}
  </div>

  <!-- A no-auth provider sends requests too, so its outbound headers are
       just as fixable as an authenticated provider's. This is a deliberate
       fork-side addition, not upstream parity: at decolua/9router
       5ae63d22, CustomConfigCard.js returns null when the provider has no
       registry builtins and no saved override, so a no-auth provider with
       neither shows no card there. The free lanes are exactly where a
       vendor's UA gate bites hardest, so the button is offered here. -->
  <div class="flex items-center gap-2 border-t border-border-subtle pt-4">
    <Button variant="ghost" size="sm" icon="tune" onclick={onOpenHeaderOverrides}>
      Custom headers
    </Button>
    <p class="text-xs text-text-muted">
      Override headers this provider sends upstream.
    </p>
  </div>
</div>
</Card>
