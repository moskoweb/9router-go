<script lang="ts">
  // Extracted from ProviderDetailView.svelte: the whole "Connections" card —
  // header toolbar (delete selected / apply proxy / test one-by-one / round
  // robin / custom headers), the one-by-one summary, the display-sort
  // control, select-all + email-privacy toggle, the Active/Error/Banned tabs,
  // the connection list (one ConnectionRow per entry) and the bottom Add
  // button row. The parent still owns every piece of cross-row and toolbar
  // state; this component is the card's markup plus the small per-row @const
  // computations the list needs.
  import Card from '../../lib/ui/Card.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import SegmentedControl from '../../lib/ui/SegmentedControl.svelte'
  import Select from '../../lib/ui/Select.svelte'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import ConnectionRow from './ConnectionRow.svelte'
  import { formatEmailLabel } from '../../lib/privacy'
  import type { ProviderConnection, ProxyPool, FreebuffSessionStatusResponse, ConnectionSortMode } from '../../api/client'
  import type { ProbeStatus } from './connectionProbe'

  interface CooldownInfo {
    label: string
    title: string
    isExhausted: boolean
    isLock?: boolean
  }

  interface Props {
    selectedConnIds: string[]
    onDeleteSelected: () => void
    providerConnections: ProviderConnection[]
    proxyPools: ProxyPool[]
    onOpenApplyProxy: () => void
    isTestingOneByOne: boolean
    onRunOneByOneTest: () => void
    onStopOneByOneTest: () => void
    isStoppingOneByOne: boolean
    isRoundRobin: boolean
    onToggleRoundRobin: () => void
    stickyLimit: string
    onStickyLimitInput: (v: string) => void
    onStickyLimitChange: () => void
    onOpenHeaderOverrides: () => void
    oneByOneSummary: { total: number; completed: number; passed: number; failed: number; stopped: boolean } | null
    oneByOneCurrentId: string | null
    emailPrivacy: { subscribe: (fn: (v: boolean) => void) => () => void; toggle: () => void }
    displaySortModeOptions: { value: ConnectionSortMode; label: string }[]
    displaySortMode: ConnectionSortMode
    onDisplaySortModeChange: (v: ConnectionSortMode) => void
    quotaSortLoading: boolean
    savingConnectionStrategy: boolean
    routingSettingsReady: boolean
    connectionStrategyNotice: string
    isAllSelected: boolean
    onToggleSelectAll: () => void
    connTab: 'active' | 'error' | 'banned'
    onSelectTab: (tab: 'active' | 'error' | 'banned') => void
    tabCounts: { active: number; error: number; banned: number }
    tabConnections: ProviderConnection[]
    isOAuth: boolean
    hasDualAuthModes: boolean
    oauthButtonLabel: string
    apiKeyButtonLabel: string
    providerId: string
    startFreebuffFlow: () => void
    isAuthorizingFreebuff: boolean
    onAddConnectionClick: () => void
    onOpenAddKeyModal: () => void
    isCompatibleNode: boolean
    isLeaseProvider: boolean
    onLeaseConnect: () => void
    isLeaseConnecting: boolean
    leaseError: string
    onOpenExportKeys: () => void
    onOpenShareProvider: () => void
    tabMatches: (c: ProviderConnection) => boolean
    getCooldownInfo: (c: ProviderConnection) => CooldownInfo | null
    isFreebuff: boolean
    freebuffSessions: Record<string, FreebuffSessionStatusResponse>
    isDeepSeekWeb: boolean
    renewingConnId: string | null
    reorderingConnId: string | null
    activeProxyDropdownId: string | null
    dropdownPos: { top: number; right: number }
    updatingProxyConnId: string | null
    secondaryConnLabel: (c: ProviderConnection) => string
    onToggleSelect: (id: string) => void
    onSwapPriority: (idx: number, delta: -1 | 1) => void
    onToggleProxyDropdown: (connId: string, rect: DOMRect) => void
    onCloseProxyDropdown: () => void
    onAssignProxyPool: (conn: ProviderConnection, poolId: string | null) => void
    onSelectFreebuffAccount: (connId: string) => void
    onRefreshOneConnection: (conn: ProviderConnection) => void
    onRenewDeepSeekCredential: (conn: ProviderConnection) => void
    onOpenEditConnection: (conn: ProviderConnection) => void
    onOpenAppeal: (url: string) => void
    onDeleteConnection: (conn: ProviderConnection) => void
    onToggleConnectionActive: (conn: ProviderConnection) => void
    // One-by-one row status map keyed by connection id.
    oneByOneStatuses: Record<string, ProbeStatus>
  }

  let {
    selectedConnIds,
    onDeleteSelected,
    providerConnections,
    proxyPools,
    onOpenApplyProxy,
    isTestingOneByOne,
    onRunOneByOneTest,
    onStopOneByOneTest,
    isStoppingOneByOne,
    isRoundRobin,
    onToggleRoundRobin,
    stickyLimit,
    onStickyLimitInput,
    onStickyLimitChange,
    onOpenHeaderOverrides,
    oneByOneSummary,
    oneByOneCurrentId,
    emailPrivacy,
    displaySortModeOptions,
    displaySortMode,
    onDisplaySortModeChange,
    quotaSortLoading,
    savingConnectionStrategy,
    routingSettingsReady,
    connectionStrategyNotice,
    isAllSelected,
    onToggleSelectAll,
    connTab,
    onSelectTab,
    tabCounts,
    tabConnections,
    isOAuth,
    hasDualAuthModes,
    oauthButtonLabel,
    apiKeyButtonLabel,
    providerId,
    startFreebuffFlow,
    isAuthorizingFreebuff,
    onAddConnectionClick,
    onOpenAddKeyModal,
    isCompatibleNode,
    isLeaseProvider,
    onLeaseConnect,
    isLeaseConnecting,
    leaseError,
    onOpenExportKeys,
    onOpenShareProvider,
    tabMatches,
    getCooldownInfo,
    isFreebuff,
    freebuffSessions,
    isDeepSeekWeb,
    renewingConnId,
    reorderingConnId,
    activeProxyDropdownId,
    dropdownPos,
    updatingProxyConnId,
    secondaryConnLabel,
    onToggleSelect,
    onSwapPriority,
    onToggleProxyDropdown,
    onCloseProxyDropdown,
    onAssignProxyPool,
    onSelectFreebuffAccount,
    onRefreshOneConnection,
    onRenewDeepSeekCredential,
    onOpenEditConnection,
    onOpenAppeal,
    onDeleteConnection,
    onToggleConnectionActive,
    oneByOneStatuses
  }: Props = $props()

  let emailPrivacyValue = $state(false)
  $effect(() => emailPrivacy.subscribe((v) => (emailPrivacyValue = v)))
