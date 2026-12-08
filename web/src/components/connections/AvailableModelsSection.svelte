<script lang="ts">
  // Extracted from ProviderDetailView.svelte: the "Available Models" card.
  // Two branches share the file because they share so much helper state and
  // never render at the same time: isCompatibleNode picks between the
  // upstream CompatibleModelsSection layout (custom node) and the registered-
  // provider grid. The parent still owns every piece of state — this
  // component is purely the two render branches plus the row-local @const
  // computations that only existed for markup convenience.
  import Select from '../../lib/ui/Select.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Menu from '../../lib/ui/Menu.svelte'
  import MenuItem from '../../lib/ui/MenuItem.svelte'
  import Card from '../../lib/ui/Card.svelte'
  import Input from '../../lib/ui/Input.svelte'
  import ModelSearchBar from './ModelSearchBar.svelte'
  import ModelFilterChips from './ModelFilterChips.svelte'
  import ModelBatchBar from './ModelBatchBar.svelte'
  import DeprecatedBadge from '../../lib/ui/DeprecatedBadge.svelte'
  import IconButton from '../../lib/ui/IconButton.svelte'
  import FreePiAdBanner from './FreePiAdBanner.svelte'
  import FreebuffAdBanner from './FreebuffAdBanner.svelte'
  import FreebuffSessionBanner from './FreebuffSessionBanner.svelte'
  import { formatEmailLabel } from '../../lib/privacy'
  import { getBlockedModelIds } from './modelCheckAll'
  import { formatThinkingOptionLabel } from './providerThinking'
  import type { ModelItem } from './types'
  import type { ModelListFilter, ModelRowView, ModelTestStatus, SelectionState } from './modelListFilter'
  import type { CheckAllSummary } from './modelCheckAll'
  import type {
    ModelCaps,
    ProviderConnection,
    FreebuffSessionStatusResponse,
    FreebuffSessionSwitchResponse,
  } from '../../api/client'

  interface CompatibleRow {
    id: string
    source: 'custom' | 'legacyAlias'
    alias?: string
    addedAt?: number
    kind?: string
  }

  interface Props {
    isCompatibleNode: boolean
    isAnthropicCompatibleNode: boolean
    providerId: string
    providerThinkingLevels: string[] | null | undefined
    thinkingLevel: string
    onThinkingChange: (val: string) => void
    emailPrivacy: { subscribe: (fn: (v: boolean) => void) => () => void }

    // Compatible-node branch
    newCompatibleModel: string
    onNewCompatibleModelInput: (value: string) => void
    newCompatibleModelsPlan: { ids: string[]; duplicates: string[]; invalid: string[] }
    isAddingCompatibleModel: boolean
    onAddCompatibleModel: () => void
    canImportCompatible: boolean
    isImportingCompatibleModels: boolean
    onImportCompatibleModels: (freeOnly: boolean) => void
    compatibleRows: CompatibleRow[]
    compatibleTestAllRunning: boolean
    compatibleTestSummary: { total: number }
    onTestAllCompatibleModels: () => void
    isRemovingCompatibleModels: boolean
    onRemoveAllCompatibleModels: () => void
    onAutoDisableDeadModels: () => void
    filteredRows: ModelRowView[]
    modelListFilter: ModelListFilter
    onModelListFilterChange: (f: ModelListFilter) => void
    availableCaps: { thinking: boolean; vision: boolean; search: boolean; free: boolean; jailbreak: boolean }
    currentSelection: SelectionState
    selectedRowsHaveCustom: boolean
    onToolbarToggleAll: () => void
    onTestSelectedCompatibleModels: () => void
    onTestSelectedModels: () => void
    onDisableSelectedModels: () => void
    onEnableSelectedModels: () => void
    onDeleteSelectedModels: () => void
    onToolbarClearSelection: () => void
    resolveThinkingSuffix: (modelId: string) => string | null
    displayAlias: () => string
    compatibleTestResults: Record<string, ModelTestStatus>
    compatibleTestErrors: Record<string, string | null>
    compatibleTesting: Record<string, boolean>
    selectedModelIds: Set<string>
    onToggleModelSelected: (modelId: string) => void
    onTestCompatibleModel: (modelId: string) => void
    compatibleTestLatency: Record<string, number>
    onEnableModel: (modelId: string) => void
    onDisableModel: (modelId: string) => void
    onDeleteCompatibleModel: (row: ModelRowView) => void

    // Registered-provider branch
    modelDeprecationCount: number
    onToggleAllModels: () => void
    allDisabled: boolean
    activeModelTestError: string | null
    onDismissModelTestError: () => void
    checkAllSummary: CheckAllSummary | null
    modelTestStatuses: Record<string, ModelTestStatus>
    isCheckingAll: boolean
    onRetryBlockedModels: () => void
    isFreePi: boolean
    freePiConn: ProviderConnection | null
    freePiResetBusy: boolean
    onClearFreePiSession: () => void
    freePiResetResult: string
    isFreebuff: boolean
    targetFreebuffConn: ProviderConnection | null | undefined
    freebuffSession: FreebuffSessionStatusResponse | null
    isLoadingSession: boolean
    sessionExpiresInMin: number | null
    onLoadFreebuffSession: () => void
    visibleModels: ModelItem[]
    onSwitchFreebuffModel: (model: string) => Promise<FreebuffSessionSwitchResponse>
    providerConnections: ProviderConnection[]
    freebuffSessions: Record<string, FreebuffSessionStatusResponse>
    onSelectFreebuffAccount: (connId: string) => void
    gridModels: ModelItem[]
    allAvailableModels: ModelItem[]
    modelCaps: Record<string, ModelCaps>
    modelTestErrors: Record<string, string | null>
    checkIsActiveSession: (modelId: string) => boolean
    copiedModelId: string | null
    onTestModel: (modelId: string) => void
    onCopyModelId: (modelId: string) => void
    onEditCustomModel: (model: ModelItem) => void
    onOpenCapsEditor: (providerId: string, modelId: string) => void
    onDeleteModel: (modelId: string) => void
    onAddModelClick: () => void
    showLiveCatalogImport: boolean
    isImportingLiveCatalogModels: boolean
    onImportLiveCatalogModels: () => void
    isQoderLike: boolean
    isCheckingLatest: boolean
    checkAllProgress: { done: number; total: number }
    onCheckAllModels: () => void
    canListLiveModels: boolean
    onCheckLatestModels: () => void
    isSyncingModels: boolean
    onSyncModelDeprecations: () => void
    latestModels: Array<{ id: string; name?: string }>
    latestError: string | null
    onAddLatestModel: (id: string, name?: string) => void
    suggestedNotAdded: Array<{ id: string; name?: string; contextLength?: number }>
    onSubmitAddCustomModel: (modelId: string) => void
    disabledModelIds: string[]
  }

  let {
    isCompatibleNode,
    isAnthropicCompatibleNode,
    providerId,
    providerThinkingLevels,
    thinkingLevel,
    onThinkingChange,
    emailPrivacy,
    newCompatibleModel,
    onNewCompatibleModelInput,
    newCompatibleModelsPlan,
    isAddingCompatibleModel,
    onAddCompatibleModel,
    canImportCompatible,
    isImportingCompatibleModels,
    onImportCompatibleModels,
    compatibleRows,
    compatibleTestAllRunning,
    compatibleTestSummary,
    onTestAllCompatibleModels,
    isRemovingCompatibleModels,
    onRemoveAllCompatibleModels,
    onAutoDisableDeadModels,
    filteredRows,
    modelListFilter,
    onModelListFilterChange,
    availableCaps,
    currentSelection,
    selectedRowsHaveCustom,
    onToolbarToggleAll,
    onTestSelectedCompatibleModels,
    onTestSelectedModels,
    onDisableSelectedModels,
    onEnableSelectedModels,
    onDeleteSelectedModels,
    onToolbarClearSelection,
    resolveThinkingSuffix,
    displayAlias,
    compatibleTestResults,
    compatibleTestErrors,
    compatibleTesting,
    selectedModelIds,
    onToggleModelSelected,
    onTestCompatibleModel,
    compatibleTestLatency,
    onEnableModel,
    onDisableModel,
    onDeleteCompatibleModel,
    modelDeprecationCount,
    onToggleAllModels,
    allDisabled,
    activeModelTestError,
    onDismissModelTestError,
    checkAllSummary,
    modelTestStatuses,
    isCheckingAll,
    onRetryBlockedModels,
    isFreePi,
    freePiConn,
    freePiResetBusy,
    onClearFreePiSession,
    freePiResetResult,
    isFreebuff,
    targetFreebuffConn,
    freebuffSession,
    isLoadingSession,
    sessionExpiresInMin,
    onLoadFreebuffSession,
    visibleModels,
    onSwitchFreebuffModel,
    providerConnections,
    freebuffSessions,
    onSelectFreebuffAccount,
    gridModels,
    allAvailableModels,
    modelCaps,
    modelTestErrors,
    checkIsActiveSession,
    copiedModelId,
    onTestModel,
    onCopyModelId,
    onEditCustomModel,
    onOpenCapsEditor,
    onDeleteModel,
    onAddModelClick,
    showLiveCatalogImport,
    isImportingLiveCatalogModels,
    onImportLiveCatalogModels,
    isQoderLike,
    isCheckingLatest,
    checkAllProgress,
    onCheckAllModels,
    canListLiveModels,
    onCheckLatestModels,
    isSyncingModels,
    onSyncModelDeprecations,
    latestModels,
    latestError,
    onAddLatestModel,
    suggestedNotAdded,
    onSubmitAddCustomModel,
    disabledModelIds,
  }: Props = $props()

  let emailPrivacyValue = $state(false)
  $effect(() => emailPrivacy.subscribe((v) => (emailPrivacyValue = v)))
