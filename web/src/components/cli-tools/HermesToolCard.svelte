<script lang="ts">
  /**
   * Hermes per-profile configuration card.
   *
   * Port of upstream decolua/9router
   * `src/app/(dashboard)/dashboard/cli-tools/components/HermesToolCard.js`
   * (PR #4660), re-expressed with Svelte 5 runes and this repo's design
   * tokens. Upstream picks models through a `ModelSelectModal` driven by the
   * gateway's live model list; this repo has no such modal, so the model
   * fields are plain text inputs, matching the guide cards in CliToolsView.
   */
  import { untrack } from 'svelte'
  import {
    AlertTriangle,
    Check,
    ChevronRight,
    Copy,
    Layers,
    Loader2,
    RotateCcw,
    Save,
    Terminal,
  } from 'lucide-svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Card from '../../lib/ui/Card.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import Combobox from '../../lib/ui/Combobox.svelte'
  import Input from '../../lib/ui/Input.svelte'
  import IconButton from '../../lib/ui/IconButton.svelte'
  import { copyToClipboard } from '../../lib/clipboard'
  import { HERMES_ROLES, hermesRoleLabel } from '../../lib/hermesRoles'
  import {
    activeRoleModels,
    hermesConfigYaml,
    hermesEnvContent,
    hermesHomeDir,
    isKnown9RouterEndpoint,
    normalizeHermesEndpoint,
    profileStatus,
    type EndpointContext,
  } from '../../lib/hermesConfig'
  import { ApiError, api, type APIKey, type HermesProfile, type HermesSettingsResponse } from '../../api/client'

  interface Props {
    /** Whether the status scan found a local Hermes install. */
    installed?: boolean
    apiKeys?: APIKey[]
  }

  let { installed = false, apiKeys = [] }: Props = $props()

  let settings = $state<HermesSettingsResponse | null>(null)
  let profiles = $state<HermesProfile[]>([])
  let activeProfile = $state('default')
  let checking = $state(false)
  let applying = $state(false)
  let applyingAll = $state(false)
  let resetting = $state(false)
  let message = $state<{ type: 'success' | 'error'; text: string } | null>(null)
  let endpoint = $state('')
  let selectedApiKey = $state('')
  let selectedModel = $state('')
  let roleModels = $state<Record<string, string>>({})
  let showRoles = $state(false)
  let showManualConfig = $state(false)
  let copiedCommand = $state('')
  let tunnelUrl = $state('')
  let tailscaleUrl = $state('')

  // SSR fallback uses the Go default port; the live origin wins on mount.
  let localOrigin = $state(typeof window !== 'undefined' ? window.location.origin : 'http://127.0.0.1:20130')
  $effect(() => {
    if (typeof window !== 'undefined') localOrigin = window.location.origin
  })

  const endpointContext = $derived<EndpointContext>({ localOrigin, tunnelUrl, tailscaleUrl })
  // The server appends /v1, so what we display and what we send both omit it.
  let effectiveEndpoint = $derived(normalizeHermesEndpoint(endpoint, localOrigin))
  let activeProfileData = $derived(profiles.find((p) => p.name === activeProfile) ?? null)
  let runCommand = $derived(activeProfileData?.command || (activeProfile === 'default' ? 'hermes' : `hermes -p ${activeProfile}`))
  let keyToUse = $derived(selectedApiKey.trim() || apiKeys[0]?.key || '')
  let currentBaseUrl = $derived(settings?.settings?.model?.base_url ?? '')

  function selections() {
    return [
      { role: 'default', model: selectedModel.trim() },
      ...activeRoleModels(roleModels),
    ]
  }

  async function loadProfiles() {
    const res = await api.getHermesProfiles()
    profiles = res.profiles ?? []
    if (!profiles.some((p) => p.name === activeProfile)) activeProfile = 'default'
  }

  // Mirrors the settings payload into the form. Both fields are always reset:
  // values from the previously selected profile must not leak into the next.
  function hydrate(data: HermesSettingsResponse) {
    const model = data.settings?.model
    selectedModel = model?.default ?? ''
    roleModels = {}
    if (data.settings?.delegation?.model) roleModels.delegation = data.settings.delegation.model
    for (const [role, cfg] of Object.entries(data.settings?.auxiliary ?? {})) {
      if (cfg?.model) roleModels[role] = cfg.model
    }
    endpoint = data.settings?.model?.base_url
      ? normalizeHermesEndpoint(data.settings.model.base_url, localOrigin)
      : localOrigin
  }

  async function loadSettings(profile = activeProfile) {
    checking = true
    try {
      const data = await api.getHermesSettings(profile)
      settings = data
      hydrate(data)
    } catch (err) {
      const text = err instanceof Error ? err.message : 'Failed to load Hermes settings'
      // A 404 means the profile vanished (deleted in another tab): fall back
      // to default and re-read the profile list rather than leaving a dead
      // selection on screen. The status code is the signal — the message text
      // is written for humans and can change.
      if (err instanceof ApiError && err.status === 404) {
        message = { type: 'error', text }
        activeProfile = 'default'
        await loadProfiles()
        await loadSettings('default')
        return
      }
      settings = { installed: false, settings: null, message: text }
      message = { type: 'error', text }
    } finally {
      checking = false
    }
  }

  // Fire once on mount. `untrack` keeps the state this writes (selectedApiKey,
  // profiles, settings) out of the dependency set — re-running on those would
  // re-hydrate the form and wipe what the user is typing.
  $effect(() => {
    if (typeof window === 'undefined') return
    untrack(() => {
      void (async () => {
        if (apiKeys.length > 0 && !selectedApiKey) selectedApiKey = apiKeys[0].key
        await loadProfiles()
        await loadSettings('default')
        const tunnel = await api.getTunnelStatus().catch(() => null)
        tunnelUrl = tunnel?.tunnel?.tunnelUrl ?? tunnel?.tunnel?.publicUrl ?? ''
        tailscaleUrl = tunnel?.tailscale?.tunnelUrl ?? ''
      })()
    })
  })

  async function selectProfile(name: string) {
    if (name === activeProfile) return
    activeProfile = name
    message = null
    roleModels = {}
    selectedModel = ''
    await loadSettings(name)
  }

  async function copyCommand() {
    if (await copyToClipboard(runCommand)) {
      copiedCommand = runCommand
      setTimeout(() => (copiedCommand = ''), 2000)
    }
  }

  async function afterChange() {
    await loadProfiles()
    await loadSettings(activeProfile)
  }

  async function handleApply() {
    applying = true
    message = null
    try {
      const res = await api.applyHermesSettings({
        profile: activeProfile,
        baseUrl: effectiveEndpoint,
        apiKey: keyToUse || null,
        selections: selections(),
      })
      message = { type: 'success', text: res.message || `Settings applied to ${activeProfile === 'default' ? 'the default profile' : `profile "${activeProfile}"`}.` }
      await afterChange()
    } catch (err) {
      message = { type: 'error', text: err instanceof Error ? err.message : 'Failed to apply settings' }
    } finally {
      applying = false
    }
  }

  // The endpoint field mirrors whatever the active profile currently points
  // at, so it can hold a foreign provider URL; propagating that (and its key)
  // to every profile would be a mistake. Hence the known-endpoint guard.
  async function handleApplyAll() {
    if (!isKnown9RouterEndpoint(effectiveEndpoint, endpointContext)) {
      message = {
        type: 'error',
        text: `"${effectiveEndpoint}" is not a 9router endpoint. Select the local, tunnel, Tailscale or a saved 9router endpoint before applying to all profiles.`,
      }
      return
    }
    applyingAll = true
    message = null
    try {
      const res = await api.applyHermesToAll({
        baseUrl: effectiveEndpoint,
        apiKey: keyToUse || null,
        model: selectedModel.trim(),
      })
      const results = res.results ?? []
      const notUpdated = results.filter((r) => r.status !== 'updated')
      if (notUpdated.length === 0) {
        message = { type: 'success', text: res.message || `Endpoint and API key applied to ${res.updated ?? 0} profile(s).` }
      } else {
        const detail = notUpdated.map((r) => `${r.profile} — ${r.reason || r.status}`).join('; ')
        message = {
          type: (res.updated ?? 0) > 0 ? 'success' : 'error',
          text: `Updated ${res.updated ?? 0} profile(s), skipped ${notUpdated.length}: ${detail}`,
        }
      }
      await afterChange()
    } catch (err) {
      message = { type: 'error', text: err instanceof Error ? err.message : 'Failed to apply settings' }
    } finally {
      applyingAll = false
    }
  }

  async function handleReset() {
    resetting = true
    message = null
    try {
      const res = await api.resetHermesSettings(activeProfile)
      message = { type: 'success', text: res.message || `Settings reset for ${activeProfile}.` }
      await afterChange()
    } catch (err) {
      message = { type: 'error', text: err instanceof Error ? err.message : 'Failed to reset settings' }
    } finally {
      resetting = false
    }
  }

  let manualConfigs = $derived([
    { filename: `${hermesHomeDir(activeProfile)}/config.yaml`, content: hermesConfigYaml({ default: selectedModel, roles: roleModels }, effectiveEndpoint, runCommand) },
    { filename: `${hermesHomeDir(activeProfile)}/.env`, content: hermesEnvContent(keyToUse) },
  ])

  const STATUS_DOT = {
    configured: 'bg-green-500',
    other: 'bg-blue-500',
    not_configured: 'bg-yellow-500',
  } as const
  const STATUS_LABEL = {
    configured: 'Connected',
    other: 'Other endpoint',
    not_configured: 'Not configured',
  } as const