</script>

<!-- 3. Connections Card -->
<Card>
  <!-- Header -->
  <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <h2 class="text-lg font-semibold text-text-main">Connections</h2>
    <div class="flex min-w-0 flex-wrap items-center gap-2">
      {#if selectedConnIds.length > 0}
        <Button variant="danger-soft" size="sm" icon="delete" onclick={onDeleteSelected}>
          Delete Selected ({selectedConnIds.length})
        </Button>
      {/if}

      {#if providerConnections.length > 0 && proxyPools.length > 0}
        <Button variant="secondary" size="sm" icon="lan" onclick={onOpenApplyProxy}>
          Apply Proxy
        </Button>
      {/if}

      {#if providerConnections.length > 0}
        <Button
          variant="secondary"
          size="sm"
          icon={isTestingOneByOne ? '' : 'sync'}
          onclick={onRunOneByOneTest}
          disabled={isTestingOneByOne}
        >
          {#if isTestingOneByOne}
            <span class="material-symbols-outlined text-[18px] animate-spin text-primary">sync</span>
          {/if}
          {isTestingOneByOne ? 'Testing Connection One-by-One...' : 'Test Connection One-by-One'}
        </Button>
      {/if}

      {#if isTestingOneByOne}
        <Button variant="ghost" size="sm" icon="stop" onclick={onStopOneByOneTest} disabled={isStoppingOneByOne}>
          {isStoppingOneByOne ? 'Stopping...' : 'Stop'}
        </Button>
      {/if}

      {#if providerConnections.length > 0}
        <div class="flex w-56 max-w-full items-center gap-2" title="Set the routing order for this provider’s connections.">
          <Select
            value={routingSettingsReady ? displaySortMode : ''}
            placeholder="Routing order"
            size="sm"
            ariaLabel="Connection routing order"
            disabled={!routingSettingsReady || savingConnectionStrategy}
            options={displaySortModeOptions}
            onChange={(v) => onDisplaySortModeChange(v as ConnectionSortMode)}
          />
          {#if quotaSortLoading}
            <span role="status" aria-label="Sorting connections" class="material-symbols-outlined text-sm animate-spin text-text-muted">progress_activity</span>
          {/if}
        </div>
      {/if}
    </div>
  </div>
  {#if connectionStrategyNotice}
    <p role="status" class="mb-2 text-xs text-text-muted">{connectionStrategyNotice}</p>
  {/if}
  <details class="mb-3 rounded-lg bg-surface-2/50 px-3">
    <summary class="min-h-8 w-fit cursor-pointer py-1.5 text-xs font-medium text-text-muted hover:text-text-main">
      Connection settings
    </summary>
    <div class="flex flex-wrap items-center gap-2 pb-2">
        <span class="text-xs text-text-muted font-medium">Round Robin</span>
        <Toggle checked={isRoundRobin} disabled={!routingSettingsReady || savingConnectionStrategy} label="Toggle Round Robin" onChange={onToggleRoundRobin} />
        {#if isRoundRobin}
          <div class="flex items-center gap-1.5">
            <span class="text-xs text-text-muted">Sticky limit</span>
            <input
              type="number"
              aria-label="Sticky limit"
              disabled={!routingSettingsReady || savingConnectionStrategy}
              min="1"
              value={stickyLimit}
              oninput={(e) => onStickyLimitInput(e.currentTarget.value)}
              onchange={onStickyLimitChange}
              placeholder="1"
              class="w-14 px-2 py-1 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary"
            />
          </div>
        {/if}

        <Button variant="ghost" size="sm" icon="tune" onclick={onOpenHeaderOverrides}>
          Custom headers
        </Button>
    </div>
  </details>

  <!-- One-by-One summary (upstream parity) -->
  {#if oneByOneSummary}
    <div class="mb-4 rounded-lg border border-black/10 bg-black/[0.02] px-3 py-2 text-xs text-text-muted dark:border-white/10 dark:bg-white/[0.03]">
      <div class="flex flex-wrap items-center gap-3">
        <span>Total: {oneByOneSummary.total}</span>
        <span>Completed: {oneByOneSummary.completed}</span>
        <span>Passed: {oneByOneSummary.passed}</span>
        <span>Failed: {oneByOneSummary.failed}</span>
        {#if oneByOneSummary.stopped}
          <span class="text-amber-600 dark:text-amber-400">Stopped</span>
        {/if}
        {#if isTestingOneByOne && oneByOneCurrentId}
          <span>
            Running: {formatEmailLabel(providerConnections.find((conn) => conn.id === oneByOneCurrentId)?.name || oneByOneCurrentId, emailPrivacyValue)}
          </span>
        {/if}
      </div>
    </div>
  {/if}

  {#if providerConnections.length > 0}
    <div class="mb-3">
      <SegmentedControl
        value={connTab}
        ariaLabel="Connection status"
        options={[
          { value: 'active', label: `Active ${tabCounts.active}` },
          { value: 'error', label: `Error ${tabCounts.error}` },
          { value: 'banned', label: `Banned ${tabCounts.banned}` }
        ]}
        onChange={(value) => onSelectTab(value as Props['connTab'])}
      />
    </div>
  {/if}

  <!-- Select All Checkbox & Sensor Email Toggle -->
  {#if providerConnections.length > 0}
    <div class="mb-3 flex items-center justify-between gap-2 border-b border-black/[0.03] pb-2 dark:border-white/[0.03]">
      <label class="flex cursor-pointer items-center gap-1.5 text-xs text-text-muted hover:text-primary">
        <input
          type="checkbox"
          checked={isAllSelected}
          onchange={onToggleSelectAll}
          class="h-3.5 w-3.5 rounded border-border text-primary focus:ring-primary cursor-pointer"
        />
        Select All
      </label>

      <!-- Sensor Email Toggle Button. Kept as a raw <button> (not
           Button.svelte): this needs aria-pressed for its toggle semantics
           and Button.svelte does not forward unlisted attributes to the
           underlying element -- same reasoning as MediaProviderDetail.svelte's
           identical email-privacy toggle. -->
      <button
        type="button"
        onclick={() => emailPrivacy.toggle()}
        aria-pressed={emailPrivacyValue}
        class="flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs transition-colors cursor-pointer {emailPrivacyValue ? 'border-brand-500/40 bg-brand-500/10 text-brand-500 font-medium' : 'border-border-subtle bg-surface text-text-muted hover:text-text-main hover:bg-surface-2'}"
        title="Hide email addresses"
      >
        <span class="material-symbols-outlined text-[15px]">
          {emailPrivacyValue ? 'visibility_off' : 'visibility'}
        </span>
        <span>Hide emails</span>
      </button>
    </div>
  {/if}

  {#if tabConnections.length === 0}
    <div class="flex items-center gap-3 rounded-lg border border-border-subtle bg-surface-2/50 p-3">
      <span aria-hidden="true" class="inline-flex size-8 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
        <span class="material-symbols-outlined text-[18px]">{isOAuth ? 'lock' : 'key'}</span>
      </span>
      <p class="min-w-0 text-sm text-text-muted">
        {providerConnections.length === 0
          ? 'No connections yet'
          : connTab === 'active'
            ? 'No active connections'
            : connTab === 'error'
              ? 'No connections with errors'
              : 'No banned connections'}
      </p>
    </div>
  {:else}
    <!-- relative z-50: the open row proxy dropdown paints a fixed inset-0
         click-away backdrop over the whole viewport, which otherwise swallows
         the first click on any priority chevron. -->
    <div class="relative z-50 flex min-w-0 flex-col divide-y divide-black/[0.03] dark:divide-white/[0.03] max-h-[500px] overflow-y-auto pr-1">
      {#each tabConnections as conn, idx (conn.id)}
        {@const isFirst = idx === 0}
        {@const isLast = idx === providerConnections.length - 1}
        {@const isSelected = selectedConnIds.includes(conn.id)}
        {@const status = oneByOneStatuses[conn.id]}
        {@const cooldownInfo = getCooldownInfo(conn)}
        {#if tabMatches(conn)}
          <ConnectionRow
            {conn}
            {idx}
            {isFirst}
            {isLast}
            {isSelected}
            {status}
            {cooldownInfo}
            {providerId}
            {isFreebuff}
            {freebuffSessions}
            {isDeepSeekWeb}
            {renewingConnId}
            {isTestingOneByOne}
            {reorderingConnId}
            {displaySortMode}
            {proxyPools}
            {activeProxyDropdownId}
            {dropdownPos}
            {updatingProxyConnId}
            {secondaryConnLabel}
            onToggleSelect={onToggleSelect}
            onSwapPriority={onSwapPriority}
            onToggleProxyDropdown={onToggleProxyDropdown}
            onCloseProxyDropdown={onCloseProxyDropdown}
            onAssignProxyPool={onAssignProxyPool}
            onSelectFreebuffAccount={onSelectFreebuffAccount}
            onRefreshOneConnection={onRefreshOneConnection}
            onRenewDeepSeekCredential={onRenewDeepSeekCredential}
            onOpenEditConnection={onOpenEditConnection}
            onOpenAppeal={onOpenAppeal}
            onDeleteConnection={onDeleteConnection}
            onToggleConnectionActive={onToggleConnectionActive}
          />
        {/if}
      {/each}
    </div>
  {/if}

  <!-- Bottom Add Button (upstream: compatible nodes add keys only via the details card) -->
  {#if !isCompatibleNode || providerConnections.length === 0}
  <div class="mt-4 flex flex-wrap items-center gap-2">
    {#if providerId === 'freebuff'}
      <Button variant="primary" size="sm" icon="vpn_key" onclick={startFreebuffFlow} disabled={isAuthorizingFreebuff}>
        {isAuthorizingFreebuff ? 'Polling Authorization...' : 'Authorize Freebuff CLI'}
      </Button>
    {:else if providerId === 'kiro'}
      <Button variant="primary" size="sm" icon="login" onclick={onAddConnectionClick}>
        Connect Kiro
      </Button>
    {:else if (providerId === 'antigravity' || providerId === 'agy-acp') && providerConnections.length === 0}
      <Button variant="primary" size="sm" icon="login" onclick={onAddConnectionClick}>
        Connect Google Account
      </Button>
    {:else if isLeaseProvider}
      <Button variant="secondary" size="sm" icon="login" onclick={onAddConnectionClick}>
        Sign In
      </Button>
      <Button
        variant="primary"
        size="sm"
        icon="desktop_windows"
        onclick={onLeaseConnect}
        disabled={isLeaseConnecting}
        title="Borrow the signed-in MiniMax Code desktop app's login — no second sign-in, refresh stays with the desktop app"

      >
        {isLeaseConnecting ? 'Connecting...' : 'Use Desktop App'}
      </Button>
      {#if leaseError}
        <p class="w-full text-xs text-error break-words">{leaseError}</p>
      {/if}
    {:else if hasDualAuthModes}
      <Button variant="secondary" size="sm" icon="lock" onclick={onAddConnectionClick}>
        {oauthButtonLabel}
      </Button>
      <Button variant="primary" size="sm" icon="key" onclick={onOpenAddKeyModal}>
        {apiKeyButtonLabel}
      </Button>
    {:else}
      <Button variant="primary" size="sm" icon="add" onclick={onAddConnectionClick}>
        {isCompatibleNode ? 'Add API Key' : 'Add Connection'}
      </Button>
    {/if}
    {#if providerConnections.length > 0}
      <Button variant="secondary" size="sm" icon="download" onclick={onOpenExportKeys}>
        Export Keys
      </Button>
      <Button variant="secondary" size="sm" icon="link" onclick={onOpenShareProvider}>
        Share
      </Button>
    {/if}
  </div>
  {/if}
</Card>
