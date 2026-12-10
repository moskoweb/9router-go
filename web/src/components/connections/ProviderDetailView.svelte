<script lang="ts">
  import { onMount, tick, untrack } from 'svelte'
  import {
    api,
    normalizeLastError,
    type ConnectionUsageResponse,
    type ConnectionSortMode,
    type CreateConnectionPayload,
    type FreebuffSessionStatusResponse,
    type ProviderConnection,
    type ProviderNode,
    type ModelCaps,
    type ProxyPool,
    type Settings
  } from '../../api/client'
  import { PROVIDER_CATALOG, PROVIDER_CATALOG_MAP, type ProviderCatalogItem } from '../../lib/providers'
  import Button from '../../lib/ui/Button.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import ClaudeCacheTtl from '../quota/ClaudeCacheTtl.svelte'
  import {
    clearCallback,
    CODEX_REDIRECT_URI,
    clearPending,
    dashboardCallbackURL,
    loadPendings,
    matchPending,
    OAUTH_CALLBACK_KEY,
    OAUTH_CHANNEL,
    readCallback,
    savePending,
    oauthLoopbackCallbackURL,
    writeCallback,
  } from '../../lib/oauth-handoff'
  import { runAutoclawCaptcha, type AutoclawCaptchaConfig } from '../../lib/autoclawCaptcha'
  import { getModelsByProviderId, PROVIDER_ID_TO_ALIAS } from '../../lib/models'
  import { copyToClipboard } from '../../lib/clipboard'
  import { parseModelIds } from '../../lib/bulk-models'
  import { inferModelKind, customModelKeyFor } from '../../lib/modelKindInference'
  import type { CustomModelType } from './modelTypeOptions'
  import {
    notifyCustomModelsChanged,
  } from '../../lib/customModels'
  import { emailPrivacy, formatEmailLabel } from '../../lib/privacy'
  import { loadDeprecations, refreshDeprecations, subscribeDeprecations, deprecationFor } from '../../lib/modelDeprecations.svelte'
  import {
    buildAvailableModels,
    fetchProviderModelsData,
    fetchSuggestedModels,
    isChatModel,
    isConnectionError,
    providerDisplayPrefix,
    type CustomModelData,
    type ModelItem,
    type SuggestedModel
  } from './types'
  import { isBannedConnection } from '../../lib/ban'
  import {
    formatCheckAllSummary,
    getBlockedModelIds,
    parseModelTestVerdict,
    type CheckAllSummary,
    type ModelTestStatus,
  } from './modelCheckAll'
  import {
    applyModelListFilter,
    EMPTY_MODEL_LIST_FILTER,
    selectedVisibleIds,
    selectionState,
    toggleSelectAll as toggleSelectAllModels,
    type ModelListFilter,
    type ModelRowView,
  } from './modelListFilter'
  import {
    canProbeRow,
    probeOutcomeFrom,
    probeOutcomeFromError,
    testingStatus,
    type ProbeStatus
  } from './connectionProbe'
  import EditConnectionModal, { type ConnectionUpdate } from './EditConnectionModal.svelte'
  import ModelImportPreview from './ModelImportPreview.svelte'
  import { buildImportPreviewActiveIds, type ImportPreviewModel } from './modelImportPreview'
  import AddConnectionModal from './AddConnectionModal.svelte'
  import { buildEditedRow, pruneDisabledAfterDelete } from '../../lib/customModelEdit'
  import AddCustomModelModal from './AddCustomModelModal.svelte'
  import type { ProviderNodeLimitsPatch } from '../../api/client'
  import ProviderHeaderOverridesModal from './ProviderHeaderOverridesModal.svelte'
  import ModelCapsEditorModal from './ModelCapsEditorModal.svelte'
  import FreePiConnectModal from './FreePiConnectModal.svelte'
  import EditCompatibleNodeModal from './EditCompatibleNodeModal.svelte'
  import ExportKeysModal from './ExportKeysModal.svelte'
  import ShareProviderModal from './ShareProviderModal.svelte'
  import ProviderNotices from './ProviderNotices.svelte'
  import ProviderHeader from './ProviderHeader.svelte'
  import AvailableModelsSection from './AvailableModelsSection.svelte'
  import CompatibleNodeDetailsCard from './CompatibleNodeDetailsCard.svelte'
  import NoAuthProxyCard from './NoAuthProxyCard.svelte'
  import ConnectionsCard from './ConnectionsCard.svelte'
  import OAuthConnectModal from './OAuthConnectModal.svelte'
  import ApplyProxyModal from './ApplyProxyModal.svelte'
  import {
    computeProviderThinkingOptions,
    resolveProviderThinkingSuffix,
  } from './providerThinking'

  interface Props {
    providerId: string
    connections: ProviderConnection[]
    providerNodes: ProviderNode[]
    onBack: () => void
    onRefresh: () => void
    /** Called with the new id after a URL-suffix rename moves this node. */
    onSelectProvider?: (id: string) => void
  }

  let {
    providerId,
    connections = [],
    providerNodes = [],
    onBack,
    onRefresh,
    onSelectProvider
  }: Props = $props()

  // Catalog & Node resolution
  let selectedCatalogItem = $derived<ProviderCatalogItem | undefined>(
    PROVIDER_CATALOG.find((p) => p.id === providerId)
  )
  let selectedNode = $derived<ProviderNode | undefined>(
    providerNodes.find((n) => n.id === providerId)
  )
  let providerName = $derived(selectedNode?.name || selectedCatalogItem?.name || providerId)
  let providerColor = $derived(selectedCatalogItem?.color || '#f59e0b')
  let providerWebsite = $derived(
    selectedCatalogItem?.notice?.apiKeyUrl ||
      selectedCatalogItem?.notice?.signupUrl ||
      selectedCatalogItem?.website ||
      (providerId === 'antigravity' ? 'https://antigravity.google' : '')
  )
  // Upstream parity: "Get API Key" when the notice links straight to a key
  // page, otherwise "Sign up / Learn more".
  let providerWebsiteLabel = $derived(
    selectedCatalogItem?.notice?.apiKeyUrl ? 'Get API Key' : 'Sign up / Learn more'
  )
  let providerNoticeText = $derived(selectedCatalogItem?.notice?.text || '')
  let providerNoticeApiKeyUrl = $derived(selectedCatalogItem?.notice?.apiKeyUrl || '')
  let isOAuth = $derived(selectedCatalogItem?.category === 'oauth')
  let isClineOAuth = $derived(providerId === 'cline' || providerId === 'clinepass')
  let isPKCEOAuth = $derived(providerId === 'claude' || providerId === 'codex' || providerId === 'xai' || providerId === 'gitlab')
  let isAuthCodeOAuth = $derived(providerId === 'gemini-cli' || providerId === 'iflow' || providerId === 'autoclaw')
  let isCustomOAuth = $derived(providerId === 'trae' || providerId === 'windsurf' || providerId === 'zed')
  // Upstream parity: providers with authModes ["apikey","oauth"] offer both an
  // OAuth login and a manual API Key button (data-driven, category-independent
  // so freeTier kimchi is covered too — mirrors upstream hasDualAuthModes).
  let authModes = $derived(selectedCatalogItem?.authModes || [])
  let hasDualAuthModes = $derived(
    !selectedNode && authModes.includes('oauth') && authModes.includes('apikey')
  )
  // Upstream per-provider button labels ([id]/page.js).
  let oauthButtonLabel = $derived(
    providerId === 'xai' ? 'Grok Build OAuth' : providerId === 'kimi' ? 'Kimi Coding OAuth' : 'OAuth'
  )
  let apiKeyButtonLabel = $derived(
    providerId === 'xai'
      ? 'xAI API Key'
      : providerId === 'kimi'
        ? 'Kimi API Key'
        : providerId === 'qoder'
          ? 'PAT'
          : 'API Key'
  )
  let isDeviceOAuth = $derived(
    providerId === 'qoder' || providerId === 'qoder-cn' || providerId === 'qoder-team' || providerId === 'kilocode' || providerId === 'grok-cli' ||
    providerId === 'github' || providerId === 'kiro' || providerId === 'kimi' ||
    providerId === 'kimi-coding' || providerId === 'codebuddy-cn' || providerId === 'codebuddy-intl' ||
    providerId === 'minimax-code' || providerId === 'minimax-code-global' || providerId === 'muse' ||
    providerId === 'nous' || providerId === 'glm' ||
    providerId === 'zcode'
  )
  // Upstream parity: only the explicit noAuth flag hides the Connections card
  // ([id]/page.js isFreeNoAuth = !!FREE_PROVIDERS[id]?.noAuth). Category "free"
  // is NOT equivalent — kiro/gemini-cli are free with noAuth:false and still
  // need their Connect/OAuth + API Key buttons.
  let isNoAuth = $derived(selectedCatalogItem?.noAuth === true)

  let settings = $state<Settings | null>(null)
  const DISPLAY_SORT_OPTIONS: { value: ConnectionSortMode; label: string }[] = [
    { value: 'priority', label: 'Priority (default)' },
    { value: 'round-robin', label: 'Round Robin' },
    { value: 'fiveHour:reset', label: '5h quota — next reset first' },
    { value: 'fiveHour:reset-desc', label: '5h quota — latest reset first' },
    { value: 'fiveHour:asc', label: '5h quota — least remaining first' },
    { value: 'fiveHour:desc', label: '5h quota — most remaining first' },
    { value: 'sevenDay:reset', label: '7-day quota — next reset first' },
    { value: 'sevenDay:reset-desc', label: '7-day quota — latest reset first' },
    { value: 'sevenDay:asc', label: '7-day quota — least remaining first' },
    { value: 'sevenDay:desc', label: '7-day quota — most remaining first' },
  ]
  let routingSettingsLoading = $state(true)
  let connectionStrategyNotice = $state('')
  let savedConnectionStrategy = $derived(
    settings?.providerStrategies?.[providerId]?.fallbackStrategy
      || settings?.providerStrategies?.[providerId]?.rotateStrategy
      || settings?.fallbackStrategy
  )
  let displaySortMode = $derived(
    DISPLAY_SORT_OPTIONS.find(({ value }) => value === savedConnectionStrategy)?.value ?? 'priority'
  )
  let savingConnectionStrategy = $state(false)
  let pendingConnectionStrategy = $state<ConnectionSortMode | null>(null)

  function changeDisplaySortMode(mode: ConnectionSortMode) {
    return saveProviderStrategy(mode)
  }

  // Server-resolved id order for the active quota sort axis, re-fetched via
  // GET /api/providers/client?sort=... (internal/handlers/dashboard/connections.go
  // HandleGetProvidersClient / parseQuotaSortMode) whenever the mode or the
  // provider changes. null means "not fetched yet" or "priority mode", in
  // which case the list falls back to the plain priority sort below.
  let quotaSortedIds = $state<string[] | null>(null)
  let quotaSortLoading = $state(false)
  let quotaReadRevision = $state(0)

  $effect(() => {
    const mode = displaySortMode
    const pid = providerId
    const revision = quotaReadRevision
    quotaSortedIds = null
    const quotaMode = mode !== 'priority' && mode !== 'round-robin'
    quotaSortLoading = quotaMode
    if (!quotaMode) return
    let current = true
    const params = new URLSearchParams({ provider: pid, sort: mode, pageSize: '500' })
    api
      .getProvidersClientPage(params.toString())
      .then((res) => {
        if (current && revision === quotaReadRevision) quotaSortedIds = (res.connections || []).map((c) => c.id)
      })
      .catch(() => {
        if (current) quotaSortedIds = null
      })
      .finally(() => {
        if (current) quotaSortLoading = false
      })
    return () => {
      current = false
    }
  })

  // Filtered connections for this provider. Default order is priority ASC;
  // when a quota sort is active and has resolved, connections are reordered
  // to match the server's id order (connections the server didn't return —
  // e.g. one created after the fetch started — are appended at the end in
  // their priority order, so nothing silently disappears from the list).
  let providerConnections = $derived.by(() => {
    const forProvider = connections.filter((c) => c.provider === providerId)
    const byPriority = [...forProvider].sort((a, b) => (a.priority ?? 999999) - (b.priority ?? 999999))
    if (displaySortMode === 'priority' || !quotaSortedIds) return byPriority
    const order = new Map(quotaSortedIds.map((id, i) => [id, i]))
    return [...byPriority].sort((a, b) => {
      const oa = order.has(a.id) ? order.get(a.id)! : Number.MAX_SAFE_INTEGER
      const ob = order.has(b.id) ? order.get(b.id)! : Number.MAX_SAFE_INTEGER
      return oa - ob
    })
  })
  let isProviderAllDisabled = $derived(
    providerConnections.length > 0 && providerConnections.every((c) => c.isActive === 0)
  )
  let isProviderActive = $derived(providerConnections.some((c) => c.isActive === 1))

  // Connection tab partition: every connection appears in exactly one tab.
  let connTab = $state<'active' | 'error' | 'banned'>('active')
  let bannedConnections = $derived(providerConnections.filter(isBannedConnection))
  let errorConnections = $derived(
    providerConnections.filter((c) => !isBannedConnection(c) && isConnectionError(c))
  )
  let activeConnections = $derived(
    providerConnections.filter((c) => !isBannedConnection(c) && !isConnectionError(c))
  )
  let tabConnections = $derived(
    connTab === 'banned'
      ? bannedConnections
      : connTab === 'error'
        ? errorConnections
        : activeConnections
  )
  let tabCounts = $derived({
    active: activeConnections.length,
    error: errorConnections.length,
    banned: bannedConnections.length,
  })
  function tabMatches(c: ProviderConnection): boolean {
    if (connTab === 'banned') return isBannedConnection(c)
    if (connTab === 'error') return !isBannedConnection(c) && isConnectionError(c)
    return !isBannedConnection(c) && !isConnectionError(c)
  }

  // Risk notice is driven by the connection's auth type (OAuth / subscription
  // providers) and the upstream registry notice text — never by a hardcoded
  // provider id such as `antigravity`.
  let hasRiskNotice = $derived(
    providerConnections.some((c) => c.authType === 'oauth') ||
    Boolean(selectedCatalogItem?.notice?.text?.includes('RISK_NOTICE'))
  )

  // MiniMax Code lease auth: the connection borrows the desktop app's sign-in
  // over its local broker, so there is no browser login and no stored refresh
  // token. Only the two MiniMax Code lanes have that broker.
  let isLeaseProvider = $derived(providerId === 'minimax-code' || providerId === 'minimax-code-global')
  let isLeaseConnecting = $state(false)
  let leaseError = $state('')

  // Free provider proxy & rotation state
  let freeProxyPoolId = $state('none')
  let freeRotateStrategy = $state<'none' | 'round-robin' | 'random'>('none')
  let isSavingFreeProxy = $state(false)
  let savedFreeProxy = $state(false)
  // Quota & Cooldown tracking state
  let connectionQuotas = $state<Record<string, ConnectionUsageResponse>>({})
  let currentTime = $state(Date.now())

  onMount(() => {
    const timer = setInterval(() => {
      currentTime = Date.now()
    }, 1000)
    return () => {
      clearInterval(timer)
      if (freebuffPollTimer) {
        clearInterval(freebuffPollTimer)
        freebuffPollTimer = null
      }
    }
  })

  // Storage alias
  let storageAlias = $derived(
    selectedNode?.id || selectedCatalogItem?.alias || PROVIDER_ID_TO_ALIAS[providerId] || providerId
  )

  function openAppeal(url: string) {
    window.open(url, '_blank', 'noopener,noreferrer')
  }

  async function handleToggleProvider(targetActive: boolean) {
    try {
      await Promise.allSettled(
        providerConnections.map((c) => api.updateConnection(c.id, { isActive: targetActive ? 1 : 0 }))
      )
      onRefresh()
    } catch (err) {
      alert(`Toggle provider failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }
  // Upstream parity: compatible-node detection drives the details card,
  // bottom Add button, models section, and edit-node modal.
  let isOpenAICompatibleNode = $derived(!!selectedNode && selectedNode.type === 'openai-compatible')
  let isAnthropicCompatibleNode = $derived(!!selectedNode && selectedNode.type === 'anthropic-compatible')
  let isCompatibleNode = $derived(isOpenAICompatibleNode || isAnthropicCompatibleNode)
  let isResponsesNode = $derived(selectedNode?.apiType === 'responses')

  // Models state
  let customModels = $state<CustomModelData[]>([])
  let disabledModelIds = $state<string[]>([])
  let builtInModels = $derived(getModelsByProviderId(providerId).filter(isChatModel))
  let providerCustomModels = $derived(
    customModels.filter(
      (m) => (m.providerAlias === storageAlias || m.providerAlias === providerId) && isChatModel(m)
    )
  )
  let allAvailableModels = $derived<ModelItem[]>(
    buildAvailableModels(builtInModels, providerCustomModels)
  )
  // Registry order, like upstream: `models` there is getModelsByProviderId()
  // verbatim (providers/[id]/page.js:158) with custom models appended after the
  // catalog, so the rows read in the same sequence on both dashboards.
  let visibleModels = $derived(allAvailableModels.filter((m) => !disabledModelIds.includes(m.id)))
  // ── Model list toolbar state (search / filter / batch selection) ──
  // One filter object drives both lists below: the registered-provider grid
  // and the compatible-node list. Selection is id-based so it survives a
  // filter change; it is cleared on provider switch with the rest of the
  // model state (see the reset block below).
  let compatibleRows = $derived.by(() => {
    const rows: Array<{
      id: string
      source: 'custom' | 'legacyAlias'
      alias?: string
      addedAt?: number
      kind?: string
    }> = []
    const seen = new Set<string>()
    for (const cm of customModels) {
      if (!cm.id || cm.providerAlias !== storageAlias) continue
      // Every custom row on this node is listed, whatever its kind. This list is
      // the only place a compatible node's custom models can be seen, tested or
      // deleted, so filtering out the non-LLM ones made an imported TTS or video
      // model unreachable: correctly absent from /v1/models, and equally absent
      // from the one screen that could remove it. The row carries its kind so
      // delete addresses the right key.
      const full = `${displayAlias()}/${cm.id}`
      if (seen.has(full)) continue
      seen.add(full)
      // The kv store carries no per-row timestamp, so the add date is the
      // position the row arrived in: the API returns the scope's keys in
      // insertion order, and the newest write is last. A later row with the
      // same key keeps its original position (the upsert does not move it),
      // which is what "when was this first registered" means.
      rows.push({
        id: cm.id,
        source: 'custom',
        addedAt: customModels.length - customModels.indexOf(cm),
        kind: cm.type || 'llm',
      })
    }
    const prefix = `${storageAlias}/`
    for (const [alias, full] of Object.entries(modelAliases || {})) {
      if (typeof full !== 'string' || !full.startsWith(prefix)) continue
      const id = full.slice(prefix.length)
      if (!id || seen.has(full)) continue
      seen.add(full)
      rows.push({ id, source: 'legacyAlias', alias })
    }
    // Display-only A–Z sort (case-insensitive) so the list order is stable
    // instead of following the API response object's key order, which varies
    // between requests. rows is created above on every evaluation, so the
    // in-place sort is safe.
    return rows.sort((a, b) => a.id.localeCompare(b.id, undefined, { sensitivity: 'base' }))
  })
  let modelListFilter = $state<ModelListFilter>({ ...EMPTY_MODEL_LIST_FILTER })
  let selectedModelIds = $state<Set<string>>(new Set())

  // Both lists as the toolbar's row shape. The registered grid maps
  // registry + custom models; the compatible list maps custom + legacy
  // alias rows.
  //
  // Caps come from GET /api/models/caps, which resolves BOTH branches: the
  // static registry catalog for a registered provider, and the custom rows
  // a compatible node carries (model_caps.go customModelCaps — a node with
  // only imported models has no static catalog, so that path publishes the
  // saved flags and the capability registry's own resolution). The row's
  // static caps are the fallback for a model the endpoint has not answered
  // yet, so the chips never read all-false on a model that does have them.
  let registeredRows = $derived<ModelRowView[]>(
    allAvailableModels.map((m) => {
      const caps = modelCaps[m.id] ?? m.caps
      return {
        id: m.id,
        name: m.name,
        source: m.isCustom ? 'custom' : 'registry',
        caps: {
          vision: !!caps?.vision,
          reasoning: !!caps?.reasoning,
          search: !!caps?.search,
          free: !!caps?.free,
          jailbreak: !!caps?.jailbreak,
        },
        thinkingLevels: modelCaps[m.id]?.thinkingLevels ?? [],
        deprecated: deprecationFor(providerId, m.id) !== null,
        disabled: disabledModelIds.includes(m.id),
        testStatus: modelTestStatuses[m.id],
        latencyMs: modelTestLatency[m.id],
      }
    })
  )

  let compatibleRowViews = $derived<ModelRowView[]>(
    compatibleRows.map((r) => {
      // A custom row's saved flags arrive through the same caps endpoint;
      // a legacy alias row has no saved block, so the capability registry's
      // own id-based resolution is the only source left.
      const caps = modelCaps[r.id]
      return {
        id: r.id,
        source: r.source,
        caps: {
          vision: !!caps?.vision,
          reasoning: !!caps?.reasoning,
          search: !!caps?.search,
          free: !!caps?.free,
          jailbreak: !!caps?.jailbreak,
        },
        thinkingLevels: caps?.thinkingLevels ?? [],
        deprecated: deprecationFor(providerId, r.id) !== null,
        // The disabledModels KV scope is keyed by the node's storage alias,
        // which for a compatible node is the node id — the same key the
        // registered branch uses. The gate itself already hides these rows
        // from /v1/models (see models_list.go appendConnectionModels); this
        // flag is what makes them selectable and filterable in the UI.
        disabled: disabledModelIds.includes(r.id),
        testStatus: compatibleTestResults[r.id],
        latencyMs: compatibleTestLatency[r.id],
        addedAt: r.addedAt,
      }
    })
  )

  // The list the toolbar filters and both grids render. Registered providers
  // and compatible nodes now share the same rule: the full row set is
  // filtered, and a disabled row stays visible only while the operator is
  // asking to see disabled or unavailable ones.
  let toolbarRows = $derived<ModelRowView[]>(isCompatibleNode ? compatibleRowViews : registeredRows)
  let filteredRows = $derived(applyModelListFilter(toolbarRows, modelListFilter))
  // The grid iterates in the toolbar's order — a Set would silently fall
  // back to registry order and the A–Z / Z–A pick would do nothing. The
  // grid keeps its own membership rule (visible = not disabled) unless the
  // operator asked to see the unusable ones, and still iterates ModelItem
  // because its template reads isCustom and the static caps.
  let gridModels = $derived<ModelItem[]>(
    filteredRows
      .map((r) => allAvailableModels.find((m) => m.id === r.id))
      .filter(
        (m): m is ModelItem =>
          !!m &&
          (modelListFilter.status.disabled ||
            modelListFilter.status.unavailable ||
            !disabledModelIds.includes(m.id))
      )
  )
  let currentSelection = $derived(selectionState(selectedModelIds, filteredRows))
  // Which capabilities the current rows actually carry, so the chips can
  // hide the ones that would empty the list. Computed from toolbarRows —
  // the unfiltered set — so turning a chip on never makes its siblings
  // disappear mid-interaction.
  let availableCaps = $derived({
    thinking: toolbarRows.some((r) => r.caps.reasoning || r.thinkingLevels.length > 0),
    vision: toolbarRows.some((r) => r.caps.vision),
    search: toolbarRows.some((r) => r.caps.search),
    free: toolbarRows.some((r) => r.caps.free),
    jailbreak: toolbarRows.some((r) => r.caps.jailbreak),
  })
  let selectedRowsHaveCustom = $derived(
    toolbarRows.some((r) => selectedModelIds.has(r.id) && r.source !== 'registry')
  )
  // Suggested free models from the provider's public catalog (upstream parity).
  let suggestedModels = $state<SuggestedModel[]>([])
  let suggestedNotAdded = $derived(
    suggestedModels.filter(
      (m) =>
        !builtInModels.some((b) => b.id === m.id) &&
        !providerCustomModels.some((c) => c.id === m.id)
    )
  )
  let allDisabled = $derived(
    allAvailableModels.length > 0 && disabledModelIds.length >= allAvailableModels.length
  )
  let isSyncingModels = $state(false)
  let modelDeprecationCount = $state(0)

  // Capabilities + thinking levels are resolved server-side (GET /api/models/caps):
  // the catalog ships as a static bundle, but caps depend on the provider
  // registry, the capability tables and the synced models.dev catalog.
  let modelCaps = $state<Record<string, ModelCaps>>({})
  // Options for the per-provider "Thinking:" picker: compatible nodes always
  // offer auto/off/on even with no model capability metadata, and built-in
  // providers include "off" whenever at least one model can disable thinking.
  let providerThinkingLevels = $derived.by(() =>
    computeProviderThinkingOptions({
      modelThinkingLevels: toolbarRows.map((r) => r.thinkingLevels),
      isCompatibleNode,
      currentMode: thinkingLevel,
    }),
  )
  // A picked level only applies to a model that actually supports it, so the
  // displayed id and the copied id never carry a level the provider rejects
  // or a switch mode like auto/off/on.
  function resolveThinkingSuffix(modelId: string): string | null {
    return resolveProviderThinkingSuffix(thinkingLevel, modelCaps[modelId]?.thinkingLevels)
  }
  // Compatible nodes (upstream CompatibleModelsSection): rows = custom models
  // + legacy aliases, both keyed by the node row id; display = node prefix.
  let modelAliases = $state<Record<string, string>>({})
  let newCompatibleModel = $state('')
  let isAddingCompatibleModel = $state(false)
  let isImportingCompatibleModels = $state(false)
  let isImportingLiveCatalogModels = $state(false)
  let compatibleTesting = $state<Record<string, boolean>>({})
  let compatibleTestResults = $state<Record<string, ModelTestStatus>>({})
  let compatibleTestErrors = $state<Record<string, string | null>>({})
  let compatibleTestLatency = $state<Record<string, number>>({})
  let compatibleTestAllRunning = $state(false)
  let isRemovingCompatibleModels = $state(false)
  let canImportCompatible = $derived(providerConnections.some((c) => c.isActive !== 0))

  // Staging panel for "Import from /models": the fetched catalog lives here,
  // not in the active list, until the operator adds a chip. Both import
  // buttons (compatible nodes and the live-catalog providers) share it.
  let showImportPreview = $state(false)
  let isImportPreviewLoading = $state(false)
  let importPreviewModels = $state<ImportPreviewModel[]>([])
  let importPreviewSearch = $state('')
  let importPreviewActiveIds = $derived(
    buildImportPreviewActiveIds(
      compatibleRows.map((r) => r.id),
      providerCustomModels.map((c) => c.id),
      builtInModels.map((b) => b.id),
    )
  )
  let importPreviewTestStatuses = $state<Record<string, ModelTestStatus>>({})
  let importPreviewTestErrors = $state<Record<string, string | null>>({})
  let importPreviewTestLatency = $state<Record<string, number | undefined>>({})
  let isImportPreviewTesting = $state(false)

  function closeImportPreview() {
    showImportPreview = false
    importPreviewSearch = ''
    importPreviewModels = []
    importPreviewTestStatuses = {}
    importPreviewTestErrors = {}
    importPreviewTestLatency = {}
    isImportPreviewTesting = false
  }

  async function openImportPreview(freeOnly = false) {
    if (isImportPreviewLoading) return
    const active = providerConnections.find((c) => c.isActive !== 0)
    if (!active) return
    // Open first, fill second. The panel appears on the click, showing its
    // loading state, instead of the button sitting inert for the length of an
    // upstream fetch (2.6 s for a 460-model catalogue). isImportPreviewLoading
    // drives that state, and the fetch below replaces it with chips.
    isImportPreviewLoading = true
    showImportPreview = true
    try {
      const res = await api.getConnectionModels(active.id)
      const models = res.models || []
      if (models.length === 0) {
        closeImportPreview()
        alert('No models returned from /models.')
        return
      }
      const list: typeof importPreviewModels = []
      for (const m of models) {
        const modelId = typeof m === 'string' ? m : (m.id || m.name || m.model || '')
        if (!modelId) continue
        const providerFree =
          typeof m === 'object' && m !== null && 'isFree' in m && m.isFree === true
        if (freeOnly && !isFreeTierModelId(modelId) && !providerFree) continue
        let caps =
          typeof m === 'object' && m !== null && 'capabilities' in m && m.capabilities
            ? ({ ...(m.capabilities as { vision?: boolean; reasoning?: boolean; free?: boolean }) })
            : undefined
        // Qoder does not suffix free models with "-free"; its catalog carries
        // an is_free flag instead. Carry it into caps so the staged add writes
        // the flag /api/models/caps uses for the Free badge.
        if (providerFree) {
          if (caps) caps.free = true
          else caps = { free: true }
        }
        const obj = typeof m === 'object' && m !== null ? m : ({} as Record<string, unknown>)
        const ctxLen =
          typeof obj.context_length === 'number' ? obj.context_length
          : typeof obj.contextLength === 'number' ? obj.contextLength
          : undefined
        const maxOut =
          typeof obj.max_completion_tokens === 'number' ? obj.max_completion_tokens
          : typeof obj.maxOutputTokens === 'number' ? obj.maxOutputTokens
          : undefined
        list.push({
          id: modelId,
          contextWindow: ctxLen || undefined,
          maxOutput: maxOut || undefined,
          ...(caps ? { caps } : {}),
        })
      }
      list.sort((a, b) => a.id.localeCompare(b.id, undefined, { sensitivity: 'base' }))
      importPreviewModels = list
    } catch (err) {
      closeImportPreview()
      alert(err instanceof Error ? err.message : 'Failed to fetch models')
    } finally {
      isImportPreviewLoading = false
    }
  }

  // A chip add writes the same row the old import-all path wrote: the kind is
  // inferred from the id, and the endpoint-reported limits travel with it so
  // /v1/models keeps publishing them after the row outlives the panel.
  async function handlePreviewAdd(modelId: string) {
    const meta = importPreviewModels.find((m) => m.id === modelId)
    try {
      await api.saveCustomModel(customModelKeyFor(storageAlias, modelId), {
        id: modelId,
        providerAlias: storageAlias,
        type: inferModelKind(modelId),
        ...(meta?.caps ? { caps: meta.caps } : {}),
        ...(meta?.contextWindow ? { contextWindow: meta.contextWindow } : {}),
        ...(meta?.maxOutput ? { maxOutput: meta.maxOutput } : {}),
      })
      await refreshCompatibleModels()
      notifyCustomModelsChanged()
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to add model')
    }
  }

  async function handlePreviewRemove(modelId: string) {
    const row = compatibleRows.find((r) => r.id === modelId)
    try {
      if (row?.source === 'legacyAlias' && row.alias) {
        await api.deleteModelAlias(row.alias)
      } else {
        await api.deleteCustomModel(customModelKeyFor(storageAlias, modelId, row?.kind))
        await pruneDeletedFromDisabled([modelId])
      }
      await refreshCompatibleModels()
      notifyCustomModelsChanged()
    } catch (err) {
      alert(`Failed to remove model: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  // Bulk add for the filtered set: one request for the whole list so a refused
  // id cannot stop the ones after it, and the response names what landed. Each
  // entry carries the same caps and limits a single chip add forwards, or the
  // bulk path would store rows the rest of the gateway cannot size while the
  // one-by-one path sized them correctly.
  async function handlePreviewAddAll(modelIds: string[]) {
    if (isImportPreviewLoading || modelIds.length === 0) return
    isImportPreviewLoading = true
    try {
      const byId = new Map(importPreviewModels.map((m) => [m.id, m]))
      const out = await api.saveCustomModelsBulk({
        providerAlias: storageAlias,
        models: modelIds.map((id) => {
          const meta = byId.get(id)
          return {
            id,
            type: inferModelKind(id),
            ...(meta?.caps?.vision ? { vision: true } : {}),
            ...(meta?.caps?.reasoning ? { reasoning: true } : {}),
            ...(meta?.contextWindow ? { contextWindow: meta.contextWindow } : {}),
            ...(meta?.maxOutput ? { maxOutput: meta.maxOutput } : {}),
          }
        }),
      })
      await refreshCompatibleModels()
      notifyCustomModelsChanged()
      if (out.skipped.length > 0) {
        alert(
          `Added ${out.added.length} of ${modelIds.length}.\n\nNot added:\n` +
            out.skipped.map((s) => `${s.id} — ${s.reason}`).join('\n'),
        )
      }
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to add models')
    } finally {
      isImportPreviewLoading = false
    }
  }

  // Bulk remove for the filtered set. Each id is its own row (or legacy alias),
  // so the deletes are collected and reported together rather than aborting on
  // the first failure.
  async function handlePreviewRemoveAll(modelIds: string[]) {
    if (isImportPreviewLoading || modelIds.length === 0) return
    if (!confirm(`Remove ${modelIds.length} model(s) from ${displayAlias()}? This cannot be undone.`)) return
    isImportPreviewLoading = true
    const failures: string[] = []
    try {
      for (const id of modelIds) {
        const row = compatibleRows.find((r) => r.id === id)
        try {
          if (row?.source === 'legacyAlias' && row.alias) {
            await api.deleteModelAlias(row.alias)
          } else {
            await api.deleteCustomModel(customModelKeyFor(storageAlias, id, row?.kind))
          }
        } catch (err) {
          failures.push(`${id} — ${err instanceof Error ? err.message : String(err)}`)
        }
      }
      await pruneDeletedFromDisabled(
        compatibleRows.filter((r) => r.source === 'custom' && modelIds.includes(r.id)).map((r) => r.id)
      )
      await refreshCompatibleModels()
      notifyCustomModelsChanged()
      if (failures.length > 0) {
        alert(`Removed ${modelIds.length - failures.length} of ${modelIds.length}.\n\nNot removed:\n` + failures.join('\n'))
      }
    } finally {
      isImportPreviewLoading = false
    }
  }

  // Batch probe for the panel's selection. Bounded like Test all
  // (COMPATIBLE_TEST_CONCURRENCY): each probe is a real completion that
  // consumes account quota, so this does not fan out per selected chip.
  async function handlePreviewTestSelected(modelIds: string[]) {
    if (isImportPreviewTesting || modelIds.length === 0) return
    const pid = providerId
    isImportPreviewTesting = true
    try {
      let cursor = 0
      const workers = Array.from({ length: Math.min(COMPATIBLE_TEST_CONCURRENCY, modelIds.length) }, async () => {
        while (cursor < modelIds.length && pid === providerId) {
          await handlePreviewTest(modelIds[cursor++])
        }
      })
      await Promise.allSettled(workers)
    } finally {
      if (pid === providerId) isImportPreviewTesting = false
    }
  }

  // Same probe as the row-level Test button, but the verdict is stored in the
  // panel's own maps so it survives a chip moving between state A and B.
  async function handlePreviewTest(modelId: string) {
    if (importPreviewTestStatuses[modelId] === 'testing') return
    const pid = providerId
    importPreviewTestStatuses[modelId] = 'testing'
    importPreviewTestErrors[modelId] = null
    try {
      const res = await api.testModel(`${storageAlias}/${modelId}`)
      if (pid !== providerId) return
      if (res.latencyMs !== undefined) importPreviewTestLatency[modelId] = res.latencyMs
      const verdict = parseModelTestVerdict(res)
      importPreviewTestStatuses[modelId] = verdict.status
      importPreviewTestErrors[modelId] = verdict.error
    } catch (err) {
      if (pid !== providerId) return
      importPreviewTestStatuses[modelId] = 'error'
      importPreviewTestErrors[modelId] = err instanceof Error ? err.message : 'Model test failed'
    }
  }

  // Settings & Strategies
  let isRoundRobin = $derived(displaySortMode === 'round-robin')
  let stickyLimit = $state('1')
  let thinkingLevel = $state('auto')

  // Proxy Pools
  let proxyPools = $state<ProxyPool[]>([])
  let activeProxyPools = $derived(proxyPools.filter((p) => p.isActive))

  // Selection state
  let selectedConnIds = $state<string[]>([])
  let isAllSelected = $derived(
    providerConnections.length > 0 && selectedConnIds.length === providerConnections.length
  )

  // One-by-One Health Check state
  // ONE_BY_ONE_DELAY_MS mirrors upstream: a pause between connections so a
  // provider is not hit with back-to-back probes.
  const ONE_BY_ONE_DELAY_MS = 1000
  let isTestingOneByOne = $state(false)
  let isStoppingOneByOne = $state(false)
  let isStopTesting = $state(false)
  let oneByOneCurrentId = $state<string | null>(null)
  let oneByOneSummary = $state<
    { total: number; completed: number; passed: number; failed: number; stopped: boolean } | null
  >(null)
  // Written by both the sweep and the per-row refresh (PR #196); the shared
  // ProbeStatus keeps those two writers from drifting apart.
  let oneByOneStatuses = $state<Record<string, ProbeStatus>>({})

  // Row UI state
  let activeProxyDropdownId = $state<string | null>(null)
  let dropdownPos = $state<{ top: number; right: number }>({ top: 0, right: 0 })
  let updatingProxyConnId = $state<string | null>(null)
  let copiedModelId = $state<string | null>(null)
  let modelTestStatuses = $state<Record<string, ModelTestStatus>>({})
  let modelTestErrors = $state<Record<string, string | null>>({})
  // Round-trip time of each probe, in ms. Absent means "never measured" —
  // which the latency sort reads as "put this row last", so it must stay
  // absent rather than default to 0.
  let modelTestLatency = $state<Record<string, number | undefined>>({})
  let activeModelTestError = $state<string | null>(null)
  let checkAllSummary = $state<CheckAllSummary | null>(null)

  // Modals state
  let showRiskNoticeModal = $state(false)
  let showOAuthModal = $state(false)
  let oauthAuthUrl = $state('')
  let copiedAuthUrl = $state(false)
  let callbackInput = $state('')
  let oauthError = $state<string | null>(null)
  let isConnecting = $state(false)
  let clineCodeVerifier = $state('')
  let clineRedirectUri = $state('')
  let pkceCodeVerifier = $state('')
  let pkceState = $state('')
  let pkceRedirectUri = $state('')
  let autoclawDeviceId = $state('')
  let autoclawCaptchaHost = $state<HTMLElement | null>(null)
  let autoclawCaptchaBusy = $state(false)
  let gitlabBaseUrl = $state('')
  let gitlabClientId = $state('')
  let gitlabClientSecret = $state('')
  let customState = $state('')
  let customVerifier = $state('')
  let customSystemId = $state('')
  let deviceUserCode = $state('')
  let deviceCode = $state('')
  let deviceSession: Record<string, unknown> = $state({})
  let deviceInterval = $state(5)
  let devicePollTimer: ReturnType<typeof setInterval> | null = $state(null)
  // Kiro method selection (upstream KiroAuthModal/KiroOAuthWrapper parity):
  // builder-id | idc | api-key | import | import-cli-proxy | social-google | social-github
  let kiroMethod = $state<string | null>(null)
  let kiroIdcStartUrl = $state('')
  let kiroIdcRegion = $state('us-east-1')
  let kiroApiKey = $state('')
  let kiroApiKeyRegion = $state('us-east-1')
  let kiroRefreshToken = $state('')
  let kiroCliProxyJson = $state('')
  let kiroSocialAuthUrl = $state('')
  let kiroSocialCallback = $state('')
  let kiroSocialCodeVerifier = $state('')
  // OAuth auto-handoff: callback tab writes to storage + BroadcastChannel,
  // this modal restores the pending session and auto-submits.
  let autoSubmitted = $state(false)
  // Codex completes its login on a server-owned loopback listener, so the
  // modal watches the server instead of the browser callback page.
  let codexPollTimer: ReturnType<typeof setInterval> | null = $state(null)

  function dashboardCallback(): string {
    return dashboardCallbackURL(dashboardOrigin())
  }

  function loopbackCallback(): string {
    if (typeof window === 'undefined') return 'http://localhost:8080/callback'
    return oauthLoopbackCallbackURL(window.location.port, window.location.protocol === 'https:')
  }

  function rememberPending(p: { state: string; verifier?: string; redirectUri?: string; extra?: Record<string, string> }) {
    if (typeof window === 'undefined') return
    try {
      savePending(window.localStorage, { provider: providerId, ...p })
    } catch {
      /* storage blocked — degrade to manual paste */
    }
  }

  function consumeOAuthCallback(): boolean {
    if (typeof window === 'undefined' || autoSubmitted || isConnecting || !showOAuthModal) return false
    let cb
    try {
      cb = readCallback(window.localStorage)
    } catch {
      return false
    }
    if (!cb || (!cb.raw && !cb.error)) return false
    if (cb.error) {
      oauthError = `Login failed: ${cb.error}${cb.errorDesc ? ` — ${cb.errorDesc}` : ''}`
      try {
        clearCallback(window.localStorage)
      } catch {
        /* noop */
      }
      return true
    }
    let pendings
    try {
      pendings = loadPendings(window.localStorage)
    } catch {
      return false
    }
    const pending = matchPending(pendings, providerId, cb.state)
    if (!pending || pending.provider !== providerId) return false
    // Restore session values saved at authorize time.
    if (pending.verifier) {
      if (isClineOAuth) clineCodeVerifier = pending.verifier
      else if (isPKCEOAuth) pkceCodeVerifier = pending.verifier
      else customVerifier = pending.verifier
    }
    if (pending.redirectUri) {
      if (isClineOAuth) clineRedirectUri = pending.redirectUri
      else pkceRedirectUri = pending.redirectUri
    }
    const extra = pending.extra || {}
    if (extra.state) {
      if (isCustomOAuth) customState = extra.state
      else pkceState = extra.state
    }
    if (providerId === 'gitlab') {
      if (extra.baseUrl) gitlabBaseUrl = extra.baseUrl
      if (extra.clientId) gitlabClientId = extra.clientId
      if (extra.clientSecret) gitlabClientSecret = extra.clientSecret
    }
    if (extra.systemId) customSystemId = extra.systemId
    callbackInput = cb.raw
    try {
      clearPending(window.localStorage, pending.provider, pending.state)
      clearCallback(window.localStorage)
    } catch {
      /* noop */
    }
    autoSubmitted = true
    void submitManualCallback()
    return true
  }

  // Listen for the callback tab while the OAuth modal is open.
  $effect(() => {
    if (!showOAuthModal || typeof window === 'undefined') return
    autoSubmitted = false
    let cancelled = false
    let serverPollInFlight = false
    consumeOAuthCallback()

    async function pollServerCallback() {
      if (cancelled || serverPollInFlight || autoSubmitted || isConnecting || !showOAuthModal || providerId === 'codex') {
        return
      }
      let pending
      try {
        pending = matchPending(loadPendings(window.localStorage), providerId, '')
      } catch {
        return
      }
      if (!pending?.state) return
      serverPollInFlight = true
      try {
        const res = await api.getOAuthCallbackResult(pending.state)
        if (!cancelled && res.found && (res.raw || res.error)) {
          try {
            writeCallback(window.localStorage, {
              state: res.state || pending.state,
              raw: res.raw || '',
              error: res.error || '',
              errorDesc: res.errorDesc || '',
            })
          } catch {
            /* storage blocked */
          }
          consumeOAuthCallback()
        }
      } catch {
        /* retry on next poll */
      } finally {
        serverPollInFlight = false
      }
    }

    const onStorage = (e: StorageEvent) => {
      if (e.key === OAUTH_CALLBACK_KEY || e.key === null) consumeOAuthCallback()
    }
    window.addEventListener('storage', onStorage)
    const onWindowMessage = (e: MessageEvent) => {
      const trustedOrigin = e.origin === window.location.origin || e.origin === new URL(loopbackCallback()).origin
      if (!trustedOrigin) return
      if (e.data?.type === 'oauth_callback' && e.data?.data) {
        const data = e.data.data as {
          code?: string
          token?: string
          raw?: string
          state?: string
          error?: string
          errorDescription?: string
        }
        if (data.error) {
          oauthError = `Login failed: ${data.error}${data.errorDescription ? ` — ${data.errorDescription}` : ''}`
          return
        }
        const raw = data.code || data.token || data.raw || ''
        if (raw) {
          try {
            writeCallback(window.localStorage, { state: data.state || '', raw, error: '', errorDesc: '' })
          } catch {
            /* storage blocked */
          }
          consumeOAuthCallback()
        }
        return
      }
      if (e.data?.type === '9router-oauth-success' && e.data?.provider === 'antigravity') {
        showOAuthModal = false
        onRefresh()
      } else if (e.data?.type === '9router-oauth-error' && e.data?.provider === 'antigravity') {
        oauthError = `Login failed: ${e.data.error || 'Unknown error'}`
      }
    }
    window.addEventListener('message', onWindowMessage)
    let bc: BroadcastChannel | null = null
    try {
      bc = new BroadcastChannel(OAUTH_CHANNEL)
      bc.onmessage = (e) => {
        if (e.data?.provider === 'antigravity' && e.data?.success) {
          showOAuthModal = false
          onRefresh()
          return
        }
        if (e.data?.provider === 'antigravity' && e.data?.error) {
          oauthError = `Login failed: ${e.data.error}`
          return
        }
        consumeOAuthCallback()
      }
    } catch {
      /* BroadcastChannel unavailable — poll covers it */
    }
    const timer = setInterval(() => {
      if (!consumeOAuthCallback()) void pollServerCallback()
    }, 1500)
    return () => {
      cancelled = true
      window.removeEventListener('storage', onStorage)
      window.removeEventListener('message', onWindowMessage)
      try {
        bc?.close()
      } catch {
        /* noop */
      }
      clearInterval(timer)
    }
  })
  let isSpecialOAuth = $derived(
    providerId === 'cursor' || providerId === 'kimchi' || providerId === 'xiaomi-mimo'
  )
  let specialToken = $state('')
  let specialExtra = $state('')
  let specialBaseUrl = $state('')

  let showApplyProxyModal = $state(false)
  let isApplyingProxy = $state(false)
  // Non-null while a reorder request is in flight; the chevrons disable on it
  // so a second click cannot fire a swap computed from a stale list.
  let reorderingConnId = $state<string | null>(null)
  // Bulk-apply progress + abort flag for the Apply Proxy modal.
  let applyProxyDone = $state(0)
  let applyProxyAbort = $state(false)
  let proxyPoolSearch = $state('')

  let filteredProxyPools = $derived.by(() => {
    const q = proxyPoolSearch.trim().toLowerCase()
    if (!q) return proxyPools
    return proxyPools.filter(
      (p) => p.name.toLowerCase().includes(q) || (p.proxyUrl ?? '').toLowerCase().includes(q)
    )
  })

  // The connection whose Edit Connection modal is open; null when closed. The
  // modal owns its own fields and payload (issue #158).
  let editingConnection = $state<ProviderConnection | null>(null)

  let showAddKeyModal = $state(false)
  let addConnectionError = $state('')
  let showAddCustomModelModal = $state(false)
  let editingModel = $state<CustomModelData | null>(null)
  // Per-model capability editor (the model editor): one modal, pointed at
  // whichever row's tune button was pressed.
  let showCapsEditor = $state(false)
  let capsEditorProvider = $state('')
  let capsEditorModel = $state('')

  // After an edit the pinned fields outrank detection, so the row's capability
  // chips are now stale. One read of the provider's capability map refreshes
  // every row on this view, which is cheaper than a per-model endpoint and is
  // the same call the initial load makes.
  async function refreshModelCaps(provider: string) {
    if (!provider) return
    try {
      const data = await api.getModelCaps(provider)
      const next = data?.caps || {}
      // Only overlay entries the server returned; a model absent from the map
      // keeps its previous chips rather than blinking to all-false.
      modelCaps = { ...modelCaps, ...next }
    } catch {
      // A failed refresh leaves the last known chips in place. The edit itself
      // already succeeded, so a stale icon is better than an error state.
    }
  }
  let showEditNodeModal = $state(false)
  let showExportKeysModal = $state(false)
  let showShareProviderModal = $state(false)
  // Everything the Share modal can offer in a multi-provider set: the custom
  // nodes (which carry their own endpoint) plus the registered providers this
  // instance actually holds a connection for. A provider with no credential is
  // not shareable — the receiver would get a row that cannot answer.
  let shareableProviders = $derived.by(() => {
    const withConnections = new Set(providerConnections.filter((c) => c.isActive !== 0).map((c) => c.provider))
    const out: Array<{ id: string; name: string; isCompatible: boolean }> = []
    for (const n of providerNodes) out.push({ id: n.id, name: n.name || n.id, isCompatible: true })
    for (const item of PROVIDER_CATALOG) {
      if (withConnections.has(item.id) || withConnections.has(item.alias || '')) {
        out.push({ id: item.id, name: item.name || item.id, isCompatible: false })
      }
    }
    return out
  })
  let showHeaderOverrides = $state(false)
  let showFreePiConnect = $state(false)
  let isFreePi = $derived(providerId === 'free-pi' || storageAlias === 'fp' || storageAlias === 'free-pi')
  let freePiConn = $derived(
    providerConnections.find((c) => c.isActive === 1) ?? providerConnections[0] ?? null
  )
  let freePiResetBusy = $state(false)
  let freePiResetResult = $state<string>('')
  // Freebuff specific state & session tracking
  let isFreebuff = $derived(
    providerId === 'freebuff' || storageAlias === 'fb' || storageAlias === 'freebuff'
  )
  // DeepSeek's credential is renewed by a browser, not by the client: the
  // site's userToken is only issued by a real sign-in, and the WAF's cookie
  // is only renewed by the browser that solves its challenge. So the renewal
  // opens a browser and waits for a human.
  let isDeepSeekWeb = $derived(providerId === 'deepseek-web')
  let renewingConnId = $state<string | null>(null)
  // The session API has to be asked about an account that can actually serve.
  // Connections are ordered by priority, and a disabled one can sort first —
  // its rejected credential reports `banned`/`unauthorized` and blanks the
  // panel while the live seat sits on the next account.
  let selectedFreebuffConnId = $state<string>('')
  let freebuffSessions = $state<Record<string, FreebuffSessionStatusResponse>>({})
  let targetFreebuffConn = $derived.by(() => {
    if (selectedFreebuffConnId) {
      const found = providerConnections.find((c) => c.id === selectedFreebuffConnId)
      if (found) return found
    }
    return providerConnections.find((c) => c.isActive === 1) ?? providerConnections[0]
  })
  let freebuffSession = $state<FreebuffSessionStatusResponse | null>(null)
  let isLoadingSession = $state(false)
  let isAuthorizingFreebuff = $state(false)
  let freebuffPollTimer = $state<ReturnType<typeof setInterval> | null>(null)
  let currentFreebuffInit = $state<{
    fingerprintId: string
    fingerprintHash: string
    expiresAt: string | number
    loginUrl: string
  } | null>(null)

  async function loadFreebuffSession() {
    if (!isFreebuff || providerConnections.length === 0) {
      freebuffSession = null
      return
    }
    const target = targetFreebuffConn
    if (!target) {
      freebuffSession = null
      return
    }
    isLoadingSession = true
    try {
      const res = await api.getFreebuffSessionStatus(target.id)
      freebuffSession = res
      if (res && target.id) {
        freebuffSessions = { ...freebuffSessions, [target.id]: res }
      }
      for (const c of providerConnections) {
        if (c.id !== target.id) {
          api.getFreebuffSessionStatus(c.id).then((st) => {
            if (st) {
              freebuffSessions = { ...freebuffSessions, [c.id]: st }
            }
          }).catch(() => {})
        }
      }
    } catch (err) {
      console.error('Failed to fetch Freebuff session status:', err)
      freebuffSession = null
    } finally {
      isLoadingSession = false
    }
  }

  function selectFreebuffAccount(connId: string) {
    selectedFreebuffConnId = connId
    loadFreebuffSession()
  }

  let sessionExpiresInMin = $derived.by(() => {
    if (!freebuffSession?.expiresAt) return null
    const exp = new Date(freebuffSession.expiresAt).getTime()
    const diffMs = exp - Date.now()
    return Math.max(0, Math.round(diffMs / 60000))
  })

  function checkIsActiveSession(modelId: string): boolean {
    if (!isFreebuff || freebuffSession?.status !== 'active' || !freebuffSession?.currentModel) {
      return false
    }
    const cur = freebuffSession.currentModel.toLowerCase().trim()
    const mid = modelId.toLowerCase().trim()
    return mid === cur || mid.endsWith('/' + cur) || cur.endsWith('/' + mid)
  }

  // Ends the active Freebuff session and re-admits it on the chosen model.
  // Freebuff serves one model per session and a session lives an hour even when
  // idle, so this is the only way to change models without waiting it out —
  // and it must stay an explicit user action (each switch spends a session).
  async function switchFreebuffModel(model: string) {
    const target = targetFreebuffConn
    const res = await api.switchFreebuffSession(model, target?.id)
    await loadFreebuffSession()
    onRefresh()
    return res
  }

  async function startFreebuffFlow() {
    try {
      isAuthorizingFreebuff = true
      oauthError = null
      callbackInput = ''
      copiedAuthUrl = false
      const init = await api.initiateFreebuff()
      currentFreebuffInit = {
        fingerprintId: init.fingerprintId,
        fingerprintHash: init.fingerprintHash,
        expiresAt: init.expiresAt,
        loginUrl: init.loginUrl
      }
      oauthAuthUrl = init.loginUrl
      showOAuthModal = true

      if (typeof window !== 'undefined' && init.loginUrl) {
        window.open(init.loginUrl, '_blank')
      }

      if (freebuffPollTimer) clearInterval(freebuffPollTimer)
      freebuffPollTimer = setInterval(async () => {
        try {
          if (!showOAuthModal) {
            if (freebuffPollTimer) {
              clearInterval(freebuffPollTimer)
              freebuffPollTimer = null
            }
            isAuthorizingFreebuff = false
            return
          }
          const res = await api.pollFreebuff(init.fingerprintId, init.fingerprintHash, init.expiresAt)
          if (res?.status === 'authorized') {
            if (freebuffPollTimer) {
              clearInterval(freebuffPollTimer)
              freebuffPollTimer = null
            }
            isAuthorizingFreebuff = false
            showOAuthModal = false
            onRefresh()
            loadFreebuffSession()
          }
        } catch {}
      }, 2500)
    } catch (err) {
      isAuthorizingFreebuff = false
      alert(`Failed to start Freebuff flow: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  // Load models, settings, proxy pools
  async function loadData() {
    const pid = providerId
    routingSettingsLoading = true
    connectionStrategyNotice = ''
    const settingsRequest = api.getSettings()
      .then((result) => {
        if (pid === providerId) settings = result
        return result
      })
      .catch(() => {
        if (pid === providerId) {
          settings = null
          connectionStrategyNotice = 'Could not load routing settings. Reload to retry.'
        }
        return null
      })
      .finally(() => {
        if (pid === providerId) routingSettingsLoading = false
      })
    try {
      const [modelsData, settingsData, poolsData, aliasesData, capsData] = await Promise.all([
        fetchProviderModelsData(providerId, storageAlias),
        settingsRequest,
        api.getProxyPools().catch(() => []),
        api.getModelAliases().catch(() => ({ aliases: {} })),
        // The caps endpoint answers for compatible nodes too: a node with
        // only imported models has no static catalog, so the handler falls
        // back to the custom rows' saved flags (model_caps.go). Skipping
        // the call here left every capability chip reading all-false on a
        // custom provider, which is the one place an operator needs them.
        //
        // The second call is for the custom rows: they are stored under the
        // provider's alias ("ds"), which the handler resolves separately
        // from the provider id ("deepseek") — and a row saved under the
        // alias is absent from the id's map. Both are merged below, the
        // alias answer winning only where the id's map has nothing, so a
        // static catalog entry is never overwritten by a custom row.
        PROVIDER_CATALOG_MAP.has(providerId) || PROVIDER_CATALOG_MAP.has(storageAlias) || isCompatibleNode
          ? api.getModelCaps(providerId).catch(() => ({ caps: {} as Record<string, ModelCaps> }))
          : Promise.resolve({ caps: {} as Record<string, ModelCaps> }),
      ])
      if (pid !== providerId) return
      const capsById = capsData?.caps || {}
      // Same guard as the call above: an alias equal to the id would spend a
      // second round trip on a map we already have.
      let capsMerged = capsById
      if (storageAlias && storageAlias !== providerId) {
        const aliasCaps = await api
          .getModelCaps(storageAlias)
          .catch(() => ({ caps: {} as Record<string, ModelCaps> }))
        if (pid !== providerId) return
        const aliasMap = aliasCaps?.caps || {}
        for (const [id, entry] of Object.entries(aliasMap)) {
          if (!capsMerged[id]) capsMerged[id] = entry
        }
      }
      customModels = modelsData.customModels
      disabledModelIds = modelsData.disabledModelIds
      modelAliases = aliasesData?.aliases || {}
      proxyPools = poolsData
      modelCaps = capsMerged

      // Suggested free models from the provider's public catalog (if configured in upstream registry).
      const fetcher = selectedCatalogItem?.modelsFetcher
      if (fetcher?.url && fetcher?.type) {
        fetchSuggestedModels(fetcher).then((list) => {
          suggestedModels = list
        })
      } else {
        suggestedModels = []
      }

      // Extract Round Robin strategy
      const strategy = settingsData?.providerStrategies?.[providerId]
      stickyLimit = String(strategy?.stickyRoundRobinLimit ?? 1)

      // Extract Thinking Level
      const thinking = (settingsData as any)?.providerThinking?.[providerId]
      thinkingLevel = thinking?.mode || 'auto'
      // Extract free provider proxy & rotation settings
      if (strategy && !isSavingFreeProxy) {
        freeProxyPoolId = strategy.proxyPoolId || 'none'
        freeRotateStrategy = (strategy.rotateStrategy as 'none' | 'round-robin' | 'random') || 'none'
      }
      // These reads also give the server fresh reset deadlines for ordering.
      const usageReads = providerConnections.map(async (c) => {
        const usage = await api.getConnectionUsage(c.id)
        if (pid === providerId && usage && !usage.error) connectionQuotas[c.id] = usage
      })
      void Promise.allSettled(usageReads).then(() => {
        if (pid === providerId) quotaReadRevision += 1
      })
      if (isFreebuff) {
        loadFreebuffSession()
      }
    } catch (err) {
      console.error('Failed to load provider details:', err)
    }
  }

  async function handleFreeProxyChange(newPool: string, newRotate: 'none' | 'round-robin' | 'random') {
    freeProxyPoolId = newPool
    freeRotateStrategy = newRotate
    isSavingFreeProxy = true
    try {
      const currentStrategies = { ...(settings?.providerStrategies || {}) }
      const currentStrat = { ...(currentStrategies[providerId] || {}) }
      if (newPool === 'none' || !newPool) {
        delete currentStrat.proxyPoolId
      } else {
        currentStrat.proxyPoolId = newPool
      }
      if (newRotate === 'none' || !newRotate) {
        delete currentStrat.rotateStrategy
      } else {
        currentStrat.rotateStrategy = newRotate
      }
      if (Object.keys(currentStrat).length === 0) {
        delete currentStrategies[providerId]
      } else {
        currentStrategies[providerId] = currentStrat
      }
      await api.updateSettings({ providerStrategies: currentStrategies })
      if (settings) settings.providerStrategies = currentStrategies
      savedFreeProxy = true
      setTimeout(() => (savedFreeProxy = false), 1500)
    } catch (err) {
      console.error('Failed to save proxy config:', err)
    } finally {
      isSavingFreeProxy = false
    }
  }
  function getCooldownInfo(conn: ProviderConnection): { label: string; title: string; isExhausted: boolean; isLock?: boolean } | null {
    // 1. Check modelLock_* and rateLimitedUntil across conn, conn.data, and providerSpecificData (matching upstream ⏱ {timeLeft})
    const dataObj = conn.providerSpecificData as Record<string, unknown> | undefined
    const rawData = (conn as unknown as { data?: Record<string, unknown> }).data
    const allProps = {
      ...(typeof rawData === 'object' && rawData ? rawData : {}),
      ...(typeof dataObj === 'object' && dataObj ? dataObj : {}),
      ...conn
    }
    const locks = Object.entries(allProps).filter(
      ([k, v]) => (k.startsWith('modelLock_') || k === 'rateLimitedUntil') && v && new Date(v as string).getTime() > currentTime
    )
    if (locks.length > 0) {
      let maxLock = 0
      for (const [_, v] of locks) {
        const t = new Date(v as string).getTime()
        if (t > maxLock) maxLock = t
      }
      const diff = Math.max(0, Math.floor((maxLock - currentTime) / 1000))
      const timeLeft =
        diff < 60
          ? `${diff}s`
          : diff < 3600
            ? `${Math.floor(diff / 60)}m ${diff % 60}s`
            : `${Math.floor(diff / 3600)}h ${Math.floor((diff % 3600) / 60)}m`
      return {
        label: `⏱ ${timeLeft}`,
        title: `Model rate limit lock active until ${new Date(maxLock).toLocaleTimeString()}`,
        isExhausted: false,
        isLock: true
      }
    }

    // 2. Check live quota data for exhausted models (remaining <= 0) and resetAt.
    //    A pool with total <= 0 is not an exhausted pool — it means the account
    //    has no allocation at all (Qoder credits report total 0, and its
    //    "expiresAt" is a 9999-12-31 sentinel), so counting it produced
    //    "Quota Exhausted (0%): Resets in 2912172d 1h" on a perfectly healthy
    //    connection. Only a pool that was actually granted something can run
    //    out of it.
    const usage = connectionQuotas[conn.id]
    if (usage?.quotas) {
      const quotaEntries = Object.entries(usage.quotas)
      const exhausted = quotaEntries.filter(([_, q]) => {
        const total = Number(q.total)
        if (!Number.isFinite(total) || total <= 0) return false
        return (
          (q.remainingPercentage !== undefined && Number(q.remainingPercentage) <= 0) ||
          (q.remaining !== undefined && Number(q.remaining) <= 0)
        )
      })
      if (exhausted.length > 0) {
        let earliestReset = 0
        let resetModel = ''
        for (const [m, q] of exhausted) {
          if (q.resetAt) {
            const t = new Date(q.resetAt).getTime()
            if (t > currentTime && (earliestReset === 0 || t < earliestReset)) {
              earliestReset = t
              resetModel = q.displayName || m
            }
          }
        }
        if (earliestReset > currentTime) {
          const diff = earliestReset - currentTime
          const hours = Math.floor(diff / (1000 * 60 * 60))
          const mins = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60))
          const secs = Math.floor((diff % (1000 * 60)) / 1000)
          const timeStr =
            hours >= 24
              ? `${Math.floor(hours / 24)}d ${hours % 24}h`
              : hours > 0
                ? `${hours}h ${mins}m`
                : `${mins}m ${secs}s`
          return {
            label: `Quota Exhausted (0%): Resets in ${timeStr}`,
            title: `Quota exhausted for ${resetModel}. Reset at ${new Date(earliestReset).toLocaleString()}`,
            isExhausted: true
          }
        }
      }
    }
    // 4. Check errorCode 429 or lastError indicating rate limit / quota
    const errCode = (conn as unknown as { errorCode?: number }).errorCode
    const lastErr = normalizeLastError(conn.lastError) || ''
    if (
      errCode === 429 ||
      lastErr.includes('429') ||
      lastErr.toLowerCase().includes('quota') ||
      lastErr.toLowerCase().includes('exhausted')
    ) {
      const match = lastErr.match(/Resets in ([^.]+)/i)
      if (match) {
        return {
          label: `Quota Exhausted (429): Resets in ${match[1].trim()}`,
          title: lastErr,
          isExhausted: true
        }
      }
      return {
        label: 'Quota Exhausted (429)',
        title: lastErr || 'HTTP 429 Rate Limit / Quota Exhausted',
        isExhausted: true
      }
    }

    return null
  }

  let lastLoadedProviderId = ''
  $effect(() => {
    const pid = providerId
    if (pid) {
      untrack(() => {
        if (lastLoadedProviderId !== pid) {
          lastLoadedProviderId = pid
          suggestedModels = []
          thinkingLevel = 'auto'
        }
        loadData()
      })
    }
  })

  // Strategy saves
  async function saveProviderStrategy(mode: ConnectionSortMode) {
    if (savingConnectionStrategy) return
    const pid = providerId
    savingConnectionStrategy = true
    pendingConnectionStrategy = mode
    connectionStrategyNotice = 'Saving routing order…'
    const limit = Math.max(1, Math.floor(Number(stickyLimit)) || 1)
    try {
      const updated = await api.patchSettings({
        providerStrategies: {
          [pid]: {
            fallbackStrategy: mode,
            ...(mode === 'round-robin' && { stickyLimit: limit, stickyRoundRobinLimit: limit }),
          },
        },
      }) as Settings
      const confirmed = updated.providerStrategies?.[pid] ? updated : await api.getSettings()
      if (confirmed.providerStrategies?.[pid]?.fallbackStrategy !== mode) {
        throw new Error('The server did not confirm the selected order.')
      }
      if (pid === providerId) {
        settings = confirmed
        connectionStrategyNotice = 'Routing order saved.'
      }
    } catch (err) {
      if (pid === providerId) {
        stickyLimit = String(settings?.providerStrategies?.[pid]?.stickyRoundRobinLimit ?? 1)
        connectionStrategyNotice = `Could not save routing order: ${err instanceof Error ? err.message : String(err)}`
      }
    } finally {
      pendingConnectionStrategy = null
      savingConnectionStrategy = false
    }
  }

  function toggleRoundRobin() {
    return saveProviderStrategy(isRoundRobin ? 'priority' : 'round-robin')
  }

  function handleStickyLimitChange() {
    if (isRoundRobin) return saveProviderStrategy('round-robin')
  }

  async function handleThinkingChange(val: string) {
    const prevLevel = thinkingLevel
    thinkingLevel = val
    const prevSettings = (settings as any)?.providerThinking
    try {
      const current = prevSettings || {}
      const updated = { ...current }
      if (val && val !== 'auto') {
        updated[providerId] = { mode: val }
      } else {
        delete updated[providerId]
      }
      await api.updateSettings({ providerThinking: updated })
      if (settings) (settings as any).providerThinking = updated
    } catch (err) {
      thinkingLevel = prevLevel
      if (settings) (settings as any).providerThinking = prevSettings
      console.error('Error saving provider thinking:', err)
    }
  }

  // Selection handlers
  function toggleSelectAll() {
    if (isAllSelected) {
      selectedConnIds = []
    } else {
      selectedConnIds = providerConnections.map((c) => c.id)
    }
  }

  function toggleSelect(id: string) {
    if (selectedConnIds.includes(id)) {
      selectedConnIds = selectedConnIds.filter((x) => x !== id)
    } else {
      selectedConnIds = [...selectedConnIds, id]
    }
  }

  async function handleDeleteSelected() {
    if (selectedConnIds.length === 0) return
    if (!confirm(`Delete ${selectedConnIds.length} selected connection(s)? This cannot be undone.`)) return
    let failed = 0
    for (const id of selectedConnIds) {
      try {
        await api.deleteConnection(id)
      } catch (e) {
        console.error('Error deleting connection:', e)
        failed++
      }
    }
    selectedConnIds = []
    onRefresh()
    if (failed > 0) {
      alert(`Deleted with ${failed} failed request(s).`)
    }
  }

  // One-by-One Health Test (upstream handleRunOneByOneTest): sequential probes
  // with a pause between them, a live summary, and a cooperative stop.
  async function runOneByOneTest() {
    if (isTestingOneByOne || providerConnections.length === 0) return

    const queued: Record<string, { state: 'queued' | 'testing' | 'success' | 'failed'; error?: string | null }> = {}
    for (const c of providerConnections) {
      queued[c.id] = { state: 'queued', error: null }
    }

    isStopTesting = false
    isStoppingOneByOne = false
    oneByOneCurrentId = null
    oneByOneStatuses = queued
    oneByOneSummary = {
      total: providerConnections.length,
      completed: 0,
      passed: 0,
      failed: 0,
      stopped: false
    }
    isTestingOneByOne = true

    let passed = 0
    let failed = 0

    try {
      for (let index = 0; index < providerConnections.length; index += 1) {
        if (isStopTesting) {
          oneByOneSummary = {
            total: providerConnections.length,
            completed: index,
            passed,
            failed,
            stopped: true
          }
          break
        }

        const conn = providerConnections[index]
        oneByOneCurrentId = conn.id
        oneByOneStatuses = { ...oneByOneStatuses, [conn.id]: testingStatus() }

        try {
          const res = await api.testConnection(conn.id)
          if (res?.valid) {
            passed += 1
          } else {
            failed += 1
          }
          oneByOneStatuses = { ...oneByOneStatuses, [conn.id]: probeOutcomeFrom(res) }
        } catch (err) {
          failed += 1
          oneByOneStatuses = { ...oneByOneStatuses, [conn.id]: probeOutcomeFromError(err) }
        }

        oneByOneSummary = {
          total: providerConnections.length,
          completed: index + 1,
          passed,
          failed,
          stopped: false
        }

        if (index < providerConnections.length - 1) {
          await new Promise((r) => setTimeout(r, ONE_BY_ONE_DELAY_MS))
        }
      }
    } finally {
      oneByOneCurrentId = null
      isTestingOneByOne = false
      isStoppingOneByOne = false
      isStopTesting = false
      onRefresh()
    }
  }

  function stopOneByOneTest() {
    if (!isTestingOneByOne) return
    isStopTesting = true
    isStoppingOneByOne = true
  }

  // Per-row refresh: probe one account straight from its row instead of
  // opening the edit modal. Reuses the one-by-one badge state so the row
  // shows the live testing/success/failed indicator for free.
  async function refreshOneConnection(conn: ProviderConnection) {
    if (!canProbeRow(isTestingOneByOne, oneByOneStatuses[conn.id])) return
    oneByOneStatuses = { ...oneByOneStatuses, [conn.id]: testingStatus() }
    try {
      const res = await api.testConnection(conn.id)
      oneByOneStatuses = { ...oneByOneStatuses, [conn.id]: probeOutcomeFrom(res) }
    } catch (err) {
      oneByOneStatuses = { ...oneByOneStatuses, [conn.id]: probeOutcomeFromError(err) }
    } finally {
      onRefresh()
    }
  }

  /**
   * Renew one DeepSeek Web connection's credential.
   *
   * A browser opens and waits for the sign-in, so the operator has to be
   * there for it. The credential that comes back is written to the row, so
   * there is nothing to paste.
   */
  async function renewDeepSeekCredential(conn: ProviderConnection) {
    if (renewingConnId) return
    renewingConnId = conn.id
    try {
      await api.renewDeepSeekCredential(conn.id)
      alert('The credential was renewed.')
      onRefresh()
    } catch (err) {
      alert(`The renewal failed: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      renewingConnId = null
    }
  }

  // Priority reordering.
  // Single server-side transactional call instead of two independent PUTs:
  // a partial failure between those two writes left two rows sharing a
  // priority, and a stable sort over tied priorities made every later click a
  // literal no-op — the pair became permanently un-reorderable through the UI.
  // The in-flight flag also stops a second click from firing a swap computed
  // from the same stale list (last-write-wins, so the list appeared frozen).
  async function swapPriority(idx: number, delta: -1 | 1) {
    const conn = providerConnections[idx]
    if (!conn || reorderingConnId) return
    const target = providerConnections[idx + delta]
    if (!target) return

    reorderingConnId = conn.id
    try {
      await api.reorderConnection(conn.id, delta < 0 ? 'up' : 'down')
      onRefresh()
    } catch (err) {
      alert(`Reorder failed: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      reorderingConnId = null
    }
  }

  // Single connection toggling & deleting
  async function toggleConnectionActive(conn: ProviderConnection) {
    try {
      await api.updateConnection(conn.id, { isActive: conn.isActive === 1 ? 0 : 1 })
      onRefresh()
    } catch (err) {
      alert(`Toggle failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  async function handleDeleteConnection(conn: ProviderConnection) {
    if (!confirm(`Delete connection "${formatEmailLabel(conn.name || conn.id, $emailPrivacy)}"? This cannot be undone.`)) return
    try {
      await api.deleteConnection(conn.id)
      onRefresh()
    } catch (err) {
      alert(`Delete failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  // Proxy assignment
  // The payload carries the binding in both places: upstream stores it under
  // providerSpecificData.proxyPoolId, while this backend's proxy resolver reads
  // the top-level field.
  function proxyAssignmentPayload(poolId: string | null) {
    return {
      proxyPoolId: poolId,
      providerSpecificData: { proxyPoolId: poolId }
    }
  }

  function toggleProxyDropdown(connId: string, rect: DOMRect) {
    activeProxyDropdownId = connId
    dropdownPos = {
      top: rect.bottom + 4,
      right: Math.max(8, window.innerWidth - rect.right)
    }
  }

  function closeProxyDropdown() {
    activeProxyDropdownId = null
  }

  async function assignProxyPool(conn: ProviderConnection, poolId: string | null) {
    activeProxyDropdownId = null
    updatingProxyConnId = conn.id
    try {
      await api.updateConnection(conn.id, proxyAssignmentPayload(poolId))
      onRefresh()
    } catch (err) {
      alert(`Failed to update proxy: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      updatingProxyConnId = null
    }
  }

  // Upstream applies bulk proxy changes to every connection of the provider,
  // regardless of the checkbox selection.
  //
  // Cancel sets the abort flag and the loop stops on the next iteration, so
  // closing the modal no longer leaves requests firing in the background. The
  // running counter is shown in the modal: with 100+ connections a sequential
  // loop is slow enough that the previous label-less "Applying..." read as a
  // hang.
  async function applyProxyAssignments(assignments: Array<{ id: string; poolId: string | null }>) {
    isApplyingProxy = true
    applyProxyAbort = false
    applyProxyDone = 0
    let failed = 0
    try {
      for (const assignment of assignments) {
        if (applyProxyAbort) break
        try {
          await api.updateConnection(assignment.id, proxyAssignmentPayload(assignment.poolId))
        } catch {
          failed++
        }
        applyProxyDone++
      }
      onRefresh()
      showApplyProxyModal = false
      if (applyProxyAbort) {
        alert(`Cancelled after ${applyProxyDone} of ${assignments.length} connection(s).`)
      } else if (failed > 0) {
        alert(`Updated with ${failed} failed request(s).`)
      }
    } finally {
      isApplyingProxy = false
      applyProxyAbort = false
    }
  }

  function cancelApplyProxy() {
    if (isApplyingProxy) {
      applyProxyAbort = true
      return
    }
    showApplyProxyModal = false
  }

  async function handleApplyProxyPool(poolId: string | null) {
    await applyProxyAssignments(
      providerConnections.map((c) => ({ id: c.id, poolId }))
    )
  }

  async function handleApplyProxyRotate() {
    if (activeProxyPools.length === 0) {
      alert('No active proxy pools available.')
      return
    }
    // One-to-one (rotate): connection i gets active pool i, wrapping around.
    await applyProxyAssignments(
      providerConnections.map((c, i) => ({
        id: c.id,
        poolId: activeProxyPools[i % activeProxyPools.length].id
      }))
    )
  }

  // Edit connection modal. Every field, the probe and the payload live in
  // EditConnectionModal; this only decides when it opens and who refreshes.
  function openEditConnection(conn: ProviderConnection) {
    editingConnection = conn
  }

  async function saveEditingConnection(payload: ConnectionUpdate) {
    if (!editingConnection) return
    await api.updateConnection(editingConnection.id, payload)
    editingConnection = null
    onRefresh()
  }

  // MiniMax Code lease: probe the desktop broker, then create a connection
  // that borrows its sign-in. The broker's own code is shown verbatim, so an
  // operator is told to sign in to the desktop app rather than "something
  // went wrong".
  async function handleLeaseConnect() {
    isLeaseConnecting = true
    leaseError = ''
    try {
      const status = await api.minimaxLeaseStatus(providerId)
      if (!status.found) {
        leaseError = status.message || 'Could not reach the MiniMax Code desktop app'
        return
      }
      const res = await api.minimaxLeaseConnect(providerId)
      if (!res.success) {
        leaseError = 'Could not create the lease connection'
        return
      }
      onRefresh()
    } catch (err) {
      leaseError = err instanceof Error ? err.message : 'Could not reach the MiniMax Code desktop app'
    } finally {
      isLeaseConnecting = false
    }
  }
  // Add Connection Button flow
  async function handleAddConnectionClick() {
    if (providerId === 'antigravity' || providerId === 'agy-acp') {
      const riskKey = providerId === 'agy-acp' ? 'agcpy_risk_confirmed' : 'ag_risk_confirmed'
      const confirmed = typeof window !== 'undefined' && localStorage.getItem(riskKey) === 'true'
      if (!confirmed) {
        showRiskNoticeModal = true
      } else {
        openGoogleConsumerOAuth()
      }
    } else if (providerId === 'freebuff') {
      startFreebuffFlow()
    } else if (isClineOAuth) {
      openClineOAuth()
    } else if (isPKCEOAuth) {
      openPKCEOAuth()
    } else if (isAuthCodeOAuth) {
      openAuthCodeOAuth()
    } else if (isCustomOAuth) {
      openCustomOAuth()
    } else if (providerId === 'free-pi') {
      showFreePiConnect = true
    } else if (providerId === 'kiro') {
      openKiroOAuth()
    } else if (isDeviceOAuth) {
      // Device-code providers (qoder, grok-cli, github, kilocode, kimi,
      // codebuddy-*) have no authorize endpoint to redirect to: the backend
      // mints a PKCE/nonce pair locally and hands back a verification URL to
      // open, then polls for the token. Without this branch they fell through
      // to openGenericOAuth and the user was asked to paste a token by hand
      // instead of getting the login page — isDeviceOAuth was computed but
      // never read, and openDeviceOAuth was never called.
      openDeviceOAuth()
    } else if (isSpecialOAuth) {
      openSpecialOAuth()
    } else if (isOAuth) {
      openGenericOAuth()
    } else {
      showAddKeyModal = true
    }
  }

  function confirmRiskAndProceed() {
    if (typeof window !== 'undefined') {
      localStorage.setItem(providerId === 'agy-acp' ? 'agcpy_risk_confirmed' : 'ag_risk_confirmed', 'true')
    }
    showRiskNoticeModal = false
    openGoogleConsumerOAuth()
  }

  // antigravity and agy-acp share the Google consumer OAuth client; each
  // exchanges into its own provider's connection rows.
  async function openGoogleConsumerOAuth() {
    oauthError = null
    callbackInput = ''
    copiedAuthUrl = false
    try {
      const redirectUri = loopbackCallback()
      // Behind a reverse proxy the dashboard origin carries no listener port,
      // so the browser would send the code to localhost:80/443 where nothing
      // listens. Ask the gateway to pin the loopback redirect to its own port;
      // its /callback page records the code and the modal polls it back
      // cross-origin through /api/oauth/callback-result.
      const behindProxy = !['localhost', '127.0.0.1', '[::1]'].includes(window.location.hostname)
      const res =
        providerId === 'agy-acp'
          ? await api.getAGYACPAuthorizeUrl(redirectUri, behindProxy)
          : await api.getAntigravityAuthorizeUrl(redirectUri, behindProxy)
      oauthAuthUrl = res.authUrl || res.url || res.redirectUrl
      if (res.state) {
        rememberPending({
          state: res.state,
          redirectUri: res.redirectUri || redirectUri,
        })
      }
      showOAuthModal = true
      if (typeof window !== 'undefined' && oauthAuthUrl) {
        window.open(oauthAuthUrl, '_blank', 'width=600,height=700')
      }
    } catch (err) {
      alert(`Failed to initiate authorization: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  async function openPKCEOAuth() {
    oauthError = null
    callbackInput = ''
    copiedAuthUrl = false
    try {
      // Codex cannot use the dashboard callback: OpenAI only accepts the
      // redirect URI registered for the Codex CLI client.
      // Claude's public client only registers loopback callbacks, so a custom
      // domain /callback is refused ("Redirect URI ... is not supported").
      const cb =
        providerId === 'codex'
          ? CODEX_REDIRECT_URI
          : providerId === 'claude'
            ? loopbackCallback()
            : dashboardCallback()
      const res = await api.pkceAuthorize(
        providerId,
        providerId === 'gitlab'
          ? {
              redirectUri: cb,
              baseUrl: gitlabBaseUrl.trim() || undefined,
              clientId: gitlabClientId.trim() || undefined,
            }
          : { redirectUri: cb }
      )
      oauthAuthUrl = res.url || res.authUrl
      pkceCodeVerifier = res.codeVerifier || ''
      pkceState = res.state || ''
      pkceRedirectUri = res.redirectUri || cb
      if (providerId === 'codex') {
        await startCodexLoopback()
      }
      rememberPending({
        state: pkceState,
        verifier: pkceCodeVerifier,
        redirectUri: pkceRedirectUri,
        extra: {
          state: pkceState,
          baseUrl: gitlabBaseUrl.trim(),
          clientId: gitlabClientId.trim(),
          clientSecret: gitlabClientSecret.trim(),
        },
      })
      showOAuthModal = true
      if (typeof window !== 'undefined' && oauthAuthUrl) {
        window.open(oauthAuthUrl, '_blank', 'width=600,height=700')
      }
    } catch (err) {
      alert(`Failed to initiate authorization: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  // Codex redirects the browser to a fixed loopback port, so the server needs
  // that listener running before the popup opens — otherwise the callback dies
  // on a closed port and the login can never complete.
  async function startCodexLoopback() {
    stopCodexPoll()
    const proxy = await api.codexStartProxy({
      appPort: window.location.port || (window.location.protocol === 'https:' ? '443' : '80'),
      state: pkceState,
      codeVerifier: pkceCodeVerifier,
      redirectUri: CODEX_REDIRECT_URI,
    })
    if (!proxy.success) {
      throw new Error(
        proxy.reason === 'port_busy'
          ? 'Port 1455 is in use; close the conflicting process and retry'
          : 'Could not start the local login listener',
      )
    }
    codexPollTimer = setInterval(pollCodexStatus, 1500)
  }

  async function pollCodexStatus() {
    try {
      const res = await api.codexPollStatus(pkceState)
      if (res.status === 'done') {
        stopCodexPoll()
        showOAuthModal = false
        onRefresh()
      } else if (res.status === 'error') {
        stopCodexPoll()
        oauthError = res.error || 'Authorization failed'
      } else if (res.status === 'unknown') {
        // The server no longer tracks this login. Stop polling, but say so:
        // silently freezing the modal on "Waiting for popup authorization…"
        // leaves the user with a login that can never finish and no way to
        // tell that apart from simply being slow.
        stopCodexPoll()
        oauthError = 'The local login listener is no longer running. Close this window and click Login again.'
      }
    } catch {
      // Biarkan polling berikutnya mencoba lagi.
    }
  }

  function stopCodexPoll() {
    if (codexPollTimer) {
      clearInterval(codexPollTimer)
      codexPollTimer = null
    }
  }

  // Dismissing the modal abandons the login, so any loopback listener and
  // poll loop it started have to be released with it.
  function closeOAuthModal() {
    showOAuthModal = false
    stopDevicePoll()
    stopCodexPoll()
    kiroSocialCodeVerifier = ''
    if (providerId === 'codex') {
      void api.codexStopProxy().catch(() => {})
    }
  }

  // The modal's own Cancel button: same device-poll teardown as closing it,
  // plus releasing the Freebuff poll timer the authorize flow started.
  function stopOAuthFlow() {
    showOAuthModal = false
    stopDevicePoll()
    if (freebuffPollTimer) {
      clearInterval(freebuffPollTimer)
      freebuffPollTimer = null
    }
    isAuthorizingFreebuff = false
  }

  async function openAuthCodeOAuth() {
    oauthError = null
    callbackInput = ''
    try {
      let captchaProof: string | undefined
      if (providerId === 'autoclaw') {
        autoclawCaptchaBusy = true
        showOAuthModal = true
        await tick()
        try {
          const config = await api.autoclawCaptchaConfig()
          if (config.enabled && config.region && config.prefix && config.sceneId && autoclawCaptchaHost) {
            captchaProof = await runAutoclawCaptcha(config as AutoclawCaptchaConfig, autoclawCaptchaHost)
          }
        } finally {
          autoclawCaptchaBusy = false
        }
      }
      const res = providerId === 'autoclaw'
        ? await api.autoclawAuthorize(dashboardCallback(), captchaProof)
        : await api.authcodeAuthorize(providerId, dashboardCallback())
      oauthAuthUrl = res.url || res.authUrl
      pkceState = res.state || ''
      pkceRedirectUri = res.redirectUri || ''
      autoclawDeviceId = typeof (res as unknown as { deviceId?: unknown }).deviceId === 'string' ? (res as unknown as { deviceId: string }).deviceId : ''
      pkceCodeVerifier = ''
      rememberPending({ state: pkceState, redirectUri: pkceRedirectUri, extra: { state: pkceState } })
      showOAuthModal = true
      if (typeof window !== 'undefined' && oauthAuthUrl) {
        window.open(oauthAuthUrl, '_blank', 'width=600,height=700')
      }
    } catch (err) {
      alert(`Failed to initiate authorization: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  async function openCustomOAuth() {
    oauthError = null
    callbackInput = ''
    copiedAuthUrl = false
    try {
      const res = await api.customAuthorize(providerId as 'trae' | 'windsurf' | 'zed', dashboardCallback())
      oauthAuthUrl = res.url || res.authUrl
      customState = res.state || res.loginTraceId || ''
      customVerifier = res.codeVerifier || ''
      customSystemId = res.systemId || ''
      pkceRedirectUri = res.redirectUri || ''
      rememberPending({
        state: customState,
        verifier: customVerifier,
        redirectUri: pkceRedirectUri,
        extra: { state: customState, systemId: customSystemId },
      })
      showOAuthModal = true
      if (typeof window !== 'undefined' && oauthAuthUrl) {
        window.open(oauthAuthUrl, '_blank', 'width=600,height=700')
      }
    } catch (err) {
      alert(`Failed to initiate authorization: ${err instanceof Error ? err.message : String(err)}`)
    }
  }
  function resetKiroMethod() {
    kiroMethod = null
    kiroIdcStartUrl = ''
    kiroIdcRegion = 'us-east-1'
    kiroApiKey = ''
    kiroApiKeyRegion = 'us-east-1'
    kiroRefreshToken = ''
    kiroCliProxyJson = ''
    kiroSocialAuthUrl = ''
    kiroSocialCodeVerifier = ''
    kiroSocialCallback = ''
  }

  async function openKiroOAuth() {
    oauthError = null
    callbackInput = ''
    copiedAuthUrl = false
    stopDevicePoll()
    resetKiroMethod()
    showOAuthModal = true
  }

  async function startKiroDeviceFlow(authMethod: 'builder-id' | 'idc') {
    oauthError = null
    copiedAuthUrl = false
    stopDevicePoll()
    isConnecting = true
    try {
      const res = await api.deviceStart(
        'kiro',
        authMethod === 'idc'
          ? { startUrl: kiroIdcStartUrl.trim(), region: kiroIdcRegion.trim() || 'us-east-1', authMethod: 'idc' }
          : { authMethod: 'builder-id' }
      )
      oauthAuthUrl = res.verification_uri_complete || res.verification_uri || ''
      deviceUserCode = res.user_code || ''
      deviceCode = res.device_code || ''
      deviceSession = res.session || {}
      deviceInterval = res.interval && res.interval > 0 ? res.interval : 5
      if (typeof window !== 'undefined' && oauthAuthUrl) {
        window.open(oauthAuthUrl, '_blank')
      }
      pollDeviceOnce()
      devicePollTimer = setInterval(pollDeviceOnce, deviceInterval * 1000)
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }

  async function submitKiroApiKey() {
    if (!kiroApiKey.trim()) {
      oauthError = 'Enter your Kiro/CodeWhisperer API key'
      return
    }
    oauthError = null
    isConnecting = true
    try {
      await api.kiroApiKey(kiroApiKey.trim(), kiroApiKeyRegion.trim() || 'us-east-1')
      showOAuthModal = false
      resetKiroMethod()
      onRefresh()
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }

  async function submitKiroImport() {
    if (!kiroRefreshToken.trim()) {
      oauthError = 'Enter the refresh token from Kiro IDE'
      return
    }
    oauthError = null
    isConnecting = true
    try {
      await api.kiroImport(kiroRefreshToken.trim())
      showOAuthModal = false
      resetKiroMethod()
      onRefresh()
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }

  async function submitKiroCliProxyImport() {
    if (!kiroCliProxyJson.trim()) {
      oauthError = 'Paste CLIProxyAPI auth JSON'
      return
    }
    oauthError = null
    isConnecting = true
    try {
      await api.kiroImportCliProxy(kiroCliProxyJson.trim())
      showOAuthModal = false
      resetKiroMethod()
      onRefresh()
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }

  async function startKiroAutoImport() {
    oauthError = null
    isConnecting = true
    try {
      const res = await api.kiroAutoImport()
      if (res?.found && res?.refreshToken) {
        kiroRefreshToken = res.refreshToken as string
      } else {
        oauthError = (res as { error?: string })?.error || 'No token detected on this host'
      }
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }

  async function startKiroSocial(provider: 'google' | 'github') {
    oauthError = null
    kiroSocialAuthUrl = ''
    kiroSocialCodeVerifier = ''
    kiroSocialCallback = ''
    isConnecting = true
    try {
      const res = await api.kiroSocialAuthorize(provider)
      kiroSocialAuthUrl = res.authUrl || res.url || ''
      kiroSocialCodeVerifier = res.codeVerifier || ''
      if (typeof window !== 'undefined' && kiroSocialAuthUrl) {
        window.open(kiroSocialAuthUrl, '_blank', 'width=600,height=700')
      }
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }

  async function submitKiroSocialCallback() {
    const raw = kiroSocialCallback.trim()
    if (!raw) {
      oauthError = 'Paste the callback URL / code from the browser'
      return
    }
    // Accept a full kiro:// callback URL or a bare code (upstream
    // KiroSocialOAuthModal parity: code + state query params).
    let code = raw
    try {
      const url = new URL(raw)
      const errParam = url.searchParams.get('error')
      if (errParam) {
        oauthError = url.searchParams.get('error_description') || errParam
        return
      }
      code = url.searchParams.get('code') || raw
    } catch {
      // Not a URL — treat the input as a bare code.
    }
    if (!code) {
      oauthError = 'No authorization code found in the callback URL'
      return
    }
    oauthError = null
    isConnecting = true
    try {
      await api.kiroSocialExchange(code, kiroSocialCodeVerifier, kiroMethod === 'social-github' ? 'github' : 'google')
      showOAuthModal = false
      resetKiroMethod()
      onRefresh()
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }


  let isPollingDevice = $state(false)

  async function clearFreePiSession() {
    if (!freePiConn || freePiResetBusy) return
    freePiResetBusy = true
    freePiResetResult = ''
    try {
      const res = await api.freePiResetSession(freePiConn.id)
      freePiResetResult = res.released
        ? 'Cleared your other sessions — you can start a new one now.'
        : 'No other session was running.'
    } catch (err) {
      freePiResetResult = err instanceof Error ? err.message : String(err)
    } finally {
      freePiResetBusy = false
    }
  }

  async function openDeviceOAuth() {
    oauthError = null
    callbackInput = ''
    copiedAuthUrl = false
    stopDevicePoll()
    try {
      const res = await api.deviceStart(providerId)
      oauthAuthUrl = res.verification_uri_complete || res.verification_uri || ''
      deviceUserCode = res.user_code || ''
      deviceCode = res.device_code || ''
      deviceSession = res.session || {}
      deviceInterval = res.interval && res.interval > 0 ? res.interval : 5
      showOAuthModal = true
      if (typeof window !== 'undefined' && oauthAuthUrl) {
        window.open(oauthAuthUrl, '_blank')
      }
      devicePollTimer = setInterval(pollDeviceOnce, deviceInterval * 1000)
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
      showOAuthModal = true
    }
  }

  async function pollDeviceOnce() {
    if (!showOAuthModal || !deviceCode || isPollingDevice) return
    isPollingDevice = true
    try {
      const res = await api.devicePoll(providerId, deviceCode, deviceSession)
      if (res?.interval && res.interval > deviceInterval) {
        deviceInterval = res.interval
        if (devicePollTimer) {
          clearInterval(devicePollTimer)
          devicePollTimer = setInterval(pollDeviceOnce, deviceInterval * 1000)
        }
      }
      if (res?.status === 'authorized') {
        stopDevicePoll()
        showOAuthModal = false
        onRefresh()
      } else if (res?.status === 'error') {
        stopDevicePoll()
        oauthError = res?.error || 'Authorization failed'
      }
    } catch {
      // Biarkan polling berikutnya mencoba lagi.
    } finally {
      isPollingDevice = false
    }
  }

  function stopDevicePoll() {
    if (devicePollTimer) {
      clearInterval(devicePollTimer)
      devicePollTimer = null
    }
    deviceUserCode = ''
    deviceCode = ''
  }

  function openSpecialOAuth() {
    // cursor (import/auto-import), kimchi (browser token), xiaomi-mimo (ECDH).
    // gitlab PAT & iflow cookie reuse the generic modal + special submit.
    oauthError = null
    callbackInput = ''
    copiedAuthUrl = false
    specialToken = ''
    specialExtra = ''
    specialBaseUrl = ''
    customVerifier = ''
    oauthAuthUrl = ''
    if (providerId === 'kimchi' || providerId === 'xiaomi-mimo') {
      openSpecialAuthorize()
      return
    }
    showOAuthModal = true
  }

  async function openSpecialAuthorize() {
    try {
      const cb = dashboardCallback()
      const res = providerId === 'kimchi'
        ? await api.kimchiAuthorize(cb)
        : await api.mimoAuthorize(cb)
      oauthAuthUrl = res.url || res.authUrl
      customVerifier = (res as { codeVerifier?: string }).codeVerifier || ''
      rememberPending({
        state: (res as { state?: string }).state || '',
        verifier: customVerifier || undefined,
      })
      showOAuthModal = true
      if (typeof window !== 'undefined' && oauthAuthUrl) {
        window.open(oauthAuthUrl, '_blank')
      }
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
      showOAuthModal = true
    }
  }

  async function cursorAutoImportNow() {
    oauthError = null
    isConnecting = true
    try {
      const res = await api.cursorAutoImport()
      if (!res || (res as { error?: string })?.error || !(res as { success?: boolean })?.success) {
        oauthError = (res as { error?: string })?.error || 'Auto-import failed. Make sure Cursor IDE is installed and signed in on this host.'
      } else {
        showOAuthModal = false
        onRefresh()
      }
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }

  function dashboardOrigin(): string {
    if (typeof window !== 'undefined' && window.location?.origin) return window.location.origin
    return 'http://localhost:20130'
  }

  function openGenericOAuth() {
    // No generic authorize endpoint: never redirect to Google/Antigravity.
    // Show the modal with manual-token import instructions instead.
    oauthError = null
    oauthAuthUrl = ''
    callbackInput = ''
    copiedAuthUrl = false
    clineCodeVerifier = ''
    clineRedirectUri = ''
    showOAuthModal = true
  }

  async function openClineOAuth() {
    oauthError = null
    callbackInput = ''
    copiedAuthUrl = false
    try {
      const res = await api.getClineAuthorizeUrl(providerId, dashboardCallback())
      oauthAuthUrl = res.url || res.authUrl
      clineCodeVerifier = res.codeVerifier || ''
      clineRedirectUri = res.redirectUri || ''
      rememberPending({ state: res.state || '', verifier: clineCodeVerifier, redirectUri: clineRedirectUri })
      showOAuthModal = true
      if (typeof window !== 'undefined' && oauthAuthUrl) {
        window.open(oauthAuthUrl, '_blank', 'width=600,height=700')
      }
    } catch (err) {
      alert(`Failed to initiate authorization: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  function copyAuthUrl() {
    if (!oauthAuthUrl) return
    copyToClipboard(oauthAuthUrl)
    copiedAuthUrl = true
    setTimeout(() => (copiedAuthUrl = false), 2000)
  }

  async function submitManualCallback() {
    const raw = callbackInput.trim()
    isConnecting = true
    oauthError = null
    try {
      if (providerId === 'freebuff') {
        // Direct manual token input
        if (raw && !raw.includes('http') && !raw.includes('auth_code=') && raw.length >= 24 && !raw.includes('/')) {
          await api.createConnection({
            provider: 'freebuff',
            authType: 'oauth',
            name: 'Freebuff (manual)',
            apiKey: raw,
          })
          if (freebuffPollTimer) {
            clearInterval(freebuffPollTimer)
            freebuffPollTimer = null
          }
          isAuthorizingFreebuff = false
          showOAuthModal = false
          onRefresh()
          loadFreebuffSession()
          return
        }

        // Immediate poll verification
        if (currentFreebuffInit) {
          const res = await api.pollFreebuff(
            currentFreebuffInit.fingerprintId,
            currentFreebuffInit.fingerprintHash,
            currentFreebuffInit.expiresAt
          )
          if (res?.status === 'authorized') {
            if (freebuffPollTimer) {
              clearInterval(freebuffPollTimer)
              freebuffPollTimer = null
            }
            isAuthorizingFreebuff = false
            showOAuthModal = false
            onRefresh()
            loadFreebuffSession()
            return
          } else if (res?.status === 'pending') {
            oauthError = 'Status is still pending. If the Freebuff tab opened on the /onboard page, finish the onboarding step in that tab, then click Check & Connect again.'
          } else if (res?.status === 'expired') {
            oauthError = 'The authorization session has expired. Close this modal and click Authorize Freebuff CLI again.'
          } else {
            oauthError = `Status: ${res?.status || 'pending'}. Make sure the browser login is complete.`
          }
        } else {
          oauthError = 'The Freebuff session has not been started yet. Click Authorize Freebuff CLI again.'
        }
        return
      }

      if (!raw) return
      let code = raw.trim()
      let redirectUri: string | undefined
      if (code.includes('code=')) {
        try {
          const u = new URL(code)
          code = u.searchParams.get('code') || code
          redirectUri = `${u.origin}${u.pathname}`
        } catch {
          const match = code.match(/code=([^&]+)/)
          if (match) code = decodeURIComponent(match[1])
        }
      }
      while (code.includes('%')) {
        try {
          const decoded = decodeURIComponent(code)
          if (decoded === code) break
          code = decoded
        } catch {
          break
        }
      }
      if (isClineOAuth) {
        if (!clineCodeVerifier) {
          oauthError = 'The authorization session has not been started yet. Close this modal and click Log in again.'
          return
        }
        try {
          const res = await api.clineExchange(providerId, code, clineCodeVerifier, redirectUri || clineRedirectUri || undefined)
          if (!res || (res as { error?: string })?.error || (res as { status?: string })?.status === 'error') {
            oauthError = (res as { error?: string })?.error || 'Authorization failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      if (isPKCEOAuth) {
        if (!pkceCodeVerifier) {
          oauthError = 'The authorization session has not been started yet. Close this modal and click Log in again.'
          return
        }
        try {
          const res = await api.pkceExchange({
            provider: providerId,
            code,
            codeVerifier: pkceCodeVerifier,
            redirectUri: redirectUri || pkceRedirectUri || undefined,
            state: pkceState || undefined,
            baseUrl: providerId === 'gitlab' ? gitlabBaseUrl.trim() || undefined : undefined,
            clientId: providerId === 'gitlab' ? gitlabClientId.trim() || undefined : undefined,
            clientSecret: providerId === 'gitlab' ? gitlabClientSecret.trim() || undefined : undefined,
          })
          if (!res || (res as { error?: string })?.error || (res as { status?: string })?.status === 'error') {
            oauthError = (res as { error?: string })?.error || 'Authorization failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      if (providerId === 'autoclaw') {
        try {
          const res = await api.autoclawExchange({
            code,
            redirectUri: redirectUri || pkceRedirectUri || undefined,
            state: pkceState || undefined,
            deviceId: autoclawDeviceId || undefined,
          })
          if (!res || (res as { error?: string })?.error || (res as { status?: string })?.status === 'error') {
            oauthError = (res as { error?: string })?.error || 'Authorization failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      if (isAuthCodeOAuth) {
        try {
          const res = await api.authcodeExchange({
            provider: providerId,
            code,
            redirectUri: redirectUri || pkceRedirectUri || undefined,
            state: pkceState || undefined,
          })
          if (!res || (res as { error?: string })?.error || (res as { status?: string })?.status === 'error') {
            oauthError = (res as { error?: string })?.error || 'Authorization failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      if (isCustomOAuth) {
        if (!raw) return
        try {
          const res = await api.customExchange(providerId as 'trae' | 'windsurf' | 'zed', {
            code: raw,
            state: customState || undefined,
            codeVerifier: customVerifier || undefined,
            systemId: customSystemId || undefined,
          })
          if (!res || (res as { error?: string })?.error || (res as { status?: string })?.status === 'error') {
            oauthError = (res as { error?: string })?.error || 'Authorization failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      if (isSpecialOAuth) {
        const tok = (specialToken || callbackInput).trim()
        if (!tok && providerId !== 'cursor') {
          oauthError = 'Tempel token / callback terlebih dahulu.'
          return
        }
        try {
          let res: { success?: boolean; status?: string; error?: string } | null = null
          if (providerId === 'cursor') {
            if (!tok || !specialExtra.trim()) {
              oauthError = 'Enter the access token and machine ID.'
              return
            }
            res = await api.cursorImport(tok, specialExtra.trim())
          } else if (providerId === 'kimchi') {
            res = await api.kimchiExchange(tok)
          } else if (providerId === 'xiaomi-mimo') {
            if (!customVerifier) {
              oauthError = 'The authorization session has not been started yet. Close this modal and click Log in again.'
              return
            }
            res = await api.mimoExchange(tok, customVerifier)
          }
          if (!res || res?.error || (res.status && res.status === 'error')) {
            oauthError = res?.error || 'Authorization failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      if (providerId === 'gitlab' && specialToken.trim()) {
        // GitLab PAT mode (disamping OAuth PKCE).
        try {
          const res = await api.gitlabPAT(specialToken.trim(), specialBaseUrl.trim() || undefined)
          if (!res || (res as { error?: string })?.error || !(res as { success?: boolean })?.success) {
            oauthError = (res as { error?: string })?.error || 'Authorization failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      if (providerId === 'iflow' && specialToken.trim()) {
        // iFlow cookie mode (disamping OAuth authcode).
        try {
          const res = await api.iflowCookie(specialToken.trim())
          if (!res || (res as { error?: string })?.error || !(res as { success?: boolean })?.success) {
            oauthError = (res as { error?: string })?.error || 'Authorization failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      if (providerId !== 'antigravity' && providerId !== 'agy-acp') {
        if (raw.includes('code=') || raw.includes('http')) {
          oauthError = `Direct OAuth login is not supported for ${providerName}. Paste an access token / refresh token instead.`
          return
        }
        try {
          const res = await api.importOAuthToken(providerId, raw)
          if (!res || (res as { error?: string })?.error) {
            oauthError = (res as { error?: string })?.error || 'Token import failed'
          } else {
            showOAuthModal = false
            onRefresh()
          }
        } catch (err) {
          oauthError = err instanceof Error ? err.message : String(err)
        }
        return
      }
      let pending = null
      try {
        pending = matchPending(loadPendings(window.localStorage), providerId, '')
      } catch {
        pending = null
      }
      const exchangeRedirectUri = redirectUri || pending?.redirectUri || loopbackCallback()
      const res =
        providerId === 'agy-acp'
          ? await api.agyACPExchange(code, exchangeRedirectUri, pending?.state)
          : await api.antigravityExchange(code, exchangeRedirectUri, pending?.state)
      if (res?.success === false || (res as { error?: string })?.error) {
        oauthError = (res as { error?: string })?.error || 'Authorization failed'
      } else {
        showOAuthModal = false
        onRefresh()
      }
    } catch (err) {
      oauthError = err instanceof Error ? err.message : String(err)
    } finally {
      isConnecting = false
    }
  }

  // Model actions
  function copyModelId(modelId: string) {
    const level = resolveThinkingSuffix(modelId)
    const full = `${displayAlias()}/${modelId}${level ? `(${level})` : ''}`
    copyToClipboard(full)
    copiedModelId = modelId
    setTimeout(() => (copiedModelId = null), 2000)
  }

  async function testModel(modelId: string, silent = false) {
    // Probes take seconds; if the panel switches provider mid-flight the
    // verdict belongs to the old provider and must not be written here.
    const pid = providerId
    modelTestStatuses[modelId] = 'testing'
    modelTestErrors[modelId] = null
    if (!silent) activeModelTestError = null
    try {
      const res = await api.testModel(`${storageAlias}/${modelId}`)
      if (pid !== providerId) return
      const verdict = parseModelTestVerdict(res)
      modelTestStatuses[modelId] = verdict.status
      modelTestErrors[modelId] = verdict.error
      // The round trip is what the latency sort orders by, so it is kept
      // next to the verdict it came from. A failed probe still reports a
      // latency (the request completed, the model refused), and that number
      // is worth having; a thrown request has none, so the previous
      // measurement is cleared rather than left stale.
      modelTestLatency[modelId] = res.latencyMs
      if (!silent && verdict.error) {
        activeModelTestError = `${modelId}: ${verdict.error}`
      }
    } catch (err) {
      if (pid !== providerId) return
      modelTestStatuses[modelId] = 'error'
      modelTestLatency[modelId] = undefined
      const msg = err instanceof Error ? err.message : 'Model test failed'
      modelTestErrors[modelId] = msg
      if (!silent) activeModelTestError = `${modelId}: ${msg}`
    }
  }

  async function handleDisableModel(modelId: string) {
    const updated = Array.from(new Set([...disabledModelIds, modelId]))
    disabledModelIds = updated
    try {
      await api.saveDisabledModels(storageAlias, updated)
    } catch (err) {
      console.error('Failed to disable model:', err)
    }
  }

  // The delete endpoint parks the id in disabledModels; drop it so a deleted
  // custom model does not show under "Disabled models".
  async function pruneDeletedFromDisabled(deletedIds: string[]) {
    const fresh = await fetchProviderModelsData(providerId, storageAlias)
    customModels = fresh.customModels
    const kept = pruneDisabledAfterDelete(
      fresh.disabledModelIds,
      deletedIds,
      builtInModels.map((m) => m.id)
    )
    disabledModelIds = kept
    if (kept.length !== fresh.disabledModelIds.length) await api.saveDisabledModels(storageAlias, kept)
  }

  async function handleEnableModel(modelId: string) {
    const updated = disabledModelIds.filter((id) => id !== modelId)
    disabledModelIds = updated
    try {
      await api.saveDisabledModels(storageAlias, updated)
    } catch (err) {
      console.error('Failed to enable model:', err)
    }
  }

  async function handleToggleAllModels() {
    if (allDisabled) {
      disabledModelIds = []
      try {
        await api.saveDisabledModels(storageAlias, [])
      } catch (err) {
        console.error('Failed to enable all models:', err)
      }
    } else {
      if (!confirm(`Disable all ${allAvailableModels.length} model(s)?`)) return
      const updated = allAvailableModels.map((m) => m.id)
      disabledModelIds = updated
      try {
        await api.saveDisabledModels(storageAlias, updated)
      } catch (err) {
        console.error('Failed to disable all models:', err)
      }
    }
  }

  // Custom Model & Node handlers
  async function submitAddCustomModel(
    modelId: string,
    caps?: { vision?: boolean; reasoning?: boolean; jailbreak?: boolean },
    limits?: { contextWindow?: number; maxOutput?: number },
    modelType?: CustomModelType,
    extraBody?: Record<string, unknown>,
  ) {
    // The modal picks the kind; the id is only consulted for a caller that adds
    // a model without going through it.
    const kind = modelType ?? inferModelKind(modelId)
    try {
      if (editingModel) {
        const stored = editingModel
        await api.saveCustomModel(
          customModelKeyFor(storageAlias, stored.id, stored.type),
          buildEditedRow(stored, {
            caps: { vision: false, reasoning: false, jailbreak: false, ...caps },
            contextWindow: limits?.contextWindow ?? 0,
            maxOutput: limits?.maxOutput ?? 0,
            extraBody,
          }),
        )
      } else await api.saveCustomModel(customModelKeyFor(storageAlias, modelId, kind), {
        id: modelId,
        providerAlias: storageAlias,
        type: kind,
        ...(kind !== 'llm' ? {} : caps ? { caps } : {}),
        ...(limits?.contextWindow ? { contextWindow: limits.contextWindow } : {}),
        ...(limits?.maxOutput ? { maxOutput: limits.maxOutput } : {}),
        ...(extraBody ? { extraBody } : {}),
      })
      showAddCustomModelModal = false
      editingModel = null
      const modelsData = await fetchProviderModelsData(providerId, storageAlias)
      customModels = modelsData.customModels
      notifyCustomModelsChanged()
    } catch (err) {
      alert(`Failed to save custom model: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  /**
   * A bulk paste writes rows the panel's own list has to show, so the reload is
   * the same one a single add does — the modal cannot do it, because the model
   * list belongs to this view.
   */
  async function handleBulkModelsSaved() {
    try {
      const modelsData = await fetchProviderModelsData(providerId, storageAlias)
      customModels = modelsData.customModels
      notifyCustomModelsChanged()
    } catch (err) {
      alert(`Models were saved but the list could not be reloaded: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  async function handleAddKeyConnection(payload: CreateConnectionPayload) {
    addConnectionError = ''
    try {
      await api.createConnection({
        ...payload,
        provider: payload.provider || providerId,
        name: payload.name || `${providerName} Key`
      })
      showAddKeyModal = false
      onRefresh()
    } catch (err) {
      // Upstream keeps the modal open and shows the error inline.
      addConnectionError = err instanceof Error ? err.message : String(err)
    }
  }

  function openAddKeyModal() {
    addConnectionError = ''
    showAddKeyModal = true
  }

  async function handleDeleteProviderNode(nodeId: string) {
    if (!confirm('Delete custom provider endpoint and all attached credentials?')) return
    try {
      await api.deleteProviderNode(nodeId)
      onBack()
      onRefresh()
    } catch (err) {
      alert(`Delete failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  // Upstream parity: PUT /api/provider-nodes/[id] then refresh the node list.
  //
  // A changed URL suffix renames the provider id, and this page is routed by
  // that id — so a rename has to navigate to the new one or the user lands on a
  // node that no longer exists.
  async function handleSaveEditedNode(data: {
    name: string
    prefix: string
    apiType?: string
    baseUrl: string
    urlSuffix: string
    limits: ProviderNodeLimitsPatch
  }) {
    if (!selectedNode) return
    const previousId = selectedNode.id
    try {
      const res = await api.updateProviderNode(previousId, {
        name: data.name,
        prefix: data.prefix,
        ...(selectedNode.type === 'openai-compatible' && data.apiType ? { apiType: data.apiType } : {}),
        baseUrl: data.baseUrl,
        urlSuffix: data.urlSuffix || undefined
      })
      // The id the server answered with, which differs from the one we sent when the
      // URL suffix changed. The policy is written against that id: the limits columns
      // live on the node's own row, so an edited suffix moves them, and a write aimed
      // at the old id would leave the node looking unlimited.
      const savedId = res?.node?.id || previousId
      try {
        const saved = await api.setProviderNodeLimits(savedId, data.limits)
        selectedNode = { ...selectedNode, id: savedId, limits: saved.limits }
      } catch (err) {
        alert(
          `Provider node saved, but its capacity limits did not: ${err instanceof Error ? err.message : String(err)}`,
        )
      }
      showEditNodeModal = false
      if (savedId !== previousId) {
        onSelectProvider?.(savedId)
      }
      onRefresh()
    } catch (err) {
      alert(`Save failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  // Compatible nodes: upstream CompatibleModelsSection handlers.
  //
  // The prefix a model id is published under, not the provider's internal id.
  // Upstream (providers/[id]/page.js:217) resolves it as
  // `isCompatible ? (providerNode?.prefix || providerId) : providerAlias`,
  // where providerAlias is the registry alias ("oc" for opencode). Returning
  // the raw id here published "opencode/nemotron-3-ultra-free" where the
  // gateway serves "oc/nemotron-3-ultra-free", so the copy button handed out
  // an id the router does not resolve. The published prefix is what
  // /v1/models serves, so it is what a copied id has to be.
  function displayAlias(): string {
    return providerDisplayPrefix(providerId, selectedNode, selectedCatalogItem?.modelPrefix)
  }

  async function refreshCompatibleModels() {
    try {
      const [modelsData, aliasesData] = await Promise.all([
        fetchProviderModelsData(providerId, storageAlias),
        api.getModelAliases().catch(() => ({ aliases: {} })),
      ])
      customModels = modelsData.customModels
      modelAliases = aliasesData?.aliases || {}
    } catch (err) {
      console.error('Failed to refresh compatible models:', err)
    }
  }

  // The Model ID field above is where an operator actually pastes a provider's model
  // list, so it takes one id or a whole list. Splitting happens on the same separators
  // the Add Model dialog uses (spaces, commas, semicolons, newlines), because "paste
  // three ids and get one model whose id contains the spaces" is what this field did
  // before — a row nothing can address without reproducing them exactly.
  let newCompatibleModelsPlan = $derived(parseModelIds(newCompatibleModel, storageAlias))

  async function handleAddCompatibleModel() {
    const plan = parseModelIds(newCompatibleModel.trim(), storageAlias)
    if (plan.ids.length === 0 || isAddingCompatibleModel) return
    if (plan.ids.length === 1) {
      await addOneCompatibleModel(plan.ids[0])
      return
    }
    isAddingCompatibleModel = true
    try {
      // One request for the list, so a refused line cannot stop the ones after it, and
      // the response says which lines landed instead of leaving it to the refresh.
      const out = await api.saveCustomModelsBulk({
        providerAlias: storageAlias,
        models: plan.ids.map((id) => ({ id, type: inferModelKind(id) })),
      })
      newCompatibleModel = ''
      await refreshCompatibleModels()
      notifyCustomModelsChanged()
      if (out.skipped.length > 0) {
        alert(
          `Added ${out.added.length} of ${plan.ids.length}.\n\nNot added:\n` +
            out.skipped.map((skip) => `${skip.id} — ${skip.reason}`).join('\n'),
        )
      }
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to add models')
      console.error('Error adding models:', err)
    } finally {
      isAddingCompatibleModel = false
    }
  }

  async function addOneCompatibleModel(modelId: string) {
    if (compatibleRows.some((r) => r.id === modelId)) {
      alert('Model already exists for this provider.')
      return
    }
    isAddingCompatibleModel = true
    try {
      await api.saveCustomModel(customModelKeyFor(storageAlias, modelId), {
        id: modelId,
        providerAlias: storageAlias,
        type: inferModelKind(modelId),
      })
      newCompatibleModel = ''
      await refreshCompatibleModels()
      notifyCustomModelsChanged()
    } catch (err) {
      // A refusal (the id cannot be an address, or it already means something else) has
      // to reach the user, like the other import paths on this page.
      alert(err instanceof Error ? err.message : 'Failed to add model')
      console.error('Error adding model:', err)
    } finally {
      isAddingCompatibleModel = false
    }
  }

  async function handleDeleteCompatibleModel(row: { id: string; source: string; alias?: string; kind?: string }) {
    try {
      if (row.source === 'custom') {
        await api.deleteCustomModel(customModelKeyFor(storageAlias, row.id, row.kind))
      } else if (row.source === 'legacyAlias' && row.alias) {
        await api.deleteModelAlias(row.alias)
      }
      await refreshCompatibleModels()
      notifyCustomModelsChanged()
    } catch (err) {
      console.error('Error deleting model:', err)
    }
  }

  async function handleTestCompatibleModel(modelId: string) {
    if (compatibleTesting[modelId]) return
    compatibleTesting[modelId] = true
    compatibleTestErrors[modelId] = null
    try {
      const res = await api.testModel(`${storageAlias}/${modelId}`)
      // Kept absent when the server reports nothing, so the latency sort
      // treats it as unmeasured rather than as the fastest model on the list.
      if (res.latencyMs !== undefined) compatibleTestLatency[modelId] = res.latencyMs
      const verdict = parseModelTestVerdict(res)
      compatibleTestResults[modelId] = verdict.status
      compatibleTestErrors[modelId] = verdict.error
    } catch (err) {
      compatibleTestResults[modelId] = 'error'
      compatibleTestErrors[modelId] = err instanceof Error ? err.message : 'Model test failed'
    } finally {
      compatibleTesting[modelId] = false
    }
  }

  // Bulk removal for a node whose list came from an import. The single-row
  // delete beside each model is the same operation repeated, so this only adds
  // the one-request path; the rows it removes are exactly the ones the import
  // wrote (custom models + the aliases pointing at them), never the catalog.
  async function handleRemoveAllCompatibleModels() {
    if (isRemovingCompatibleModels || compatibleTestAllRunning) return
    const total = compatibleRows.length
    if (total === 0) return
    if (
      !confirm(
        `Remove all ${total} model(s) from ${displayAlias()}? Imported models and any aliases pointing at them are deleted. Models that ship with the build stay. This cannot be undone.`
      )
    )
      return
    isRemovingCompatibleModels = true
    try {
      const res = await api.deleteProviderModels(storageAlias)
      compatibleTestResults = {}
      compatibleTestErrors = {}
      compatibleTestLatency = {}
      await refreshCompatibleModels()
      notifyCustomModelsChanged()
      if (!res || res.count === 0) {
        alert('Nothing was removed: this node has no imported models of its own.')
      }
    } catch (err) {
      alert(`Remove failed: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      isRemovingCompatibleModels = false
    }
  }

  // Each probe is a real completion that consumes account quota, so Test all
  // runs at most 2 at once; a lower ceiling than the registry sweep's 6.
  const COMPATIBLE_TEST_CONCURRENCY = 2

  // Bounded pool: see COMPATIBLE_TEST_CONCURRENCY above. Guarded the way
  // runModelSweep is: a run that outlives its panel stops writing, because
  // storageAlias may already belong to the next provider by then.
  async function handleTestAllCompatibleModels() {
    if (compatibleTestAllRunning) return
    const pid = providerId
    // A probe is a chat request, so only chat rows are probed: a TTS or video
    // model answers one with an error, and reporting that as a dead model would
    // be a false failure for a model that works on its own lane.
    const ids = compatibleRows.filter((r) => isChatModel({ type: r.kind })).map((r) => r.id)
    if (ids.length === 0) return
    compatibleTestAllRunning = true
    compatibleTestResults = {}
    compatibleTestErrors = {}
    compatibleTestLatency = {}
    try {
      let cursor = 0
      const workers = Array.from({ length: Math.min(COMPATIBLE_TEST_CONCURRENCY, ids.length) }, async () => {
        while (cursor < ids.length && pid === providerId) {
          await handleTestCompatibleModel(ids[cursor++])
        }
      })
      await Promise.allSettled(workers)
    } finally {
      if (pid === providerId) compatibleTestAllRunning = false
    }
  }

  let compatibleTestSummary = $derived(formatCheckAllSummary(compatibleTestResults))

  // Mirrors providers.IsFreeTierModel (internal/providers/registry_models.go).
  function isFreeTierModelId(id: string): boolean {
    return id.endsWith(':free') || id.endsWith('/free') || id.endsWith('-free')
  }

  // The old import-all wrote every /models row at once; the panel stages them
  // instead, so the operator filters and picks. "Import free only" keeps its
  // meaning as the same fetch pre-filtered to free-tier ids.
  async function handleImportCompatibleModels(freeOnly = false) {
    if (isImportingCompatibleModels) return
    const active = providerConnections.find((c) => c.isActive !== 0)
    if (!active) return
    isImportingCompatibleModels = true
    try {
      await openImportPreview(freeOnly)
    } finally {
      isImportingCompatibleModels = false
    }
  }

  // Port of upstream ConnectionRow's secondaryDisplayName: the email when the
  // stored name differs from it, otherwise the displayName when that differs.
  // The Qoder device flow stores name === email, so the displayName ("Luqmanul
  // Hakim") is what upstream shows underneath — the same reason our card used to
  // show the email twice over.
  function secondaryConnLabel(c: {
    name?: string | null
    email?: string | null
    displayName?: string | null
  }): string {
    const name = c.name?.trim() ?? ''
    const email = c.email?.trim() ?? ''
    const display = c.displayName?.trim() ?? ''
    if (name && email && name !== email) return email
    if (name && display && name !== display) return display
    return ''
  }

  // Live-catalog providers stage through the same panel: fetch first, add per
  // chip. The per-model metadata (caps, context window, max output) travels
  // with the add so a row keeps the limits the endpoint declared.
  async function handleImportLiveCatalogModels() {
    if (isImportingLiveCatalogModels) return
    const active = providerConnections.find((c) => c.isActive !== 0)
    if (!active) {
      alert('Add an active connection first to fetch models.')
      return
    }
    isImportingLiveCatalogModels = true
    try {
      await openImportPreview(false)
    } finally {
      isImportingLiveCatalogModels = false
    }
  }

  // --- Feature: check latest models / accessibility / prune unusable ----------

  let latestModels = $state<Array<{ id: string; name?: string }>>([])
  let isCheckingLatest = $state(false)
  let latestError = $state<string | null>(null)
  let isCheckingAll = $state(false)
  let checkAllProgress = $state({ done: 0, total: 0 })

  // ConnectionsView renders this panel without a {#key providerId}, so the
  // instance survives a provider switch. Everything computed for the old
  // provider is dropped before the new provider's DOM commits — otherwise the
  // stale "new models" list stays clickable and Add would save a model from
  // provider A into provider B's store.
  $effect.pre(() => {
    if (!providerId) return
    latestModels = []
    latestError = null
    isCheckingLatest = false
    isCheckingAll = false
    checkAllProgress = { done: 0, total: 0 }
    modelTestStatuses = {}
    modelTestErrors = {}
    checkAllSummary = null
    activeModelTestError = null
    // The compatible-model probes share this panel's lifetime too: without
    // these, a provider switch shows the previous provider's verdicts and
    // latencies against the new provider's model list.
    compatibleTesting = {}
    compatibleTestResults = {}
    compatibleTestErrors = {}
    compatibleTestLatency = {}
    compatibleTestAllRunning = false
    // The staging panel holds the previous provider's fetched catalog; on a
    // switch it would list ids the new node does not serve. Reset the fields
    // directly: calling closeImportPreview() here would read showImportPreview
    // inside this effect, making the effect depend on it and re-run the moment
    // the panel opens — closing it immediately after openImportPreview sets it.
    showImportPreview = false
    importPreviewSearch = ''
    importPreviewModels = []
    importPreviewTestStatuses = {}
    importPreviewTestErrors = {}
    importPreviewTestLatency = {}
    isImportPreviewTesting = false
    // The toolbar's filter and selection describe the previous provider's
    // rows; carrying them over would select ids that do not exist here and
    // hide the new provider's models behind a stale chip set.
    modelListFilter = { ...EMPTY_MODEL_LIST_FILTER }
    selectedModelIds = new Set()
  })

  // Providers whose /models the backend can enumerate
  // (internal/providers.modelsListURL + compatible nodes + live-catalog
  // providers). Kept in sync so the button only renders where it can work.
  const ModelsListURLs = new Set([
    'tokenharbor',
    'sumopod',
    'dahl',
    'atria',
    'agnes',
    'bai',
    'muse',
    // Command Code's Provider API publishes its whole catalogue — free tiers
    // included — on the standard OpenAI /v1/models shape. Its registry
    // catalog is a 22-model snapshot, so this is the only path that surfaces
    // models added after it (reflection/beam:free, minimax/minimax-m3.1-flash).
    'commandcode',
    // Five more keyless catalogues, each probed live at 200 with no
    // Authorization header. vercel-ai-gateway and chutes ship no static
    // catalog at all, so this is the only surface that can list a model for
    // either; nvidia and ollama carry 11 and 8 static rows against 84 and 23
    // live ones; openrouter already had a free-tier fetcher but no backend
    // entry, so its button never rendered.
    'vercel-ai-gateway',
    'chutes',
    'nvidia',
    'ollama',
    'openrouter',
  ])

  // canListLiveModels mirrors the backend's list of providers with a live
  // catalogue (HandleGetConnectionModels): a button that cannot work should
  // not render.
  let canListLiveModels = $derived(
    providerId.startsWith('openai-compatible-') ||
      isCompatibleNode ||
      ['antigravity', 'gemini-cli', 'cline', 'clinepass', 'qoder', 'qoder-cn', 'qoder-team', 'zed', 'claude', 'anthropic'].includes(providerId) ||
      ModelsListURLs.has(providerId)
  )

  async function handleCheckLatestModels() {
    if (isCheckingLatest) return
    // Captured up front: a provider switch mid-fetch invalidates the response.
    const pid = providerId
    const active = providerConnections.find((c) => c.isActive !== 0)
    if (!active) {
      alert('Add an active connection first to fetch models.')
      return
    }
    isCheckingLatest = true
    latestError = null
    latestModels = []
    try {
      const res = await api.getConnectionModels(active.id)
      if (pid !== providerId) return
      const known = new Set<string>([
        ...builtInModels.map((m) => m.id),
        ...providerCustomModels.map((m) => m.id),
      ])
      for (const m of res.models || []) {
        const item = typeof m === 'string'
          ? { id: m }
          : { id: (m.id || m.model || m.name || '') as string, name: (m.name || '') as string | undefined }
        if (!item.id || known.has(item.id)) continue
        latestModels.push(item)
      }
      latestModels.sort((a, b) => a.id.localeCompare(b.id))
      if (latestModels.length === 0) {
        latestError = 'Catalog is up to date — no new models found.'
      }
    } catch (err) {
      if (pid !== providerId) return
      latestError = err instanceof Error ? err.message : 'Failed to fetch models'
    } finally {
      if (pid === providerId) isCheckingLatest = false
    }
  }

  async function handleAddLatestModel(id: string, name?: string) {
    try {
      await api.saveCustomModel(customModelKeyFor(storageAlias, id), {
        id,
        providerAlias: storageAlias,
        type: inferModelKind(id),
        ...(name ? { name } : {}),
      })
      latestModels = latestModels.filter((m) => m.id !== id)
      const modelsData = await fetchProviderModelsData(providerId, storageAlias)
      customModels = modelsData.customModels
      notifyCustomModelsChanged()
    } catch (err) {
      alert(`Failed to add model: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  // Bounded concurrency pool: each probe is a real chat completion that can
  // take seconds, so running all of them at once would hammer the provider and
  // the browser (a ~30-model provider fires 30 simultaneous fetches).
  const TEST_CONCURRENCY = 6

  // Runs ids through the bounded pool, then publishes the sweep summary. A
  // run that outlives its provider panel publishes nothing: the verdicts it
  // produced belong to a provider this panel no longer shows.
  async function runModelSweep(ids: string[]) {
    const pid = providerId
    isCheckingAll = true
    checkAllProgress = { done: 0, total: ids.length }
    try {
      let cursor = 0
      const workers = Array.from({ length: Math.min(TEST_CONCURRENCY, ids.length) }, async () => {
        while (cursor < ids.length && pid === providerId) {
          const i = cursor++
          await testModel(ids[i], true)
          if (pid !== providerId) return
          checkAllProgress = { ...checkAllProgress, done: checkAllProgress.done + 1 }
        }
      })
      await Promise.allSettled(workers)
      if (pid !== providerId) return
      const summary = formatCheckAllSummary(modelTestStatuses)
      checkAllSummary = summary
      activeModelTestError = summary.message
    } finally {
      if (pid === providerId) isCheckingAll = false
    }
  }

  async function handleCheckAllModels() {
    if (isCheckingAll) return
    // Reset previous verdicts so the run is not confused with stale ones.
    // Only the full sweep clears them — a retry must keep the passed and
    // failed verdicts it is not re-testing.
    modelTestStatuses = {}
    modelTestErrors = {}
    checkAllSummary = null
    // visibleModels, not allAvailableModels: the table below renders exactly
    // this list, so probing a disabled model produced a verdict no row could
    // show and spent an upstream request on a model the operator switched off.
    await runModelSweep(visibleModels.map((m) => m.id))
  }

  // A blocked model was never asked anything, so re-testing only those is
  // cheap. It reuses the same bounded pool: a serial loop would leave the
  // button looking hung for as long as the cooldown, which is exactly the
  // wait the operator is sitting through.
  async function handleRetryBlockedModels() {
    if (isCheckingAll) return
    const blockedIds = getBlockedModelIds(modelTestStatuses)
    if (blockedIds.length === 0) return
    await runModelSweep(blockedIds)
  }

  // ── Batch actions over the toolbar selection ──
  // Every handler re-reads the selection at call time and guards on the
  // provider captured up front: a switch mid-batch must not write the old
  // provider's ids into the new one's store.

  function toggleModelSelected(modelId: string) {
    const next = new Set(selectedModelIds)
    if (next.has(modelId)) next.delete(modelId)
    else next.add(modelId)
    selectedModelIds = next
  }

  function handleToolbarToggleAll() {
    const next = toggleSelectAllModels(selectedModelIds, filteredRows, !currentSelection.allSelected)
    selectedModelIds = next
  }

  function handleToolbarClearSelection() {
    selectedModelIds = new Set()
  }

  // Compatible nodes probe at concurrency 2 (each probe is a real
  // completion that spends account quota), so the batch reuses that
  // ceiling rather than the registry sweep's 6.
  async function handleTestSelectedCompatibleModels() {
    if (compatibleTestAllRunning) return
    const pid = providerId
    const ids = selectedVisibleIds(selectedModelIds, filteredRows)
    if (ids.length === 0) return
    compatibleTestAllRunning = true
    try {
      let cursor = 0
      const workers = Array.from({ length: Math.min(COMPATIBLE_TEST_CONCURRENCY, ids.length) }, async () => {
        while (cursor < ids.length && pid === providerId) {
          await handleTestCompatibleModel(ids[cursor++])
        }
      })
      await Promise.allSettled(workers)
    } finally {
      if (pid === providerId) compatibleTestAllRunning = false
    }
  }

  // Test selected reuses the same bounded sweep as Check All, so the
  // concurrency ceiling and the pid guard are the ones already reviewed.
  async function handleTestSelectedModels() {
    if (isCheckingAll) return
    const ids = selectedVisibleIds(selectedModelIds, filteredRows)
    if (ids.length === 0) return
    await runModelSweep(ids)
  }

  async function handleDisableSelectedModels() {
    const pid = providerId
    const ids = selectedVisibleIds(selectedModelIds, filteredRows)
    if (ids.length === 0) return
    if (!confirm(`Disable ${ids.length} selected model(s)? They stop appearing in this provider's model list.`)) return
    const updated = Array.from(new Set([...disabledModelIds, ...ids]))
    disabledModelIds = updated
    try {
      await api.saveDisabledModels(storageAlias, updated)
    } catch (err) {
      console.error('Failed to disable selected models:', err)
      if (pid === providerId) {
        const modelsData = await fetchProviderModelsData(providerId, storageAlias)
        disabledModelIds = modelsData.disabledModelIds
      }
    }
  }

  async function handleEnableSelectedModels() {
    const pid = providerId
    const ids = new Set(selectedVisibleIds(selectedModelIds, filteredRows))
    if (ids.size === 0) return
    const updated = disabledModelIds.filter((id) => !ids.has(id))
    disabledModelIds = updated
    try {
      await api.saveDisabledModels(storageAlias, updated)
    } catch (err) {
      console.error('Failed to enable selected models:', err)
      if (pid === providerId) {
        const modelsData = await fetchProviderModelsData(providerId, storageAlias)
        disabledModelIds = modelsData.disabledModelIds
      }
    }
  }

  /**
   * Disables every model whose last probe failed or whose account is in
   * cooldown, in one request.
   *
   * The verdicts are already on screen from the sweep that produced them, so
   * this sends only the failures — the server merges them into the stored
   * list, which is what keeps two open tabs from disabling each other's
   * models. "Blocked" counts as dead here: the account is parked and the model
   * cannot serve until the cooldown lifts, which is the same operator-visible
   * outcome as a failure. A model that was never probed is not included —
   * nobody has evidence about it.
   */
  async function handleAutoDisableDeadModels() {
    const pid = providerId
    const deadIds = isCompatibleNode
      ? compatibleRows
          .filter((r) => {
            const s = compatibleTestResults[r.id]
            return s === 'error' || s === 'blocked'
          })
          .map((r) => r.id)
      : allAvailableModels
          .filter((m) => {
            const s = modelTestStatuses[m.id]
            return s === 'error' || s === 'blocked'
          })
          .map((m) => m.id)
    if (deadIds.length === 0) {
      alert('No dead models — every model that was probed either passed or has not been tested yet.')
      return
    }
    const preview = await api
      .autoDisableModels(storageAlias, deadIds, true)
      .catch(() => null)
    const alreadyOff = preview?.alreadyDisabled.length ?? 0
    const willDisable = preview?.disabled.length ?? deadIds.length
    const parts = [`Disable ${willDisable} dead model(s)?`]
    if (alreadyOff > 0) parts.push(`${alreadyOff} already disabled.`)
    parts.push('They stop appearing in /v1/models and every model picker, and leave the combos they were in.')
    if (!confirm(parts.join(' '))) return

    try {
      const res = await api.autoDisableModels(storageAlias, deadIds)
      if (pid !== providerId) return
      const modelsData = await fetchProviderModelsData(providerId, storageAlias)
      disabledModelIds = modelsData.disabledModelIds
      customModels = modelsData.customModels
      notifyCustomModelsChanged()
      selectedModelIds = new Set()
      const summary = [`${res.disabled.length} disabled`]
      if (res.alreadyDisabled.length > 0) summary.push(`${res.alreadyDisabled.length} already off`)
      alert(`${summary.join(', ')}.`)
    } catch (err) {
      alert(`Auto-disable failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  /**
   * Delete selected: custom models are removed from the store, registry
   * models are static and get disabled instead (the existing single-row
   * rule), and compatible legacy aliases lose their alias. One confirm for
   * the whole batch — the per-row confirm would be N dialogs.
   */
  async function handleDeleteSelectedModels() {
    if (isCheckingAll) return
    const pid = providerId
    const rows = filteredRows.filter((r) => selectedModelIds.has(r.id))
    if (rows.length === 0) return
    const customCount = rows.filter((r) => r.source !== 'registry').length
    const registryCount = rows.length - customCount
    const parts = [`Delete ${rows.length} selected model(s)?`]
    if (customCount > 0) parts.push(`${customCount} custom/imported model(s) are removed permanently.`)
    if (registryCount > 0) parts.push(`${registryCount} registry model(s) cannot be deleted and will be disabled instead.`)
    if (!confirm(parts.join(' '))) return

    let deleted = 0
    const deletedIds: string[] = []
    let disabledOnly = 0
    const failures: string[] = []
    for (const row of rows) {
      try {
        if (row.source === 'registry') {
          await handleDisableModel(row.id)
          disabledOnly++
        } else if (row.source === 'legacyAlias') {
          const match = compatibleRows.find((r) => r.id === row.id)
          if (match?.alias) await api.deleteModelAlias(match.alias)
          else await api.deleteCustomModel(customModelKeyFor(storageAlias, row.id, match?.kind))
          deleted++
          deletedIds.push(row.id)
        } else {
          const stored =
            compatibleRows.find((r) => r.id === row.id)?.kind ??
            providerCustomModels.find((m) => m.id === row.id)?.type
          await api.deleteCustomModel(customModelKeyFor(storageAlias, row.id, stored))
          deleted++
          deletedIds.push(row.id)
        }
      } catch (err) {
        failures.push(`${row.id}: ${err instanceof Error ? err.message : String(err)}`)
      }
    }
    if (pid !== providerId) return
    await pruneDeletedFromDisabled(deletedIds).catch((err) => console.error('prune disabled failed:', err))
    if (pid !== providerId) return
    notifyCustomModelsChanged()
    selectedModelIds = new Set()
    const summary = [`${deleted} deleted`]
    if (disabledOnly > 0) summary.push(`${disabledOnly} disabled`)
    if (failures.length > 0) summary.push(`${failures.length} failed`)
    alert(`${summary.join(', ')}.${failures.length > 0 ? `\n\n${failures.join('\n')}` : ''}`)
  }

  // Delete is only real for custom models; registry models are static, so an
  // unusable built-in model is disabled instead (the existing disable path).
  async function handleDeleteModel(modelId: string) {
    const custom = providerCustomModels.find((m) => m.id === modelId)
    if (custom) {
      if (!confirm(`Delete custom model "${modelId}"?`)) return
      try {
        await api.deleteCustomModel(customModelKeyFor(storageAlias, modelId, custom.type))
        await pruneDeletedFromDisabled([modelId])
        notifyCustomModelsChanged()
      } catch (err) {
        alert(`Failed to delete model: ${err instanceof Error ? err.message : String(err)}`)
      }
      return
    }
    await handleDisableModel(modelId)
  }

  // Deprecated models of this provider, so the section can say how many of
  // the listed models are dead upstream instead of leaving the operator to
  // count the badges.
  async function reloadDeprecations() {
    const pid = providerId
    const deps = await loadDeprecations()
    if (pid !== providerId) return
    modelDeprecationCount = Object.values(deps).filter(
      (d) => d.provider === providerId && visibleModels.some((m) => m.id === d.model)
    ).length
  }

  /**
   * Re-reads the provider's live catalogue and clears the badge from any model
   * it still serves. Only revival is decided here: a model missing from the
   * catalogue is not badged on that evidence, because catalogues are routinely
   * partial and a healthy model would be blacklisted with it.
   */
  async function handleSyncModelDeprecations() {
    if (isSyncingModels) return
    const pid = providerId
    isSyncingModels = true
    try {
      const res = await api.syncProviderModels(providerId)
      if (pid !== providerId) return
      await refreshDeprecations()
      if (res.revived > 0) {
        await reloadDeprecations()
        alert(`Sync complete — ${res.revived} model(s) are serving again and no longer marked Deprecated.`)
      } else {
        await reloadDeprecations()
        alert('Sync complete. Models the provider no longer serves stay marked until a live request confirms they are gone.')
      }
    } catch (err) {
      alert(`Model sync failed: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      if (pid === providerId) isSyncingModels = false
    }
  }

  $effect(() => {
    const unsubscribe = subscribeDeprecations(reloadDeprecations)
    void reloadDeprecations()
    return unsubscribe
  })
</script>

<div class="flex min-w-0 flex-col gap-6 px-1 sm:gap-8 sm:px-0">
  <ProviderHeader
    {providerId}
    {providerColor}
    {providerName}
    {providerWebsite}
    {providerWebsiteLabel}
    nodeApiType={selectedNode?.apiType}
    connectionCount={providerConnections.length}
    {isProviderAllDisabled}
    {isProviderActive}
    {onBack}
    onToggleProvider={handleToggleProvider}
  />

  <!-- Claude prompt-cache window: a billing knob that belongs on the provider page. -->
  {#if providerId === 'claude'}
    <ClaudeCacheTtl />
  {/if}

  <ProviderNotices {hasRiskNotice} {providerNoticeText} {providerNoticeApiKeyUrl} />

  <!-- 2. Compatible Node details (if custom node) — upstream parity: endpoint line + Add API Key / Edit / Delete -->
  {#if selectedNode}
    <CompatibleNodeDetailsCard
      {selectedNode}
      {isAnthropicCompatibleNode}
      {isResponsesNode}
      onAddApiKey={openAddKeyModal}
      onExportKeys={() => (showExportKeysModal = true)}
      onShare={() => (showShareProviderModal = true)}
      onEdit={() => (showEditNodeModal = true)}
      onDelete={handleDeleteProviderNode}
    />
  {/if}

  {#if isNoAuth}
    <NoAuthProxyCard
      {savedFreeProxy}
      {freeProxyPoolId}
      {isSavingFreeProxy}
      {freeRotateStrategy}
      {activeProxyPools}
      onFreeProxyChange={handleFreeProxyChange}
      onOpenHeaderOverrides={() => (showHeaderOverrides = true)}
    />
  {:else}
  <!-- 3. Connections Card -->
  <ConnectionsCard
    {selectedConnIds}
    onDeleteSelected={handleDeleteSelected}
    {providerConnections}
    {proxyPools}
    onOpenApplyProxy={() => (showApplyProxyModal = true)}
    {isTestingOneByOne}
    onRunOneByOneTest={runOneByOneTest}
    onStopOneByOneTest={stopOneByOneTest}
    {isStoppingOneByOne}
    {isRoundRobin}
    onToggleRoundRobin={toggleRoundRobin}
    {stickyLimit}
    onStickyLimitInput={(v) => (stickyLimit = v)}
    onStickyLimitChange={handleStickyLimitChange}
    onOpenHeaderOverrides={() => (showHeaderOverrides = true)}
    {oneByOneSummary}
    {oneByOneCurrentId}
    {emailPrivacy}
    displaySortModeOptions={DISPLAY_SORT_OPTIONS}
    displaySortMode={pendingConnectionStrategy ?? displaySortMode}
    onDisplaySortModeChange={changeDisplaySortMode}
    {quotaSortLoading}
    {savingConnectionStrategy}
    routingSettingsReady={!routingSettingsLoading && settings !== null}
    {connectionStrategyNotice}
    {isAllSelected}
    onToggleSelectAll={toggleSelectAll}
    {connTab}
    onSelectTab={(tab) => (connTab = tab)}
    {tabCounts}
    {tabConnections}
    {isOAuth}
    {hasDualAuthModes}
    {oauthButtonLabel}
    {apiKeyButtonLabel}
    {providerId}
    {startFreebuffFlow}
    {isAuthorizingFreebuff}
    onAddConnectionClick={handleAddConnectionClick}
    onOpenAddKeyModal={openAddKeyModal}
    {isCompatibleNode}
    {isLeaseProvider}
    onLeaseConnect={handleLeaseConnect}
    {isLeaseConnecting}
    {leaseError}
    onOpenExportKeys={() => (showExportKeysModal = true)}
    onOpenShareProvider={() => (showShareProviderModal = true)}
    {tabMatches}
    {getCooldownInfo}
    {isFreebuff}
    {freebuffSessions}
    {isDeepSeekWeb}
    {renewingConnId}
    {reorderingConnId}
    {activeProxyDropdownId}
    {dropdownPos}
    {updatingProxyConnId}
    {secondaryConnLabel}
    onToggleSelect={toggleSelect}
    onSwapPriority={swapPriority}
    onToggleProxyDropdown={toggleProxyDropdown}
    onCloseProxyDropdown={closeProxyDropdown}
    onAssignProxyPool={assignProxyPool}
    onSelectFreebuffAccount={selectFreebuffAccount}
    onRefreshOneConnection={refreshOneConnection}
    onRenewDeepSeekCredential={renewDeepSeekCredential}
    onOpenEditConnection={openEditConnection}
    onOpenAppeal={openAppeal}
    onDeleteConnection={handleDeleteConnection}
    onToggleConnectionActive={toggleConnectionActive}
    {oneByOneStatuses}
  />
  {/if}

  <!-- 4. Models Card -->
  <AvailableModelsSection
    {isCompatibleNode}
    {isAnthropicCompatibleNode}
    {providerId}
    {providerThinkingLevels}
    {thinkingLevel}
    onThinkingChange={handleThinkingChange}
    {emailPrivacy}
    {newCompatibleModel}
    onNewCompatibleModelInput={(v) => (newCompatibleModel = v)}
    {newCompatibleModelsPlan}
    {isAddingCompatibleModel}
    onAddCompatibleModel={handleAddCompatibleModel}
    {canImportCompatible}
    {isImportingCompatibleModels}
    onImportCompatibleModels={handleImportCompatibleModels}
    {compatibleRows}
    {compatibleTestAllRunning}
    {compatibleTestSummary}
    onTestAllCompatibleModels={handleTestAllCompatibleModels}
    {isRemovingCompatibleModels}
    onRemoveAllCompatibleModels={handleRemoveAllCompatibleModels}
    onAutoDisableDeadModels={handleAutoDisableDeadModels}
    {filteredRows}
    {modelListFilter}
    onModelListFilterChange={(f) => (modelListFilter = f)}
    {availableCaps}
    {currentSelection}
    {selectedRowsHaveCustom}
    onToolbarToggleAll={handleToolbarToggleAll}
    onTestSelectedCompatibleModels={handleTestSelectedCompatibleModels}
    onTestSelectedModels={handleTestSelectedModels}
    onDisableSelectedModels={handleDisableSelectedModels}
    onEnableSelectedModels={handleEnableSelectedModels}
    onDeleteSelectedModels={handleDeleteSelectedModels}
    onToolbarClearSelection={handleToolbarClearSelection}
    {resolveThinkingSuffix}
    {displayAlias}
    {compatibleTestResults}
    {compatibleTestErrors}
    {compatibleTesting}
    {selectedModelIds}
    onToggleModelSelected={toggleModelSelected}
    onTestCompatibleModel={handleTestCompatibleModel}
    {compatibleTestLatency}
    onEnableModel={handleEnableModel}
    onDisableModel={handleDisableModel}
    onDeleteCompatibleModel={handleDeleteCompatibleModel}
    {modelDeprecationCount}
    onToggleAllModels={handleToggleAllModels}
    {allDisabled}
    {activeModelTestError}
    onDismissModelTestError={() => { activeModelTestError = null; checkAllSummary = null }}
    {checkAllSummary}
    {modelTestStatuses}
    {isCheckingAll}
    onRetryBlockedModels={handleRetryBlockedModels}
    {isFreePi}
    {freePiConn}
    {freePiResetBusy}
    onClearFreePiSession={clearFreePiSession}
    {freePiResetResult}
    {isFreebuff}
    {targetFreebuffConn}
    {freebuffSession}
    {isLoadingSession}
    {sessionExpiresInMin}
    onLoadFreebuffSession={loadFreebuffSession}
    {visibleModels}
    onSwitchFreebuffModel={switchFreebuffModel}
    {providerConnections}
    {freebuffSessions}
    onSelectFreebuffAccount={selectFreebuffAccount}
    {gridModels}
    {allAvailableModels}
    {modelCaps}
    {modelTestErrors}
    {checkIsActiveSession}
    {copiedModelId}
    onTestModel={testModel}
    onCopyModelId={copyModelId}
    onEditCustomModel={(model) => {
      editingModel = providerCustomModels.find((c) => c.id === model.id) ?? null
      showAddCustomModelModal = !!editingModel
    }}
    onOpenCapsEditor={(pid, modelId) => {
      capsEditorProvider = pid
      capsEditorModel = modelId
      showCapsEditor = true
    }}
    onDeleteModel={handleDeleteModel}
    onAddModelClick={() => {
      editingModel = null
      showAddCustomModelModal = true
    }}
    showLiveCatalogImport={(providerId === 'cline' || providerId === 'clinepass' || providerId === 'qoder' || providerId === 'qoder-cn' || providerId === 'qoder-team' || providerId === 'commandcode' || providerId === 'commandcode-goat' || providerId === 'vercel-ai-gateway' || providerId === 'chutes' || providerId === 'nvidia' || providerId === 'ollama' || providerId === 'openrouter') && providerConnections.some((c) => c.isActive !== 0)}
    {isImportingLiveCatalogModels}
    onImportLiveCatalogModels={handleImportLiveCatalogModels}
    isQoderLike={providerId === 'qoder' || providerId === 'qoder-cn' || providerId === 'qoder-team'}
    {isCheckingLatest}
    {checkAllProgress}
    onCheckAllModels={handleCheckAllModels}
    {canListLiveModels}
    onCheckLatestModels={handleCheckLatestModels}
    {isSyncingModels}
    onSyncModelDeprecations={handleSyncModelDeprecations}
    {latestModels}
    {latestError}
    onAddLatestModel={handleAddLatestModel}
    {suggestedNotAdded}
    onSubmitAddCustomModel={submitAddCustomModel}
    {disabledModelIds}
  />
</div>

<!-- Modals -->

<!-- Import from /models staging panel: the fetched catalog lives only here
     until the operator adds a chip; nothing is written on open. -->
{#if showImportPreview}
  <ModelImportPreview
    models={importPreviewModels}
    activeIds={importPreviewActiveIds}
    search={importPreviewSearch}
    busy={isImportPreviewLoading}
    testStatuses={importPreviewTestStatuses}
    testErrors={importPreviewTestErrors}
    testLatency={importPreviewTestLatency}
    onSearch={(q) => (importPreviewSearch = q)}
    onAdd={handlePreviewAdd}
    onRemove={handlePreviewRemove}
    onTest={handlePreviewTest}
    onAddAll={handlePreviewAddAll}
    onRemoveAll={handlePreviewRemoveAll}
    onTestSelected={handlePreviewTestSelected}
    testing={isImportPreviewTesting}
    onClose={closeImportPreview}
  />
{/if}

<!-- 1. Risk Notice Modal -->
<Modal isOpen={showRiskNoticeModal} onClose={() => (showRiskNoticeModal = false)} title="Risk Notice" size="sm">
  <p class="text-xs text-red-600 dark:text-yellow-400 leading-relaxed">
    ⚠️ Risk Notice: This provider uses a subscription/OAuth session not officially licensed for proxy/router use. Account may be restricted or banned. Use at your own risk.
  </p>
  {#snippet footer()}
    <Button
      variant="secondary"
      size="sm"
      onclick={() => (showRiskNoticeModal = false)}
    >
      Cancel
    </Button>
    <Button
      variant="danger"
      size="sm"
      onclick={confirmRiskAndProceed}
    >
      I Understand, Continue
    </Button>
  {/snippet}
</Modal>

<!-- 2. OAuth / Antigravity Connect Modal -->
<OAuthConnectModal
  isOpen={showOAuthModal}
  onClose={closeOAuthModal}
  {providerName}
  {providerId}
  {isClineOAuth}
  {isConnecting}
  {isPollingDevice}
  {oauthError}
  bind:oauthAuthUrl
  {copiedAuthUrl}
  bind:callbackInput
  {deviceUserCode}
  {deviceInterval}
  bind:autoclawCaptchaHost
  {autoclawCaptchaBusy}
  bind:specialToken
  bind:specialExtra
  bind:specialBaseUrl
  bind:gitlabBaseUrl
  bind:gitlabClientId
  bind:gitlabClientSecret
  {kiroMethod}
  bind:kiroIdcStartUrl
  bind:kiroIdcRegion
  bind:kiroApiKey
  bind:kiroApiKeyRegion
  bind:kiroRefreshToken
  bind:kiroCliProxyJson
  {kiroSocialAuthUrl}
  bind:kiroSocialCallback
  {dashboardCallback}
  onSetKiroMethod={(m) => (kiroMethod = m)}
  onStartKiroDeviceFlow={startKiroDeviceFlow}
  onStartKiroSocial={startKiroSocial}
  onSubmitKiroApiKey={submitKiroApiKey}
  onStartKiroAutoImport={startKiroAutoImport}
  onSubmitKiroImport={submitKiroImport}
  onSubmitKiroCliProxyImport={submitKiroCliProxyImport}
  onSubmitKiroSocialCallback={submitKiroSocialCallback}
  onCursorAutoImportNow={cursorAutoImportNow}
  onCopyAuthUrl={copyAuthUrl}
  onPollDeviceOnce={pollDeviceOnce}
  onSubmitManualCallback={submitManualCallback}
  onStopOAuthFlow={stopOAuthFlow}
/>

<ApplyProxyModal
  isOpen={showApplyProxyModal}
  onClose={cancelApplyProxy}
  connectionCount={providerConnections.length}
  {isApplyingProxy}
  activeProxyPoolsCount={activeProxyPools.length}
  onApplyProxyRotate={handleApplyProxyRotate}
  onApplyProxyPool={handleApplyProxyPool}
  {proxyPoolSearch}
  onProxyPoolSearchInput={(v) => (proxyPoolSearch = v)}
  {filteredProxyPools}
  proxyPoolsCount={proxyPools.length}
  {applyProxyDone}
/>

<!-- 4. Edit Connection Modal -->
{#if editingConnection}
  <EditConnectionModal
    connection={editingConnection}
    onClose={() => (editingConnection = null)}
    onSave={saveEditingConnection}
    onSaveError={(message) => alert(message)}
  />
{/if}

<!-- 5. Add Custom Model Modal -->
{#if !isCompatibleNode}
<AddCustomModelModal
  isOpen={showAddCustomModelModal}
  providerAlias={storageAlias}
  editing={editingModel}
  onClose={() => {
    showAddCustomModelModal = false
    editingModel = null
  }}
  onSave={submitAddCustomModel}
  onBulkSaved={handleBulkModelsSaved}
/>
{/if}

<!-- 5a. Per-provider header overrides (upstream CustomConfigCard parity) -->
<ProviderHeaderOverridesModal
  isOpen={showHeaderOverrides}
  providerId={providerId}
  onClose={() => (showHeaderOverrides = false)}
/>

<ModelCapsEditorModal
  isOpen={showCapsEditor}
  providerId={capsEditorProvider}
  model={capsEditorModel}
  onClose={() => (showCapsEditor = false)}
  onSaved={() => refreshModelCaps(providerId)}
/>

<FreePiConnectModal
  isOpen={showFreePiConnect}
  onClose={() => (showFreePiConnect = false)}
  onConnected={onRefresh}
/>

<!-- 5b. Edit Compatible Node Modal (upstream EditCompatibleNodeModal parity) -->
<EditCompatibleNodeModal
  isOpen={showEditNodeModal && isCompatibleNode}
  node={selectedNode}
  isAnthropic={isAnthropicCompatibleNode}
  onClose={() => (showEditNodeModal = false)}
  onSave={handleSaveEditedNode}
  onLimitsSaved={(limits) => {
    selectedNode = selectedNode ? { ...selectedNode, limits } : selectedNode
  }}
/>

<!-- 6. Add Key Connection Modal (for non-oauth providers) -->
<AddConnectionModal
  isOpen={showAddKeyModal}
  providerId={providerId}
  providerName={providerName}
  isCompatible={!!selectedNode}
  isAnthropic={selectedNode?.apiType === 'responses'}
  existingNames={connections.map((c) => c.name).filter((n): n is string => !!n)}
  {proxyPools}
  error={addConnectionError}
  onClose={() => {
    addConnectionError = ''
    showAddKeyModal = false
  }}
  onSubmit={handleAddKeyConnection}
  onBulkDone={onRefresh}
/>

<ExportKeysModal
  isOpen={showExportKeysModal}
  providerId={providerId}
  providerName={providerName}
  onClose={() => (showExportKeysModal = false)}
/>
<ShareProviderModal
  isOpen={showShareProviderModal}
  providerId={providerId}
  providerName={providerName}
  isCompatibleNode={isCompatibleNode}
  node={selectedNode}
  connections={providerConnections}
  availableProviders={shareableProviders}
  onClose={() => (showShareProviderModal = false)}
/>