</script>

<Card padding="xs">
  {#if checking}
    <div class="flex items-center gap-2 text-sm text-text-muted py-2">
      <Loader2 class="w-4 h-4 animate-spin" />
      <span>Checking Hermes Agent…</span>
    </div>
  {:else if settings && !settings.installed}
    <div class="flex flex-col gap-3 p-4 rounded-[10px] bg-yellow-500/10 border border-yellow-500/30">
      <div class="flex items-start gap-3">
        <AlertTriangle class="w-5 h-5 text-warning shrink-0" />
        <div class="flex-1">
          <p class="font-semibold text-warning">Hermes Agent not detected locally</p>
          <p class="text-sm text-text-muted">
            Install: curl -fsSL https://raw.githubusercontent.com/NousResearch/hermes-agent/main/scripts/install.sh | bash
          </p>
        </div>
      </div>
      <Button
        variant="outline"
        size="sm"
        onclick={() => (showManualConfig = true)}
        class="self-start !bg-warning/20 !border-warning/40 !text-warning"
      >
        <Copy class="w-3.5 h-3.5" />
        Manual Config
      </Button>
    </div>
  {:else if settings?.installed}
    <div class="flex flex-col gap-4">
      {#if profiles.length > 1}
        <!-- Not SegmentedControl: each option additionally renders a
             per-item colored status dot (profileStatus) and a conditional
             secondary command-name span, neither of which fits
             SegmentedControl's single plain-text label slot. -->
        <div class="flex flex-col gap-1.5">
          <div class="flex flex-wrap items-center gap-1.5" role="group" aria-label="Profile">
            <span class="text-xs font-semibold text-text-main mr-1">Profile</span>
            {#each profiles as p (p.name)}
              {@const status = profileStatus(p, endpointContext)}
              <button
                type="button"
                aria-pressed={p.name === activeProfile}
                onclick={() => selectProfile(p.name)}
                title="{p.isDefault ? 'Default profile' : p.command} — {STATUS_LABEL[status]}"
                class="flex items-center gap-1.5 px-2 py-1 rounded border text-xs cursor-pointer transition-colors {p.name === activeProfile
                  ? 'border-brand-500 bg-brand-500/10 text-brand-500'
                  : 'bg-surface border-border text-text-muted hover:text-text-main'}"
              >
                <span class="size-1.5 rounded-full shrink-0 {STATUS_DOT[status]}"></span>
                <span class="font-medium">{p.displayName || p.name}</span>
                {#if p.displayName && !p.isDefault}
                  <span class="font-mono text-[10px] opacity-60">{p.name}</span>
                {/if}
              </button>
            {/each}
          </div>
          <div class="flex items-center gap-2 text-xs text-text-muted">
            <Terminal class="w-3.5 h-3.5 shrink-0" />
            <code class="px-1.5 py-0.5 rounded bg-surface-2 font-mono text-[11px]">{runCommand}</code>
            <IconButton
              icon={copiedCommand === runCommand ? 'check' : 'content_copy'}
              label="Copy command"
              size="sm"
              class={copiedCommand === runCommand ? '!text-success' : ''}
              onclick={copyCommand}
            />
            <span class="hidden sm:inline">— every profile runs as its own agent with its own model.</span>
          </div>
        </div>
      {/if}

      <div class="flex flex-col gap-2">
        <div class="flex flex-col sm:flex-row sm:items-center gap-1.5 sm:gap-2">
          <span class="text-xs font-semibold text-text-main sm:w-32 sm:text-right sm:text-sm">Endpoint</span>
          <Input
            type="text"
            size="sm"
            bind:value={endpoint}
            placeholder="{localOrigin} (the server appends /v1)"
            class="flex-1 min-w-0"
          />
        </div>

        {#if currentBaseUrl}
          <div class="flex flex-col sm:flex-row sm:items-center gap-1.5 sm:gap-2">
            <span class="text-xs font-semibold text-text-main sm:w-32 sm:text-right sm:text-sm">Current</span>
            <span class="flex-1 min-w-0 truncate rounded bg-surface-2 px-2 py-1.5 text-xs text-text-muted">{currentBaseUrl}</span>
          </div>
        {/if}

        <div class="flex flex-col sm:flex-row sm:items-center gap-1.5 sm:gap-2">
          <span class="text-xs font-semibold text-text-main sm:w-32 sm:text-right sm:text-sm">API Key</span>
          <Combobox
            value={selectedApiKey}
            ariaLabel="API key"
            size="sm"
            class="flex-1 min-w-0"
            options={apiKeys.length === 0
              ? [{ value: '', label: 'No key created' }]
              : apiKeys.map((key) => ({ value: key.key, label: key.name || key.keyDisplay || key.key }))}
            onChange={(v) => (selectedApiKey = v)}
          />
        </div>

        <div class="flex flex-col sm:flex-row sm:items-center gap-1.5 sm:gap-2">
          <span class="text-xs font-semibold text-text-main sm:w-32 sm:text-right sm:text-sm">Default Model</span>
          <Input
            type="text"
            size="sm"
            bind:value={selectedModel}
            placeholder="provider/model-id"
            class="flex-1 min-w-0"
          />
        </div>

        <div>
          <!-- Disclosure header, not a push-button: left-aligned chevron +
               label, the same shape QuotaTrackerView's provider-group header
               uses (also a raw <button> there) rather than Button's
               centered icon+label layout. -->
          <button
            type="button"
            onclick={() => (showRoles = !showRoles)}
            aria-expanded={showRoles}
            class="flex items-center gap-1 text-xs font-semibold text-text-main hover:text-brand-500 cursor-pointer"
          >
            <ChevronRight class="w-4 h-4 text-text-muted transition-transform {showRoles ? 'rotate-90' : ''}" />
            Model Roles (optional)
          </button>
          {#if showRoles}
            <div class="mt-2 flex flex-col gap-1.5">
              {#each HERMES_ROLES as role (role.id)}
                <div class="flex flex-col sm:flex-row sm:items-center gap-1.5 sm:gap-2">
                  <span class="text-xs font-semibold text-text-main sm:w-32 sm:text-right sm:text-sm truncate" title={role.label}>
                    {hermesRoleLabel(role.id)}
                  </span>
                  <Input
                    type="text"
                    size="sm"
                    value={roleModels[role.id] ?? ''}
                    oninput={(e) => (roleModels = { ...roleModels, [role.id]: (e.currentTarget as HTMLInputElement).value })}
                    placeholder="inherit default"
                    class="flex-1 min-w-0"
                  />
                </div>
              {/each}
              <p class="text-xs text-text-muted">Empty roles inherit the default model.</p>
            </div>
          {/if}
        </div>
      </div>

      {#if message}
        <div class="flex items-start gap-2 px-2 py-1.5 rounded text-xs {message.type === 'success' ? 'bg-success/10 text-success' : 'bg-danger/10 text-danger'}">
          {#if message.type === 'success'}
            <Check class="w-3.5 h-3.5 shrink-0" />
          {:else}
            <AlertTriangle class="w-3.5 h-3.5 shrink-0" />
          {/if}
          <span class="break-words">{message.text}</span>
        </div>
      {/if}

      <div class="flex flex-col sm:flex-row sm:items-center gap-2">
        <Button variant="primary" size="sm" onclick={handleApply} disabled={!selectedModel.trim() || applying}>
          <Save class="w-3.5 h-3.5" />Apply
        </Button>
        {#if profiles.length > 1}
          <Button
            variant="secondary"
            size="sm"
            onclick={handleApplyAll}
            disabled={applyingAll}
            title="Set the endpoint and API key on every profile that routes through 9router. Each profile keeps its own model."
          >
            <Layers class="w-3.5 h-3.5" />Apply to All Profiles
          </Button>
        {/if}
        <Button variant="outline" size="sm" onclick={handleReset} disabled={!settings.has9Router || resetting}>
          <RotateCcw class="w-3.5 h-3.5" />Reset
        </Button>
        <Button variant="ghost" size="sm" onclick={() => (showManualConfig = true)}>
          <Copy class="w-3.5 h-3.5" />Manual Config
        </Button>
      </div>
    </div>
  {:else}
    <div class="py-2 text-sm text-text-muted">
      {installed ? 'Loading Hermes settings…' : 'Checking Hermes Agent…'}
    </div>
  {/if}
</Card>

<Modal isOpen={showManualConfig} onClose={() => (showManualConfig = false)} title="Hermes Agent — Manual Configuration" size="lg">
  <p class="-mt-2 mb-2 text-xs text-text-muted">Write these into {hermesHomeDir(activeProfile)} when you prefer to edit the files yourself.</p>
  <div class="space-y-4">
    {#each manualConfigs as cfg (cfg.filename)}
      <div class="space-y-1.5">
        <div class="flex items-center justify-between">
          <span class="text-xs font-bold text-text-main font-mono">{cfg.filename}</span>
          <Button variant="ghost" size="sm" onclick={() => copyToClipboard(cfg.content)} class="!h-auto !p-0 text-brand-500 hover:opacity-80">
            <Copy class="w-3.5 h-3.5" />Copy
          </Button>
        </div>
        <pre class="p-3 rounded-xl bg-bg border border-border font-mono text-xs text-text-main whitespace-pre-wrap select-all">{cfg.content}</pre>
      </div>
    {/each}
  </div>
</Modal>