</script>

<!-- 4. Models Card: compatible nodes use upstream CompatibleModelsSection layout -->
{#if isCompatibleNode}
<Card>
  <div class="flex flex-col gap-4">
    <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex flex-wrap items-center gap-3">
        <h2 class="text-lg font-semibold">Available Models</h2>
        {#if providerThinkingLevels}
          <span title="Sets per-provider thinking override for requests routed to this provider">
            <Select
              value={thinkingLevel}
              size="sm"
              class="w-auto"
              ariaLabel="Provider thinking mode"
              options={providerThinkingLevels.map((opt) => ({
                value: opt,
                label: `Thinking: ${formatThinkingOptionLabel(opt)}`,
              }))}
              onChange={onThinkingChange}
            />
          </span>
        {/if}
      </div>
    </div>
    <p class="text-sm text-text-muted">
      Add {isAnthropicCompatibleNode ? 'Anthropic' : 'OpenAI'}-compatible models manually or import them from the /models endpoint.
    </p>
    <!-- Row 1: the field and its own button. Row 2: the bulk actions, which
         are a different kind of thing — they act on the whole list, not on
         what was typed — so they get their own line instead of competing
         with the input for width. The two cost notes stay visible under
         row 2: they are warnings about quota and about deleting imported
         work, and hiding them behind a hover means an operator meets the
         consequence only after clicking. -->
    <div class="flex flex-col gap-2 rounded-lg border border-border-subtle bg-surface-2/40 p-2.5">
      <div class="flex flex-wrap items-end gap-2">
        <div class="min-w-[200px] flex-1">
          <Input
            id="new-compatible-model-input"
            label="Model ID"
            type="text"
            size="sm"
            value={newCompatibleModel}
            oninput={(e) => onNewCompatibleModelInput((e.currentTarget as HTMLInputElement).value)}
            onkeydown={(e) => { if (e.key === 'Enter') onAddCompatibleModel() }}
            placeholder={isAnthropicCompatibleNode ? 'claude-3-opus-20240229' : 'gpt-4o — paste a list for several'}
          />
          {#if newCompatibleModelsPlan.ids.length > 1 || newCompatibleModelsPlan.invalid.length > 0}
            <p class="mt-1 text-xs text-text-muted">
              {newCompatibleModelsPlan.ids.length} id{newCompatibleModelsPlan.ids.length === 1 ? '' : 's'} to add
              {#if newCompatibleModelsPlan.duplicates.length > 0}
                · {newCompatibleModelsPlan.duplicates.length} repeated
              {/if}
              {#if newCompatibleModelsPlan.invalid.length > 0}
                · {newCompatibleModelsPlan.invalid.length} rejected (no slash, pipe or quotes in an id)
              {/if}
            </p>
          {/if}
        </div>
        <Button variant="primary" size="sm" icon="add" onclick={onAddCompatibleModel} disabled={!newCompatibleModel.trim() || isAddingCompatibleModel}>
          {isAddingCompatibleModel ? 'Adding...' : 'Add'}
        </Button>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button
          variant="secondary"
          size="sm"
          icon="download"
          onclick={() => onImportCompatibleModels(false)}
          disabled={!canImportCompatible || isImportingCompatibleModels}
          title="Fetch this endpoint's /models into a preview panel; add models one by one from there"
        >
          {isImportingCompatibleModels ? 'Fetching...' : 'Import from /models'}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon="savings"
          onclick={() => onImportCompatibleModels(true)}
          disabled={!canImportCompatible || isImportingCompatibleModels}
          title="Same fetch as Import, but the preview panel only lists the provider's free-tier ids"
        >
          Import free only
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon={compatibleTestAllRunning ? 'progress_activity' : 'science'}
          onclick={onTestAllCompatibleModels}
          disabled={compatibleRows.length === 0 || compatibleTestAllRunning}
          title="Test all sends a real completion per model and consumes account quota"
        >
          {compatibleTestAllRunning ? `Testing ${compatibleTestSummary.total}/${compatibleRows.length}...` : 'Test all models'}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon={isRemovingCompatibleModels ? 'progress_activity' : 'delete_sweep'}
          onclick={onRemoveAllCompatibleModels}
          disabled={compatibleRows.length === 0 || isRemovingCompatibleModels || compatibleTestAllRunning}
          title="Remove all deletes this node's imported models and the aliases pointing at them; models that ship with the build stay"
          class="hover:!border-red-500/40 hover:!bg-red-500/10 hover:!text-red-500"
        >
          {isRemovingCompatibleModels ? 'Removing...' : 'Remove all models'}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon="heart_broken"
          onclick={onAutoDisableDeadModels}
          disabled={compatibleRows.length === 0}
          title="Disable every model whose last probe failed or whose account is in cooldown. They stop appearing in /v1/models and every model picker, and leave the combos they were in."
          class="!border-amber-500/40 !bg-amber-500/10 !text-amber-600 hover:!bg-amber-500/20 dark:!text-amber-400"
        >
          Disable dead models
        </Button>
      </div>
      <p class="text-xs text-text-muted">Test all sends a real completion per model and consumes account quota.</p>
      <p class="text-xs text-text-muted">Remove all deletes this node's imported models and the aliases pointing at them; models that ship with the build stay.</p>
      {#if !canImportCompatible}
        <p class="text-xs text-text-muted">Add a connection to enable importing models.</p>
      {/if}
    </div>
    <!-- Toolbar: search / filter / batch selection over the rows below.
         Same bordered panel as the registered branch, so the two lists
         read as the same control surface rather than two inventions. -->
    <div class="flex flex-col gap-2 rounded-lg border border-border-subtle bg-surface-2/40 p-2.5">
      <ModelSearchBar value={modelListFilter.query} onSearch={(q) => onModelListFilterChange({ ...modelListFilter, query: q })} />
      <ModelFilterChips
        filter={modelListFilter}
        onChange={onModelListFilterChange}
        {availableCaps}
      />
      <ModelBatchBar
        selection={currentSelection}
        busy={compatibleTestAllRunning}
        canDisable
        canDelete={selectedRowsHaveCustom}
        onToggleAll={onToolbarToggleAll}
        onTest={onTestSelectedCompatibleModels}
        onDisable={onDisableSelectedModels}
        onEnable={onEnableSelectedModels}
        onDelete={onDeleteSelectedModels}
        onClear={onToolbarClearSelection}
      />
    </div>
    {#if filteredRows.length === 0 && compatibleRows.length > 0}
      <p class="text-xs text-text-muted">No models match the current search and filters.</p>
    {/if}
    {#if compatibleRows.length > 0}
      <!-- Row action glyphs below (copy/test/enable-disable/delete and, in the
           registered branch further down, copy/test/edit/tune/disable/delete)
           stay raw <button>s, not IconButton: IconButton's smallest size
           (sm, 28px square, text-[16px] glyph) is taller and wider than this
           dense p-0.5 + text-sm (~20px) row of several glyphs side by side,
           and several rows additionally fade the glyph in only on
           hover/group-hover -- a treatment IconButton has no prop for. Same
           density/hover-reveal reasoning already documented for
           CapacityAdapterSection's chip glyphs and ApiKeysTable's metric
           pills. -->
      <div class="flex flex-col gap-3">
        {#each filteredRows as row (row.id)}
          {@const level = resolveThinkingSuffix(row.id)}
          {@const fullModelId = `${displayAlias()}/${row.id}${level ? `(${level})` : ''}`}
          {@const tStatus = compatibleTestResults[row.id]}
          {@const tError = compatibleTestErrors[row.id]}
          {@const isTestingRow = compatibleTesting[row.id]}
          <div class="flex items-start gap-3 p-3 rounded-lg border {tStatus === 'ok' ? 'border-green-500/40' : tStatus === 'blocked' ? 'border-amber-500/40' : tStatus === 'error' ? 'border-red-500/40' : 'border-border'} hover:bg-sidebar/50">
            <input
              type="checkbox"
              checked={selectedModelIds.has(row.id)}
              onchange={() => onToggleModelSelected(row.id)}
              class="mt-1.5 size-3.5 shrink-0 accent-brand-500 cursor-pointer"
              aria-label="Select {row.id}"
            />
            <span
              class="material-symbols-outlined text-base text-text-muted mt-0.5"
              style={tStatus === 'ok' ? 'color:#22c55e' : tStatus === 'blocked' ? 'color:#f59e0b' : tStatus === 'error' ? 'color:#ef4444' : undefined}
            >
              {tStatus === 'ok' ? 'check_circle' : tStatus === 'blocked' ? 'schedule' : tStatus === 'error' ? 'cancel' : 'smart_toy'}
            </span>
            <div class="flex-1 min-w-0">
              <p class="text-sm font-medium truncate">{row.id}</p>
              <div class="flex items-center gap-1 mt-1 flex-wrap">
                <code class="max-w-[72vw] truncate text-xs text-text-muted font-mono bg-sidebar px-1.5 py-0.5 rounded sm:max-w-[360px]">{fullModelId}</code>
                <!-- Capability icons, mirroring the registered grid's row:
                     the same model id can be imported into a compatible
                     node, and a row that shows nothing there reads as a
                     model with no capabilities at all. -->
                {#if row.caps.vision}
                  <div class="relative inline-flex group/tt">
                    <span class="material-symbols-outlined leading-none cursor-help text-text-muted/70" style="font-size: 12px;">visibility</span>
                    <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded border border-border bg-surface-3 px-2 py-1 text-[11px] leading-snug text-text-main opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-[var(--shadow-elev)]">
                      Vision — Supports image input
                    </div>
                  </div>
                {/if}
                {#if row.caps.reasoning}
                  <div class="relative inline-flex group/tt">
                    <span class="material-symbols-outlined leading-none cursor-help text-text-muted/70" style="font-size: 12px;">neurology</span>
                    <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded border border-border bg-surface-3 px-2 py-1 text-[11px] leading-snug text-text-main opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-[var(--shadow-elev)]">
                      Reasoning — Supports reasoning / thinking
                    </div>
                  </div>
                {/if}
                {#if row.caps.jailbreak}
                  <div class="relative inline-flex group/tt">
                    <span class="material-symbols-outlined leading-none cursor-help text-red-500/80" style="font-size: 12px;">local_fire_department</span>
                    <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded border border-border bg-surface-3 px-2 py-1 text-[11px] leading-snug text-text-main opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-[var(--shadow-elev)]">
                      Jailbreak — Uncensored / unrestricted
                    </div>
                  </div>
                {/if}
                <div class="relative group/btn">
                  <button
                    type="button"
                    onclick={() => onCopyModelId(row.id)}
                    class="p-0.5 hover:bg-sidebar rounded text-text-muted hover:text-primary cursor-pointer"
                  >
                    <span class="material-symbols-outlined text-sm">{copiedModelId === row.id ? 'check' : 'content_copy'}</span>
                  </button>
                  <span class="pointer-events-none absolute top-5 left-1/2 -translate-x-1/2 text-[10px] text-text-muted whitespace-nowrap opacity-0 group-hover/btn:opacity-100 transition-opacity">
                    {copiedModelId === row.id ? 'Copied!' : 'Copy'}
                  </span>
                </div>
                {#if providerConnections.length > 0}
                  <div class="relative group/btn">
                    <button
                      type="button"
                      onclick={() => onTestCompatibleModel(row.id)}
                      disabled={isTestingRow}
                      class="p-0.5 hover:bg-sidebar rounded text-text-muted hover:text-primary transition-colors cursor-pointer"
                    >
                      <span class="material-symbols-outlined text-sm" style={isTestingRow ? 'animation: spin 1s linear infinite' : undefined}>
                        {isTestingRow ? 'progress_activity' : 'science'}
                      </span>
                    </button>
                    <span class="pointer-events-none absolute top-5 left-1/2 -translate-x-1/2 text-[10px] text-text-muted whitespace-nowrap opacity-0 group-hover/btn:opacity-100 transition-opacity">
                      {isTestingRow ? 'Testing...' : 'Test'}
                    </span>
                  </div>
                {/if}
                {#if tStatus && compatibleTestLatency[row.id] !== undefined}
                  <span class="text-xs text-text-muted font-mono">{compatibleTestLatency[row.id]} ms</span>
                {/if}
                <!-- Enable/disable this one row. A disabled row stops being
                     published by /v1/models and disappears from the pickers,
                     which is the difference between this and Delete: the row
                     stays here, reversible, and the import that wrote it is
                     left alone. -->
                <div class="relative group/btn">
                  <button
                    type="button"
                    onclick={() => (row.disabled ? onEnableModel(row.id) : onDisableModel(row.id))}
                    class="p-0.5 rounded text-text-muted transition-colors hover:text-primary cursor-pointer {row.disabled ? 'text-amber-500' : ''}"
                    title={row.disabled ? 'Enable this model — it returns to /v1/models and the pickers' : 'Disable this model — it stops appearing in /v1/models and the pickers'}
                  >
                    <span class="material-symbols-outlined text-sm">{row.disabled ? 'visibility_off' : 'visibility'}</span>
                  </button>
                  <span class="pointer-events-none absolute top-5 left-1/2 -translate-x-1/2 text-[10px] text-text-muted whitespace-nowrap opacity-0 group-hover/btn:opacity-100 transition-opacity">
                    {row.disabled ? 'Disabled — enable' : 'Disable'}
                  </span>
                </div>
              </div>
              {#if row.disabled}
                <div class="mt-2 flex items-start gap-1.5 text-xs text-amber-600 dark:text-amber-400 bg-amber-500/10 px-2.5 py-1.5 rounded-md border border-amber-500/20">
                  <span class="material-symbols-outlined text-sm shrink-0 mt-0.5">visibility_off</span>
                  <span class="font-medium leading-relaxed">Disabled — hidden from <code class="font-mono">/v1/models</code> and every model picker. The row stays here so you can enable it again.</span>
                </div>
              {/if}
              {#if tError}
                <div class="mt-2 flex items-start gap-1.5 text-xs text-red-500 bg-red-500/10 px-2.5 py-1.5 rounded-md border border-red-500/20">
                  <span class="material-symbols-outlined text-sm shrink-0 mt-0.5">error</span>
                  <span class="break-words font-medium leading-relaxed">{tError}</span>
                </div>
              {/if}
            </div>
            <button
              type="button"
              onclick={() => onDeleteCompatibleModel(row)}
              class="p-1 hover:bg-red-50 rounded text-red-500 cursor-pointer"
              title="Remove model"
            >
              <span class="material-symbols-outlined text-sm">delete</span>
            </button>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</Card>
{:else}
<Card>
  <!-- Header -->
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
    <div class="flex min-w-0 flex-wrap items-center gap-2">
      <h2 class="text-lg font-semibold">Available Models</h2>
      {#if modelDeprecationCount > 0}
        <span
          class="inline-flex items-center gap-1 rounded-full bg-warning/10 px-2 py-0.5 text-[11px] font-medium text-warning border border-warning/25"
          title="These models were retired by the provider and cannot serve a request"
        >
          <span class="material-symbols-outlined text-[13px] leading-none" aria-hidden="true">error</span>
          {modelDeprecationCount} deprecated
        </span>
      {/if}
      {#if providerThinkingLevels}
      <span title="Sets per-provider thinking override (and appends (level) suffix to copied model names when supported)">
        <Select
          value={thinkingLevel}
          size="sm"
          class="w-auto"
          ariaLabel="Provider thinking mode"
          options={providerThinkingLevels.map((opt) => ({
            value: opt,
            label: `Thinking: ${formatThinkingOptionLabel(opt)}`,
          }))}
          onChange={onThinkingChange}
        />
      </span>
      {/if}
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Button variant="primary" size="sm" icon="add" onclick={onAddModelClick}>
        Add Model
      </Button>
      <Menu label="Model actions" triggerIcon="more_vert" hideLabel iconOnly compact>
        {#if showLiveCatalogImport}
          <MenuItem
            label={isQoderLike ? 'Fetch Qoder Models' : 'Import from /models'}
            icon="download"
            disabled={isImportingLiveCatalogModels}
            onSelect={onImportLiveCatalogModels}
          />
        {/if}
        {#if visibleModels.length > 0}
          <MenuItem
            label={`Check All Models (${visibleModels.length})`}
            icon="troubleshoot"
            disabled={isCheckingAll}
            onSelect={onCheckAllModels}
          />
        {/if}
        {#if providerConnections.some((c) => c.isActive !== 0)}
          {#if canListLiveModels}
            <MenuItem label="Check Latest Models" icon="cached" disabled={isCheckingLatest} onSelect={onCheckLatestModels} />
          {/if}
          <MenuItem label="Sync Models" icon="sync" disabled={isSyncingModels} onSelect={onSyncModelDeprecations} />
        {/if}
        <div role="separator" class="my-1 border-t border-border-subtle"></div>
        {#if visibleModels.length > 0}
          <MenuItem label="Disable dead models" icon="heart_broken" danger disabled={isCheckingAll} onSelect={onAutoDisableDeadModels} />
        {/if}
        <MenuItem
          label={allDisabled ? 'Enable All' : 'Disable All'}
          icon={allDisabled ? 'check' : 'block'}
          danger={!allDisabled}
          onSelect={onToggleAllModels}
        />
      </Menu>
    </div>
  </div>

  {#if isCheckingAll || isCheckingLatest || isImportingLiveCatalogModels || isSyncingModels}
    <p role="status" class="mb-3 text-xs text-text-muted">
      {#if isCheckingAll}Checking models ({checkAllProgress.done}/{checkAllProgress.total}).{/if}
      {#if isCheckingLatest}Checking for new models.{/if}
      {#if isImportingLiveCatalogModels}Fetching the model catalog.{/if}
      {#if isSyncingModels}Syncing models.{/if}
    </p>
  {/if}

  {#if activeModelTestError}
    {@const isBlockedSeverity = checkAllSummary?.severity === 'blocked'}
    {@const blockedCount = getBlockedModelIds(modelTestStatuses).length}
    <div class="mb-3 flex items-start gap-2.5 rounded-lg border {isBlockedSeverity ? 'border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400' : 'border-red-500/30 bg-red-500/10 text-red-600 dark:text-red-400'} p-3 text-xs">
      <span class="material-symbols-outlined shrink-0 text-base">{isBlockedSeverity ? 'schedule' : 'error'}</span>
      <div class="flex-1 font-medium leading-relaxed flex items-center justify-between gap-2 flex-wrap">
        <span>{activeModelTestError}</span>
        {#if blockedCount > 0}
          <Button
            variant="outline"
            size="sm"
            onclick={onRetryBlockedModels}
            disabled={isCheckingAll}
            class="!border-amber-500/30 !bg-amber-500/20 !text-amber-700 hover:!bg-amber-500/30 dark:!text-amber-300"
          >
            Retry blocked ({blockedCount})
          </Button>
        {/if}
      </div>
      <IconButton icon="close" label="Dismiss" size="sm" onclick={onDismissModelTestError} class="shrink-0" />
    </div>
  {/if}
  {#if isFreePi && freePiConn}
    <div class="mb-4">
      <FreePiAdBanner connectionId={freePiConn.id} />
      <div class="flex flex-wrap items-center gap-2 rounded-[10px] border border-border-subtle bg-surface-2 px-3 py-2">
        <span class="material-symbols-outlined text-[16px] text-text-muted" aria-hidden="true">layers_clear</span>
        <span class="text-[11px] text-text-muted">Clear this account's other sessions if a stale one blocks a request.</span>
        <Button variant="secondary" size="sm" class="ml-auto shrink-0" onclick={onClearFreePiSession} disabled={freePiResetBusy}>
          {freePiResetBusy ? 'Clearing…' : 'Clear session'}
        </Button>
      </div>
      {#if freePiResetResult}
        <p class="mt-1 text-[11px] text-text-muted">{freePiResetResult}</p>
      {/if}
    </div>
  {/if}
  {#if isFreebuff}
    <div class="mb-4">
      {#if targetFreebuffConn}
        <FreebuffAdBanner connectionId={targetFreebuffConn.id} />
      {/if}
      <FreebuffSessionBanner
        session={freebuffSession}
        isLoading={isLoadingSession}
        expiresInMin={sessionExpiresInMin}
        onRefresh={onLoadFreebuffSession}
        models={visibleModels.map((m) => ({ id: m.id, name: m.name ?? m.id }))}
        onSwitch={onSwitchFreebuffModel}
        connections={providerConnections.map((c) => {
          const specific = c.providerSpecificData as Record<string, any> | undefined
          return {
            id: c.id,
            name: formatEmailLabel(c.name || c.email || 'Freebuff Account', emailPrivacyValue),
            isActive: c.isActive === 1,
            currentModel: freebuffSessions[c.id]?.currentModel || (specific?.freebuffModel as string) || (specific?.assignedModel as string),
            status: freebuffSessions[c.id]?.status,
          }
        })}
        selectedConnectionId={targetFreebuffConn?.id}
        onSelectConnection={onSelectFreebuffAccount}
      />
    </div>
  {/if}
  <!-- Toolbar: search / filter / batch selection over the grid below.
       One bordered panel instead of three loose blocks: the search field,
       the two chip rows and the batch bar are one control surface, and
       separating them made the grid look like it started twice. -->
  <div class="mb-3 flex flex-col gap-2 rounded-lg border border-border-subtle bg-surface-2/40 p-2.5">
    <ModelSearchBar value={modelListFilter.query} onSearch={(q) => onModelListFilterChange({ ...modelListFilter, query: q })} />
    <ModelFilterChips filter={modelListFilter} onChange={onModelListFilterChange} {availableCaps} />
    <ModelBatchBar
      selection={currentSelection}
      busy={isCheckingAll}
      canDisable
      canDelete={selectedRowsHaveCustom}
      onToggleAll={onToolbarToggleAll}
      onTest={onTestSelectedModels}
      onDisable={onDisableSelectedModels}
      onEnable={onEnableSelectedModels}
      onDelete={onDeleteSelectedModels}
      onClear={onToolbarClearSelection}
    />
  </div>
  {#if gridModels.length === 0 && allAvailableModels.length > 0}
    <p class="mb-3 text-xs text-text-muted">No models match the current search and filters.</p>
  {/if}
  <!-- Models flex-wrap list matching upstream -->
  <div class="flex flex-wrap gap-3">
    {#each gridModels as model (model.id)}
      {@const level = resolveThinkingSuffix(model.id)}
      {@const fullModelId = `${displayAlias()}/${model.id}${level ? `(${level})` : ''}`}
      {@const rowCaps = modelCaps[model.id] ?? model.caps}
      {@const testStatus = modelTestStatuses[model.id]}
      {@const isTestingThis = testStatus === 'testing'}
      {@const isSessionActive = checkIsActiveSession(model.id)}
      <div
        class="group min-w-0 max-w-full rounded-lg border px-3 py-2 {testStatus === 'ok' ? 'border-green-500/40' : testStatus === 'blocked' ? 'border-amber-500/40' : testStatus === 'error' ? 'border-red-500/40' : 'border-border'} hover:bg-sidebar/50 transition-colors"
      >
        <div class="flex min-w-0 items-start gap-2 sm:items-center">
          <input
            type="checkbox"
            checked={selectedModelIds.has(model.id)}
            onchange={() => onToggleModelSelected(model.id)}
            class="mt-1 sm:mt-0 size-3.5 shrink-0 accent-brand-500 cursor-pointer"
            aria-label="Select {model.id}"
          />
          <span class="material-symbols-outlined shrink-0 text-base text-text-muted">smart_toy</span>
          <div class="flex min-w-0 flex-1 flex-col gap-1">
            <div class="flex items-center gap-1.5 flex-wrap">
              <code class="max-w-[72vw] truncate rounded bg-sidebar px-1.5 py-0.5 font-mono text-xs text-text-muted sm:max-w-[360px]">
                {fullModelId}
              </code>
              {#if rowCaps?.free}
                <span class="inline-flex items-center text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30">
                  FREE
                </span>
              {/if}
              {#if isSessionActive}
                <span class="inline-flex items-center gap-1 text-[10px] font-semibold px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30">
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
                  Active Session
                </span>
              {/if}
              <DeprecatedBadge provider={providerId} model={model.id} />
            </div>
            <span class="flex min-w-0 items-center text-[9px] gap-1 pl-1">
              <span class="truncate text-[9px] italic text-text-muted/70">{model.name}</span>
              <span class="inline-flex items-center gap-0.5">
                {#if rowCaps?.vision}
                  <div class="relative inline-flex group/tt">
                    <span class="material-symbols-outlined leading-none cursor-help text-text-muted/70" style="font-size: 12px;">visibility</span>
                    <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded border border-border bg-surface-3 px-2 py-1 text-[11px] leading-snug text-text-main opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-[var(--shadow-elev)]">
                      Vision — Supports image input
                    </div>
                  </div>
                {/if}
                {#if rowCaps?.reasoning}
                  <div class="relative inline-flex group/tt">
                    <span class="material-symbols-outlined leading-none cursor-help text-text-muted/70" style="font-size: 12px;">neurology</span>
                    <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded border border-border bg-surface-3 px-2 py-1 text-[11px] leading-snug text-text-main opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-[var(--shadow-elev)]">
                      Reasoning — Supports reasoning / thinking
                    </div>
                  </div>
                {/if}
                {#if rowCaps?.jailbreak}
                  <div class="relative inline-flex group/tt">
                    <span class="material-symbols-outlined leading-none cursor-help text-red-500/80" style="font-size: 12px;">local_fire_department</span>
                    <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded border border-border bg-surface-3 px-2 py-1 text-[11px] leading-snug text-text-main opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-[var(--shadow-elev)]">
                      Jailbreak — Uncensored / unrestricted
                    </div>
                  </div>
                {/if}
              </span>
            </span>
          </div>
            {#if modelTestErrors[model.id]}
              <span class="text-[9px] {testStatus === 'blocked' ? 'text-amber-500 dark:text-amber-400' : 'text-red-500 dark:text-red-400'} font-medium pl-1 truncate max-w-[280px]" title={modelTestErrors[model.id]}>
                {modelTestErrors[model.id]}
              </span>
            {/if}

          <!-- Test button -->
          <div class="relative shrink-0 group/btn">
            <button
              type="button"
              onclick={() => onTestModel(model.id)}
              disabled={isTestingThis}
              class="rounded p-0.5 text-text-muted transition-opacity hover:bg-sidebar hover:text-primary opacity-100 sm:opacity-0 sm:group-hover:opacity-100 cursor-pointer"
              title={modelTestErrors[model.id] || (testStatus === 'ok' ? 'Test Passed' : 'Test')}
            >
              {#if isTestingThis}
                <span class="material-symbols-outlined text-sm animate-spin text-primary">progress_activity</span>
              {:else if testStatus === 'ok'}
                <span class="material-symbols-outlined text-sm text-green-500">check</span>
              {:else if testStatus === 'blocked'}
                <span class="material-symbols-outlined text-sm text-amber-500">schedule</span>
              {:else if testStatus === 'error'}
                <span class="material-symbols-outlined text-sm text-red-500">error</span>
              {:else}
                <span class="material-symbols-outlined text-sm">science</span>
              {/if}
            </button>
            <span class="pointer-events-none absolute mt-1 top-5 left-1/2 -translate-x-1/2 text-[10px] text-text-muted whitespace-nowrap opacity-0 group-hover/btn:opacity-100 transition-opacity z-20 bg-surface-2 px-1 rounded shadow border border-border">
              {#if isTestingThis}
                Testing...
              {:else if testStatus === 'ok'}
                Passed
              {:else if testStatus === 'blocked'}
                {modelTestErrors[model.id] || 'Blocked — account in cooldown'}
              {:else if testStatus === 'error'}
                {modelTestErrors[model.id] || 'Failed'}
              {:else}
                Test
              {/if}
            </span>
          </div>
          <!-- Copy button -->
          <div class="relative shrink-0 group/btn">
            <button
              type="button"
              onclick={() => onCopyModelId(model.id)}
              class="rounded p-0.5 text-text-muted hover:bg-sidebar hover:text-primary cursor-pointer"
            >
              {#if copiedModelId === model.id}
                <span class="material-symbols-outlined text-sm text-green-500">check</span>
              {:else}
                <span class="material-symbols-outlined text-sm">content_copy</span>
              {/if}
            </button>
            <span class="pointer-events-none absolute mt-1 top-5 left-1/2 -translate-x-1/2 text-[10px] text-text-muted whitespace-nowrap opacity-0 group-hover/btn:opacity-100 transition-opacity">
              Copy
            </span>
          </div>

          {#if model.isCustom}
            <button
              type="button"
              onclick={() => onEditCustomModel(model)}
              class="shrink-0 rounded p-0.5 text-text-muted hover:bg-sidebar hover:text-primary cursor-pointer"
              title="Edit model"
            >
              <span class="material-symbols-outlined text-sm">edit</span>
            </button>
          {/if}
          <!-- Capability editor: works on registry models too, which have no
               custom row. Pinning a field here outranks every detection
               level, so it is the way to correct a model the tables get
               wrong without editing the catalog. -->
          <button
            type="button"
            onclick={() => onOpenCapsEditor(providerId, model.id)}
            class="shrink-0 rounded p-0.5 text-text-muted hover:bg-sidebar hover:text-primary cursor-pointer"
            title="Edit capabilities"
          >
            <span class="material-symbols-outlined text-sm">tune</span>
          </button>
          <!-- Disable button -->
          <button
            type="button"
            onclick={() => (model.isCustom ? onDeleteModel(model.id) : onDisableModel(model.id))}
            class="ml-auto rounded p-0.5 text-text-muted opacity-100 transition-opacity hover:bg-red-500/10 hover:text-red-500 sm:opacity-0 sm:group-hover:opacity-100 cursor-pointer"
            title={model.isCustom ? 'Delete this custom model' : 'Disable this model'}
          >
            <span class="material-symbols-outlined text-sm">close</span>
          </button>
          {#if testStatus === 'error'}
            <!-- Unusable model: delete it. Custom models are removed from the
                 store; built-in registry models are static, so those are
                 disabled instead (the closest equivalent). -->
            <button
              type="button"
              onclick={() => onDeleteModel(model.id)}
              class="rounded p-0.5 text-red-500 opacity-100 transition-opacity hover:bg-red-500/10 hover:text-red-600 sm:opacity-0 sm:group-hover:opacity-100 cursor-pointer"
              title={model.isCustom ? 'Delete unusable model' : 'Unusable — disable this registry model'}
            >
              <span class="material-symbols-outlined text-sm">delete</span>
            </button>
          {/if}
        </div>
      </div>
    {/each}

  </div>

  {#if latestModels.length > 0 || latestError}
    <div class="w-full mt-2 rounded-lg border border-border bg-surface-2 p-3">
      {#if latestModels.length > 0}
        <p class="text-xs text-text-muted mb-2">{latestModels.length} new model(s) not yet added:</p>
        <div class="flex flex-col gap-1.5">
          {#each latestModels as m (m.id)}
            <div class="flex items-center gap-2">
              <code class="flex-1 min-w-0 break-all sm:truncate text-xs font-mono bg-sidebar px-1.5 py-1 rounded">{m.id}</code>
              <Button variant="ghost" size="sm" icon="add" class="shrink-0 border border-primary/40 text-primary hover:bg-primary/10" onclick={() => onAddLatestModel(m.id, m.name)}>
                Add
              </Button>
            </div>
          {/each}
        </div>
      {:else}
        <p class="text-xs text-text-muted">{latestError}</p>
      {/if}
    </div>
  {/if}
  <!-- Suggested models from provider API — show only models not yet added -->
  {#if suggestedNotAdded.length > 0}
    <div class="w-full mt-2">
      <p class="text-xs text-text-muted mb-2">Suggested free models (≥200k context):</p>
      <div class="flex flex-wrap gap-2">
        {#each suggestedNotAdded as m (m.id)}
          <Button
            variant="ghost"
            size="sm"
            icon="add"
            class="border border-black/10 dark:border-white/10 text-text-muted hover:text-primary hover:border-primary/40 hover:bg-primary/5"
            onclick={() => onSubmitAddCustomModel(m.id)}
            title={m.contextLength ? `${m.name || m.id} · ${Math.round(m.contextLength / 1000)}k ctx` : (m.name || m.id)}
          >
            {m.id.split('/').pop()}
          </Button>
        {/each}
      </div>
    </div>
  {/if}

  <!-- Disabled Models pills -->
  {#if disabledModelIds.length > 0}
    <div class="w-full mt-4">
      <p class="text-xs text-text-muted mb-2">Disabled models ({disabledModelIds.length}):</p>
      <div class="flex flex-wrap gap-2">
        {#each disabledModelIds as dId}
          <Button
            variant="ghost"
            size="sm"
            icon="add"
            class="border border-black/10 dark:border-white/10 text-text-muted hover:text-primary hover:border-primary/40 hover:bg-primary/5"
            onclick={() => onEnableModel(dId)}
          >
            {dId.split('/').pop()}
          </Button>
        {/each}
      </div>
    </div>
  {/if}
</Card>
{/if}
