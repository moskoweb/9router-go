<script lang="ts">
  import {
    Check,
    Database,
    Download,
    Loader2,
    RefreshCw,
    Save,
    Shield,
    Upload,
    Zap
  } from 'lucide-svelte'
  import { api, type Settings } from '../api/client'
  import Button from '../lib/ui/Button.svelte'
  import ModelHealthPanel from './settings/ModelHealthPanel.svelte'
  import Select from '../lib/ui/Select.svelte'
  import Toggle from '../lib/ui/Toggle.svelte'

  let {
    settings = {},
    onRefresh
  }: {
    settings: Settings
    onRefresh: () => void
  } = $props()

  let formData = $state<Settings>({})
  let isSaving = $state(false)
  let resetProvider = $state('antigravity')
  let isResetting = $state(false)

  $effect(() => {
    formData = { ...settings }
  })

  async function handleSave() {
    try {
      isSaving = true
      await api.updateSettings(formData)
      onRefresh()
      alert('System configuration and token savers updated successfully!')
    } catch (err) {
      alert(`Failed to save settings: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      isSaving = false
    }
  }

  async function handleResetHealth() {
    try {
      isResetting = true
      await api.resetHealth(resetProvider)
      alert(`Health state and rate-limit locks for '${resetProvider}' have been reset.`)
    } catch (err) {
      alert(`Failed to reset health: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      isResetting = false
    }
  }
</script>

<div class="space-y-6">
  <!-- Page header -->
  <div class="flex flex-col sm:flex-row sm:items-end justify-between gap-4">
    <div class="space-y-1.5">
      <div class="flex items-center gap-2">
        <span class="font-code text-[10px] uppercase tracking-wider text-brand-500 px-2 py-0.5 rounded bg-brand-500/10 border border-brand-500/25 font-bold">
          System Control
        </span>
      </div>
      <h1 class="font-headline text-2xl sm:text-3xl font-bold text-text-main tracking-tight">
        Local Mode & Gateway Configuration
      </h1>
      <p class="font-body text-xs sm:text-sm text-text-muted max-w-2xl leading-relaxed">
        Manage persistent SQLite state, master auth credentials, and load routing algorithms.
      </p>
    </div>

    <Button variant="primary" size="md" onclick={handleSave} disabled={isSaving} class="!shadow-md !shadow-brand-500/25">
      {#if isSaving}
        <Loader2 class="w-3.5 h-3.5 animate-spin" />
      {:else}
        <Save class="w-3.5 h-3.5" />
      {/if}
      Save System State
    </Button>
  </div>

  <!-- 3 Main Configuration Cards (Stitch Design) -->
  <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
    <!-- Card 1: Runtime Storage -->
    <div class="p-6 rounded-xl bg-surface border border-border space-y-4 shadow-xl flex flex-col justify-between">
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <Database class="w-4 h-4 text-success" />
            <h3 class="font-headline text-sm font-bold text-text-main">Runtime Storage</h3>
          </div>
          <span class="font-code text-[10px] text-success bg-success/10 px-2 py-0.5 rounded border border-success/20">
            Server managed
          </span>
        </div>

        <div class="p-3 rounded-lg bg-bg border border-border space-y-1 font-code text-xs">
          <div class="text-[10px] text-text-muted uppercase">Default Database Location</div>
          <div class="text-info font-semibold">~/.9router/db/data.sqlite</div>
          <div class="text-[10px] text-text-subtle pt-1">SQLite WAL • Configurable with DB_PATH or DATA_DIR</div>
          <div class="text-[10px] text-text-subtle pt-1">No automatic versioned schema migration; initialize a fresh database from a compatible upstream schema.</div>
        </div>
      </div>

      <div class="flex items-center gap-2 pt-2">
        <Button variant="secondary" size="md" fullWidth>
          <Download class="w-3.5 h-3.5 text-info" />
          Download Backup
        </Button>

        <Button variant="secondary" size="md" fullWidth>
          <Upload class="w-3.5 h-3.5 text-brand-400" />
          Import Backup
        </Button>
      </div>
    </div>

    <!-- Card 2: Routing Strategy & Token Saver Engines -->
    <div class="p-6 rounded-xl bg-surface border border-border space-y-4 shadow-xl">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <Zap class="w-4 h-4 text-brand-500" />
          <h3 class="font-headline text-sm font-bold text-text-main">Routing Strategy & Token Saver</h3>
        </div>
        <span class="font-code text-[10px] text-info bg-info/10 px-2 py-0.5 rounded border border-info/20">
          Active Engine
        </span>
      </div>

      <div class="space-y-3 font-body text-xs">
        <!-- RTK -->
        <div class="flex items-center justify-between p-3 rounded-lg bg-bg border border-border">
          <div>
            <div class="font-bold text-text-main flex items-center gap-1.5">
              <span>RTK Compression</span>
              <span class="text-[9px] px-1.5 py-0.2 rounded bg-success/15 text-success font-code">60-80% Savings</span>
            </div>
            <div class="text-[11px] text-text-muted">Filters repetitive CLI, build, and git output</div>
          </div>
          <Toggle
            checked={!!formData.rtkEnabled}
            label="Enable RTK compression"
            onChange={(v) => (formData.rtkEnabled = v)}
          />
        </div>

        <!-- Caveman -->
        <div class="flex items-center justify-between p-3 rounded-lg bg-bg border border-border">
          <div>
            <div class="font-bold text-text-main">Caveman Terse Output</div>
            <div class="text-[11px] text-text-muted">Instructs model to reply in concise, zero-filler language</div>
          </div>
          <Toggle
            checked={!!formData.cavemanEnabled}
            label="Enable Caveman terse output"
            onChange={(v) => (formData.cavemanEnabled = v)}
          />
        </div>

        <!-- Ponytail -->
        <div class="flex items-center justify-between p-3 rounded-lg bg-bg border border-border">
          <div>
            <div class="font-bold text-text-main">Ponytail Code Style</div>
            <div class="text-[11px] text-text-muted">Enforces pragmatic, minimal boilerplate code style</div>
          </div>
          <Toggle
            checked={!!formData.ponytailEnabled}
            label="Enable Ponytail code style"
            onChange={(v) => (formData.ponytailEnabled = v)}
          />
        </div>

        <!-- ADHD -->
        <div class="flex items-center justify-between p-3 rounded-lg bg-bg border border-border">
          <div>
            <div class="font-bold text-text-main">I have ADHD (Action-First)</div>
            <div class="text-[11px] text-text-muted">Action-first output: command/code first, bounded steps, no fluff</div>
          </div>
          <Toggle
            checked={!!formData.adhdEnabled}
            label="Enable ADHD action-first output"
            onChange={(v) => (formData.adhdEnabled = v)}
          />
        </div>
      </div>
    </div>
  </div>

  <!-- Bottom Row: Security & Rate Limit Reset -->
  <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
    <!-- Security & Master Access -->
    <div class="p-6 rounded-xl bg-surface border border-border space-y-4 shadow-xl">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <Shield class="w-4 h-4 text-info" />
          <h3 class="font-headline text-sm font-bold text-text-main">Security & Master Access</h3>
        </div>
        <div class="flex items-center gap-2 font-code text-xs">
          <span class="text-text-muted">Require Login:</span>
          <Toggle
            checked={!!formData.requireApiKey}
            size="sm"
            label="Require API key for client requests"
            onChange={(v) => (formData.requireApiKey = v)}
          />
        </div>
      </div>

      <p class="font-body text-xs text-text-muted">
        When enabled, client requests to <code class="font-code text-info">/v1/chat/completions</code> must provide a valid Bearer token from the CLI & Remote Access table.
      </p>
    </div>

    <!-- Health & Rate Limit Cache Reset -->
    <div class="p-6 rounded-xl bg-surface border border-border space-y-4 shadow-xl">
      <div class="flex items-center gap-2">
        <RefreshCw class="w-4 h-4 text-brand-400" />
        <h3 class="font-headline text-sm font-bold text-text-main">Failover Health Cache Reset</h3>
      </div>

      <p class="font-body text-xs text-text-muted">
        If an upstream credential hit HTTP 429 and was placed in cooldown, clear its lockout state manually:
      </p>

      <div class="flex items-center gap-2">
        <Select
          value={resetProvider}
          size="md"
          ariaLabel="Provider to reset"
          class="flex-1"
          options={[
            { value: 'antigravity', label: 'antigravity (Google AI)' },
            { value: 'freebuff', label: 'freebuff (Codebuff)' },
            { value: 'clinepass', label: 'clinepass' },
            { value: 'deepseek', label: 'deepseek' },
            { value: 'groq', label: 'groq' },
          ]}
          onChange={(v) => (resetProvider = v)}
        />

        <Button variant="secondary" size="md" onclick={handleResetHealth} disabled={isResetting}>
          {#if isResetting}
            <Loader2 class="w-3.5 h-3.5 animate-spin text-info" />
          {:else}
            <Check class="w-3.5 h-3.5 text-success" />
          {/if}
          Reset Cooldown
        </Button>
      </div>
    </div>
    <!-- Card 3: Model Health -->
    <div class="p-6 rounded-xl bg-surface border border-border space-y-4 shadow-xl lg:col-span-2">
      <div class="flex items-center gap-2">
        <span class="material-symbols-outlined text-[16px] text-brand-500">monitor_heart</span>
        <h3 class="font-headline text-sm font-bold text-text-main">Model Health</h3>
        <span class="font-code text-[10px] text-text-muted bg-surface-2 px-2 py-0.5 rounded border border-border">
          automatic
        </span>
      </div>
      <ModelHealthPanel />
    </div>
  </div>
</div>
