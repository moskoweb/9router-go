<script lang="ts">
  import { onMount } from 'svelte'
  import {
    ExternalLink,
    Key,
    RefreshCw,
    Terminal
  } from 'lucide-svelte'
  import { copyToClipboard } from '../lib/clipboard'
  import { api, type APIKey, type MitmStatusResponse } from '../api/client'
  import HermesToolCard from './cli-tools/HermesToolCard.svelte'
  import CliToolConfigForm from './cli-tools/CliToolConfigForm.svelte'
  import Modal from '../lib/ui/Modal.svelte'
  import Button from '../lib/ui/Button.svelte'
  import IconButton from '../lib/ui/IconButton.svelte'
  import SegmentedControl from '../lib/ui/SegmentedControl.svelte'
  import Input from '../lib/ui/Input.svelte'

  // Domains each MITM card's intercept covers (internal/mitm/dns.go
  // InterceptedDomains), used to read that tool's slice of the shared
  // dnsStatus map the backend returns.
  const MITM_TOOL_DOMAINS: Record<string, string[]> = {
    antigravity: ['cloudcode-pa.googleapis.com', 'daily-cloudcode-pa.googleapis.com'],
    kiro: ['runtime.us-east-1.kiro.dev'],
  }

  interface Props {
    apiKeys?: APIKey[]
    onRefresh?: () => void
  }

  let {
    apiKeys = []
  }: Props = $props()

  let statuses = $state<Record<string, { installed?: boolean; version?: string | null; has9Router?: boolean } | null>>({})
  let isLoading = $state(true)
  let mitmStatus = $state<MitmStatusResponse>({ running: false, certExists: false, mitmDir: '', dnsStatus: {} })
  let mitmLoading = $state(true)
  let mitmActionPending = $state(false)
  let mitmActionError = $state<string | null>(null)
  let searchQuery = $state('')
  let activeCategory = $state<'all' | 'cli' | 'ide' | 'mitm'>('all')
  let copiedSnippetId = $state<string | null>(null)
  // Modal target for the tool-detail dialog. d8aa5ec3 dropped this declaration
  // while leaving ~20 references behind, so the template threw
  // "ReferenceError: selectedTool is not defined" and the view never rendered
  // past the loading state. tsc does not typecheck .svelte files and the svelte
  // compiler does not scope-check templates, so nothing in CI noticed.
  let selectedTool = $state<ToolItem | null>(null)

  // Claude Code specific settings
  let autoCompactWindow = $state<'default' | '100k' | '150k' | '180k'>('default')
  let enable1mContext = $state(false)
  // SSR fallback uses the Go default port 20130; live origin wins on mount.
  let localOrigin = $state(typeof window !== 'undefined' ? window.location.origin : 'http://localhost:20130')
  const ADAPTER_SUPPORTED_TOOLS = new Set([
    'claude',
    'codex',
    'opencode',
    'droid',
    'crush',
    'kilo',
    'cline',
    'pi',
  ])
  onMount(() => {
    if (typeof window !== 'undefined') {
      localOrigin = window.location.origin
    }
    loadStatuses()
    loadMitmStatus()
  })

  // What the guide cards paste. With no key on the instance the snippet still
  // has to be shaped like a real config, so it carries an explicit
  // placeholder rather than an empty string (an empty apiKey makes pi treat
  // the provider as unauthenticated) and the card says why it is a placeholder.
  const API_KEY_PLACEHOLDER = '<your-9router-api-key>'
  let snippetApiKey = $derived(apiKeys[0]?.key || API_KEY_PLACEHOLDER)
  let noApiKey = $derived(!apiKeys[0]?.key)

  async function loadStatuses() {
    isLoading = true
    try {
      statuses = await api.getCliToolsStatuses()
    } finally {
      isLoading = false
    }
  }

  async function loadMitmStatus() {
    mitmLoading = true
    try {
      mitmStatus = await api.getMitmStatus()
    } finally {
      mitmLoading = false
    }
  }

  // mitmDomainsActive reports whether every domain a given MITM tool
  // intercepts currently resolves to the local proxy (backend dnsStatus map).
  function mitmDomainsActive(toolId: string): boolean {
    const domains = MITM_TOOL_DOMAINS[toolId] || []
    if (domains.length === 0 || !mitmStatus.dnsStatus) return false
    return domains.every((d) => mitmStatus.dnsStatus?.[d])
  }

  async function handleMitmEnable() {
    if (!confirm('Enable MITM proxy? This binds port 443 locally and adds entries to /etc/hosts to redirect intercepted tool traffic. It requires root or CAP_NET_BIND_SERVICE on the gateway process.')) {
      return
    }
    mitmActionPending = true
    mitmActionError = null
    try {
      const res = await api.enableMitm()
      if (!res.success) {
        mitmActionError = res.error || 'Failed to enable MITM proxy'
      }
    } catch (err: any) {
      mitmActionError = err?.message || 'Failed to enable MITM proxy'
    } finally {
      mitmActionPending = false
      loadMitmStatus()
    }
  }

  async function handleMitmDisable() {
    if (!confirm('Disable MITM proxy? This stops the TLS proxy and removes the /etc/hosts redirect entries it added.')) {
      return
    }
    mitmActionPending = true
    mitmActionError = null
    try {
      const res = await api.disableMitm()
      if (!res.success) {
        mitmActionError = res.error || 'Failed to disable MITM proxy'
      }
    } catch (err: any) {
      mitmActionError = err?.message || 'Failed to disable MITM proxy'
    } finally {
      mitmActionPending = false
      loadMitmStatus()
    }
  }

  interface ToolItem {
    id: string
    name: string
    category: 'cli' | 'ide' | 'mitm'
    description: string
    color: string
    image?: string
    icon?: string
    configType: 'env' | 'settings' | 'guide' | 'mitm'
    envVars?: Record<string, string>
    instructions?: string[]
    defaultKey?: string
  }

  let toolsCatalog = $derived.by((): ToolItem[] => [
    {
      id: 'claude',
      name: 'Claude Code',
      category: 'cli',
      image: '/providers/claude.png',
      description: 'Anthropic Claude Code CLI research & coding agent',
      color: '#D97757',
      configType: 'env',
      envVars: {
        ANTHROPIC_BASE_URL: `${localOrigin}`,
        ANTHROPIC_API_KEY: 'sk-9router-local-token',
        ...(autoCompactWindow !== 'default'
          ? {
              CLAUDE_CODE_AUTO_COMPACT_WINDOW:
                autoCompactWindow === '100k'
                  ? '100000'
                  : autoCompactWindow === '150k'
                    ? '150000'
                    : '180000',
            }
          : {}),
      },
      instructions: [
        `Add to your shell profile (~/.zshrc or ~/.bashrc):`,
        `export ANTHROPIC_BASE_URL="${localOrigin}"`,
        `export ANTHROPIC_API_KEY="<your-api-key>"`,
        ...(autoCompactWindow !== 'default'
          ? [
              `export CLAUDE_CODE_AUTO_COMPACT_WINDOW="${
                autoCompactWindow === '100k'
                  ? '100000'
                  : autoCompactWindow === '150k'
                    ? '150000'
                    : '180000'
              }"`,
            ]
          : []),
        enable1mContext
          ? `Run 'claude --model claude-sonnet-4-6[1m]' (or append [1m] to any supported 1M context model).`
          : `Run 'claude' in any directory to start coding with 9router-go routing.`,
      ],
    },
    {
      id: 'cursor',
      name: 'Cursor IDE',
      category: 'ide',
      image: '/providers/cursor.png',
      description: 'AI-first code editor with OpenAI/Anthropic model support',
      color: '#3B82F6',
      configType: 'settings',
      instructions: [
        'Open Cursor Settings > Models.',
        `Under OpenAI API Key: enter your 9router-go API Key.`,
        `Click Override OpenAI Base URL and enter: ${localOrigin}/v1`,
        'Enable your favorite models in the Cursor model list.',
      ],
    },
    {
      id: 'cline',
      name: 'Cline',
      category: 'ide',
      image: '/providers/cline.png',
      description: 'Autonomous coding agent extension for VS Code',
      color: '#F97316',
      configType: 'settings',
      instructions: [
        'Open Cline extension settings in VS Code.',
        'Select API Provider: "OpenAI Compatible".',
        `Set Base URL: ${localOrigin}/v1`,
        'Set API Key: enter your 9router-go API Key.',
        'Set Model ID: choose any configured model or combo.',
      ],
    },
    {
      id: 'antigravity',
      name: 'Antigravity MITM',
      category: 'mitm',
      image: '/providers/antigravity.png',
      description: 'Google Antigravity IDE proxy & tool uncloaking',
      color: '#4285F4',
      configType: 'mitm',
      instructions: [
        'Antigravity MITM intercepts Google Cloud Code PA traffic transparently.',
        `Point HTTP_PROXY or system proxy to 9router-go on port 20130.`,
        'All tools with _ide suffixes will be seamlessly uncloaked and routed to configured connections.',
      ],
    },
    {
      id: 'kiro',
      name: 'Kiro MITM',
      category: 'mitm',
      image: '/providers/kiro.png',
      description: 'Kiro AI IDE transparent request interception',
      color: '#A855F7',
      configType: 'mitm',
      instructions: [
        'Kiro MITM captures telemetry and auth token exchanges.',
        `Ensure Kiro network routing directs through 9router-go gateway.`,
      ],
    },
    {
      id: 'codex',
      name: 'OpenAI Codex CLI',
      category: 'cli',
      image: '/providers/codex.png',
      description: 'Command line coding assistant and OpenAI client',
      color: '#10B981',
      configType: 'env',
      envVars: {
        OPENAI_BASE_URL: `${localOrigin}/v1`,
        OPENAI_API_KEY: 'sk-9router-local-token',
      },
      instructions: [
        `export OPENAI_BASE_URL="${localOrigin}/v1"`,
        `export OPENAI_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'copilot',
      name: 'GitHub Copilot',
      category: 'ide',
      image: '/providers/copilot.png',
      description: 'GitHub Copilot completions and chat forwarding',
      color: '#6366F1',
      configType: 'guide',
      instructions: [
        'Configurable via VS Code HTTP proxy settings.',
        `Set "http.proxy": "${localOrigin}" in VS Code settings.json.`,
      ],
    },
    {
      id: 'droid',
      name: 'Factory Droid',
      category: 'cli',
      image: '/providers/droid.png',
      description: 'Factory Droid automated software engineering CLI',
      color: '#EC4899',
      configType: 'env',
      envVars: {
        DROID_BASE_URL: `${localOrigin}/v1`,
        DROID_API_KEY: 'sk-9router-local-token',
      },
      instructions: [
        `export DROID_BASE_URL="${localOrigin}/v1"`,
        `export DROID_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'devin',
      name: 'Devin CLI',
      category: 'cli',
      image: '/providers/devin-cli.png',
      description: 'Devin autonomous software engineer terminal CLI',
      color: '#14B8A6',
      configType: 'env',
      envVars: {
        DEVIN_BASE_URL: `${localOrigin}/v1`,
        DEVIN_API_KEY: 'sk-9router-local-token',
      },
      instructions: [
        `export DEVIN_BASE_URL="${localOrigin}/v1"`,
        `export DEVIN_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'hermes',
      name: 'Hermes Agent',
      category: 'cli',
      image: '/providers/hermes.png',
      description: 'Hermes multi-step autonomous agent environment',
      color: '#F59E0B',
      configType: 'env',
      envVars: {
        HERMES_BASE_URL: `${localOrigin}/v1`,
        HERMES_API_KEY: 'sk-9router-local-token',
      },
      instructions: [
        `export HERMES_BASE_URL="${localOrigin}/v1"`,
        `export HERMES_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'openclaw',
      name: 'Open Claw',
      category: 'cli',
      image: '/providers/openclaw.png',
      description: 'Open-source web scraping and agentic tool caller',
      color: '#8B5CF6',
      configType: 'env',
      instructions: [
        `export OPENCLAW_ENDPOINT="${localOrigin}/v1"`,
        `export OPENCLAW_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'kilo',
      name: 'Kilo Code',
      category: 'cli',
      image: '/providers/kilocode.png',
      description: 'Lightweight terminal coding assistant',
      color: '#06B6D4',
      configType: 'env',
      instructions: [
        `export KILO_BASE_URL="${localOrigin}/v1"`,
        `export KILO_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'grok-build',
      name: 'Grok Build',
      category: 'cli',
      image: '/providers/grok-cli.png',
      description: 'xAI Grok build and reasoning terminal suite',
      color: '#E11D48',
      configType: 'env',
      instructions: [
        `export GROK_BASE_URL="${localOrigin}/v1"`,
        `export GROK_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'opencode',
      name: 'OpenCode',
      category: 'cli',
      image: '/providers/opencode.png',
      description: 'Open source AI code engine with native completions',
      color: '#22C55E',
      configType: 'env',
      instructions: [
        `export OPENCODE_BASE_URL="${localOrigin}/v1"`,
        `export OPENCODE_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'cowork',
      name: 'Claude Cowork',
      category: 'ide',
      image: '/providers/claude.png',
      description: 'Claude Desktop MCP server and multi-agent coordination',
      color: '#D97757',
      configType: 'settings',
      instructions: [
        'Add 9router-go MCP servers to your claude_desktop_config.json.',
        `Point MCP endpoints to ${localOrigin}/v1.`,
      ],
    },
    {
      id: 'roo',
      name: 'Roo Code',
      category: 'ide',
      image: '/providers/roo.png',
      description: 'Roo Code VS Code AI assistant',
      color: '#38BDF8',
      configType: 'settings',
      instructions: [
        'In Roo Code provider settings, select OpenAI Compatible.',
        `Base URL: ${localOrigin}/v1`,
        'API Key: enter your 9router-go key.',
      ],
    },
    {
      id: 'continue',
      name: 'Continue.dev',
      category: 'ide',
      image: '/providers/continue.png',
      description: 'Open-source autopilot extension for VS Code & JetBrains',
      color: '#F43F5E',
      configType: 'settings',
      instructions: [
        'In ~/.continue/config.json, configure models with:',
        `"apiBase": "${localOrigin}/v1"`,
        '"apiKey": "<your-api-key>"',
      ],
    },
    {
      id: 'amp',
      name: 'Amp CLI',
      category: 'cli',
      image: '/providers/amp.png',
      color: '#F97316',
      description: 'Sourcegraph Amp coding assistant CLI with 9router-go model aliases',
      configType: 'guide',
      instructions: [
        `export OPENAI_BASE_URL="${localOrigin}/v1"`,
        `export OPENAI_API_KEY="<your-api-key>"`,
        `amp --model "gemini-2.5-pro"`,
      ],
    },
    {
      id: 'qwen',
      name: 'Qwen Code',
      category: 'cli',
      image: '/providers/qwen.png',
      color: '#10B981',
      description: 'Alibaba Qwen Code CLI — supports OpenAI, Anthropic & Gemini providers',
      configType: 'guide',
      instructions: [
        `Configure ~/.qwen/settings.json:`,
        `Set "selectedType": "openai", "baseUrl": "${localOrigin}/v1", "apiKey": "<your-api-key>"`,
      ],
    },
    {
      id: 'deepseek-tui',
      name: 'DeepSeek TUI',
      category: 'cli',
      image: '/providers/deepseek-tui.png',
      color: '#4D6BFE',
      description: 'DeepSeek Terminal Coding Agent (Rust TUI)',
      configType: 'env',
      instructions: [
        `Configure ~/.deepseek/config.toml:`,
        `Set provider to "openai" mode with base_url = "${localOrigin}/v1"`,
      ],
    },
    {
      id: 'jcode',
      name: 'jcode',
      category: 'cli',
      image: '/providers/jcode.png',
      color: '#FF6B35',
      description: 'High-performance Rust-based coding agent harness',
      configType: 'env',
      instructions: [
        `export JCODE_9ROUTER_API_KEY="<your-api-key>"`,
        `Configure [[providers.9router]] with base_url = "${localOrigin}/v1"`,
      ],
    },
    {
      id: 'opendesign',
      name: 'OpenDesign',
      category: 'cli',
      image: '/providers/opendesign.png',
      color: '#7C3AED',
      description: 'OpenDesign — claude.ai/design open-sourced! Agent-native design skills pack',
      configType: 'guide',
      instructions: [
        `/plugin marketplace add manalkaff/opendesign`,
        `/plugin install opendesign@opendesign`,
        `Inherits host agent's model config via 9router-go.`,
      ],
    },
    {
      id: 'pi',
      name: 'Pi',
      category: 'cli',
      image: '/providers/pi.png',
      color: '#111827',
      description: 'pi coding agent — point ~/.pi/agent/models.json at the 9router-go gateway',
      configType: 'settings',
      instructions: [
        `Add a 9router-go provider to ~/.pi/agent/models.json (Windows: %USERPROFILE%\\.pi\\agent\\models.json):`,
        `{"providers":{"9router":{"baseUrl":"${localOrigin}/v1","api":"openai-completions","apiKey":"${snippetApiKey}","models":[{"id":"kr/claude-sonnet-4.5","name":"9router kr/claude-sonnet-4.5","reasoning":true,"contextWindow":200000,"maxTokens":64000}]}}}`,
        noApiKey
          ? `No API key exists yet — open API Keys, create one, then reopen this card. Pasting the line as-is will send "<your-9router-api-key>" upstream and get 401.`
          : `Run 'pi', then /model to pick the model — models.json is re-read without a restart.`,
        `If the model does not show up, set "api" to "openai-responses"; the gateway serves both lanes.`,
        `List every routable id with: curl -s ${localOrigin}/v1/models -H "Authorization: Bearer ${snippetApiKey}"`,
      ],
    },
    {
      id: 'omp',
      name: 'Oh My Pi',
      category: 'cli',
      color: '#7C3AED',
      image: '/providers/omp.png',
      description: 'omp coding agent — register the gateway in ~/.omp/agent/models.yml',
      configType: 'guide',
      instructions: [
        `Add a 9router-go provider to ~/.omp/agent/models.yml (profiles live in ~/.omp/profiles/<name>/agent/):`,
        `providers:\n  9router:\n    baseUrl: ${localOrigin}/v1\n    api: openai-completions\n    authHeader: true\n    apiKey: 9ROUTER_API_KEY\n    models:\n      - id: kr/claude-sonnet-4.5\n        name: 9router kr/claude-sonnet-4.5\n        reasoning: true\n        contextWindow: 200000\n        maxTokens: 64000`,
        noApiKey
          ? `No API key exists yet — open API Keys, create one, then reopen this card; 9ROUTER_API_KEY has to be set to that key before 'omp' can authenticate.`
          : `export 9ROUTER_API_KEY="${snippetApiKey}" before starting 'omp' — the key is read from the environment first, and an unset variable is sent as its literal name.`,
        `Run 'omp', then /model to select the model. 'omp models' lists everything the gateway exposes.`,
        `Use api: openai-responses instead if a model does not stream correctly over Chat Completions.`,
      ],
    },
    {
      id: 'crush',
      name: 'Crush',
      category: 'cli',
      image: '/providers/crush.png',
      color: '#8B5CF6',
      description: 'Crush AI terminal agent — configure ~/.config/crush/crush.json',
      configType: 'guide',
      instructions: [
        `Add 9router-go to your Crush config in ~/.config/crush/crush.json:`,
        `{"providers":{"9router":{"type":"openai-compat","base_url":"${localOrigin}/v1","api_key":"${snippetApiKey}","models":["claude-sonnet-4-6"]}}}`,
        noApiKey
          ? `No API key exists yet — create one in API Keys first, then update "api_key".`
          : `Point your active model to 9router in crush.json or pass --provider 9router on startup.`,
        `List available models: curl -s ${localOrigin}/v1/models -H "Authorization: Bearer ${snippetApiKey}"`,
      ],
    },
    {
      id: 'forge',
      name: 'Forge',
      category: 'cli',
      image: '/providers/forge.png',
      color: '#F97316',
      description: 'Forge AI coding CLI — configure ~/.forge/config.toml',
      configType: 'guide',
      instructions: [
        `Configure 9router-go endpoint under the [openai] section in ~/.forge/config.toml:`,
        `[openai]\nbase_url = "${localOrigin}/v1"\napi_key = "${snippetApiKey}"`,
        noApiKey
          ? `No API key exists yet — create one in API Keys first, then update api_key.`
          : `Run 'forge' to start working with models routed through 9router-go.`,
        `Optionally override model via --model flag or config.toml default_model setting.`,
      ],
    },
    {
      id: 'smelt',
      name: 'Smelt',
      category: 'cli',
      image: '/providers/smelt.svg',
      color: '#E11D48',
      description: 'Smelt terminal coding agent — configure ~/.smelt/config.json',
      configType: 'guide',
      instructions: [
        `Add 9router-go gateway configuration to ~/.smelt/config.json:`,
        `{"baseUrl":"${localOrigin}/v1","apiKey":"${snippetApiKey}","_managedBy":"9router"}`,
        noApiKey
          ? `No API key exists yet — create one in API Keys first, then update "apiKey".`
          : `Launch 'smelt' in your workspace directory to begin.`,
        `Compatible with standard OpenAI completions and Responses endpoints.`,
      ],
    },
    {
      id: 'codewhale',
      name: 'CodeWhale',
      category: 'cli',
      image: '/providers/codewhale.svg',
      color: '#06B6D4',
      description: 'CodeWhale terminal developer suite — configure ~/.codewhale/config.toml',
      configType: 'guide',
      instructions: [
        `Add 9router-go endpoint under [openai] in ~/.codewhale/config.toml:`,
        `[openai]\nbase_url = "${localOrigin}/v1"\napi_key = "${snippetApiKey}"`,
        noApiKey
          ? `No API key exists yet — create one in API Keys first, then update api_key.`
          : `Run 'codewhale' to begin terminal-assisted coding workflows.`,
        `Verify connection with: codewhale check`,
      ],
    },
  ])
  let filteredTools = $derived(
    toolsCatalog.filter((tool) => {
      const matchCategory = activeCategory === 'all' || tool.category === activeCategory
      const matchSearch =
        !searchQuery.trim() ||
        tool.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
        tool.description.toLowerCase().includes(searchQuery.toLowerCase())
      return matchCategory && matchSearch
    })
  )

  let effectiveApiKey = $derived(apiKeys[0]?.key || '')

  const categoryOptions = $derived([
    { value: 'all', label: `All Tools (${toolsCatalog.length})` },
    { value: 'cli', label: 'CLI Agents' },
    { value: 'ide', label: 'IDE & Editors' },
    { value: 'mitm', label: 'MITM Proxies' },
  ])

  function copyText(text: string, id: string) {
    copyToClipboard(text)
    copiedSnippetId = id
    setTimeout(() => {
      if (copiedSnippetId === id) copiedSnippetId = null
    }, 2000)
  }

  function getToolStatus(toolId: string) {
    const s = statuses[toolId]
    if (!s) {
      return { label: 'Guide', cls: 'bg-blue-500/10 text-blue-600 dark:text-blue-400 border-blue-500/20' }
    }
    if (s.installed) {
      if (s.has9Router) {
        return { label: 'Connected', cls: 'bg-success/10 text-success border-success/20' }
      }
      return { label: 'Not configured', cls: 'bg-warning/10 text-warning border-warning/20' }
    }
    return { label: 'Not installed', cls: 'bg-surface-2 text-text-subtle border-border' }
  }
</script>

<div class="flex flex-col gap-6">
  <!-- PAGE HEADER & FILTERS -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
    <div class="space-y-1">
      <div class="flex items-center gap-2">
        <div class="p-2 rounded-lg bg-brand-500/10 text-brand-500">
          <Terminal class="w-5 h-5" />
        </div>
        <div>
          <h1 class="font-headline text-2xl sm:text-3xl font-bold text-text-main tracking-tight flex items-center gap-2">
            CLI & IDE Tools
          </h1>
          <p class="font-body text-xs sm:text-sm text-text-muted">
            Configure Cursor, Claude Code, Cline, and terminal agents to connect to 9router-go
          </p>
        </div>
      </div>
    </div>

    <Button variant="secondary" size="md" class="self-start sm:self-auto" onclick={loadStatuses} disabled={isLoading}>
      <RefreshCw class="w-3.5 h-3.5 {isLoading ? 'animate-spin text-brand-500' : 'text-text-muted'}" />
      <span>Scan Installed Tools</span>
    </Button>
  </div>

  <!-- SEARCH & CATEGORY FILTER TABS -->
  <div class="flex flex-col sm:flex-row items-center justify-between gap-3">
    <!-- Category Tabs -->
    <SegmentedControl
      value={activeCategory}
      options={categoryOptions}
      ariaLabel="Filter tools by category"
      onChange={(v) => (activeCategory = v as typeof activeCategory)}
      class="w-full max-sm:grid max-sm:grid-cols-2 sm:w-auto"
    />

    <!-- Search Input -->
    <Input
      type="text"
      size="sm"
      icon="search"
      bind:value={searchQuery}
      placeholder="Filter tools..."
      ariaLabel="Filter tools"
      class="w-full sm:w-64"
    />
  </div>

  <!-- TOOLS GRID -->
  <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5">
    {#each filteredTools as tool (tool.id)}
      {@const status = getToolStatus(tool.id)}
      <div
        role="button"
        tabindex="0"
        onclick={() => (selectedTool = tool)}
        onkeydown={(e) => e.key === 'Enter' && (selectedTool = tool)}
        class="group p-4 rounded-xl bg-surface border border-border hover:border-brand-500/40 hover:shadow-lg transition cursor-pointer flex flex-col justify-between space-y-3"
      >
        <div class="space-y-2">
          <!-- Top Row: Icon, Name, Status Badge -->
          <div class="flex items-start justify-between gap-2">
            <div class="flex items-center gap-3">
              <div class="size-10 rounded-xl flex items-center justify-center shrink-0 overflow-hidden bg-surface-2 border border-border/50 p-1">
                {#if tool.image}
                  <img
                    src={tool.image}
                    alt=""
                    class="size-8 object-contain rounded-lg"
                    onerror={(e) => {
                      const img = e.currentTarget as HTMLElement
                      img.style.display = 'none'
                      const fallback = img.nextElementSibling as HTMLElement
                      if (fallback) fallback.style.display = 'flex'
                    }}
                    loading="lazy"
                    decoding="async"
                  />
                  <div
                    class="size-8 rounded-lg hidden items-center justify-center font-bold text-white text-xs shadow-sm"
                    style="background-color: {tool.color}"
                  >
                    {tool.name.slice(0, 2).toUpperCase()}
                  </div>
                {:else if tool.icon}
                  <span class="material-symbols-outlined text-[24px]" style="color: {tool.color}">
                    {tool.icon}
                  </span>
                {:else}
                  <div
                    class="size-8 rounded-lg flex items-center justify-center font-bold text-white text-xs shadow-sm"
                    style="background-color: {tool.color}"
                  >
                    {tool.name.slice(0, 2).toUpperCase()}
                  </div>
                {/if}
              </div>
              <div>
                <h3 class="font-bold text-sm text-text-main group-hover:text-brand-500 transition-colors">
                  {tool.name}
                </h3>
                <span class="text-[10px] font-mono text-text-subtle capitalize">
                  {tool.category} tool
                </span>
              </div>
            </div>

            <span class="text-[10px] font-semibold px-2 py-0.5 rounded border shrink-0 {status.cls}">
              {status.label}
            </span>
          </div>

          <p class="text-xs text-text-muted line-clamp-2 leading-relaxed">
            {tool.description}
          </p>
        </div>

        <div class="flex items-center justify-between pt-2 border-t border-border/40 text-xs">
          <Button variant="outline" size="sm" class="!border-brand-500/40 !bg-brand-500/10 !text-brand-600 hover:!bg-brand-500/20 dark:!text-brand-400" onclick={() => (selectedTool = tool)}>
            <span>Configure</span>
            <ExternalLink class="w-3 h-3" />
          </Button>

          <span class="text-[10px] font-mono text-text-subtle">
            {tool.configType === 'env' ? 'Environment' : tool.configType === 'mitm' ? 'Transparent' : 'Settings UI'}
          </span>
        </div>
      </div>
    {/each}
  </div>
</div>

<!-- MODAL: Tool Configuration Detail -->
{#if selectedTool}
  {@const status = getToolStatus(selectedTool.id)}
  <!--
    Exception (documented, not forced): the header carries an icon/image
    badge, a status pill next to the name, and a description line below it.
    Modal.svelte's header only accepts a plain string title + glyph icon, so
    this richer header is kept as the first element of the body instead of
    being squeezed into the title string.
  -->
  <Modal isOpen={!!selectedTool} onClose={() => (selectedTool = null)} size="lg" labelledBy="cli-tool-dialog-title">
    <div class="space-y-5">
      <div class="flex items-start gap-3 -mt-2 mb-2">
        <div class="size-12 rounded-xl flex items-center justify-center shrink-0 overflow-hidden bg-surface-2 border border-border/50 p-1.5">
          {#if selectedTool.image}
            <img
              src={selectedTool.image}
              alt=""
              class="size-9 object-contain rounded-lg"
              onerror={(e) => {
                const img = e.currentTarget as HTMLElement
                img.style.display = 'none'
                const fallback = img.nextElementSibling as HTMLElement
                if (fallback) fallback.style.display = 'flex'
              }}
              loading="lazy"
              decoding="async"
            />
            <div
              class="size-9 rounded-lg hidden items-center justify-center font-bold text-white text-sm shadow-sm"
              style="background-color: {selectedTool.color}"
            >
              {selectedTool.name.slice(0, 2).toUpperCase()}
            </div>
          {:else if selectedTool.icon}
            <span class="material-symbols-outlined text-[28px]" style="color: {selectedTool.color}">
              {selectedTool.icon}
            </span>
          {:else}
            <div
              class="size-9 rounded-lg flex items-center justify-center font-bold text-white text-sm shadow-sm"
              style="background-color: {selectedTool.color}"
            >
              {selectedTool.name.slice(0, 2).toUpperCase()}
            </div>
          {/if}
        </div>
        <div>
          <h3 id="cli-tool-dialog-title" class="text-base font-bold text-text-main flex items-center gap-2">
            <span>{selectedTool.name}</span>
            <span class="text-[10px] font-semibold px-2 py-0.5 rounded border {status.cls}">
              {status.label}
            </span>
          </h3>
          <p class="text-xs text-text-muted">{selectedTool.description}</p>
        </div>
      </div>

      <!-- MITM tools show real proxy status (running, cert, DNS redirect) and an
           Enable/Disable action instead of the generic env/settings panels. -->
      {#if selectedTool.category === 'mitm'}
        <div class="space-y-3">
          {#if mitmLoading}
            <div class="flex items-center gap-2 text-xs text-text-muted">
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>Checking MITM proxy status...</span>
            </div>
          {:else}
            <div class="grid grid-cols-3 gap-2 text-xs">
              <div class="p-2.5 rounded-lg bg-surface-2 border border-border/60 space-y-0.5">
                <span class="text-text-subtle">Proxy</span>
                <div class="font-semibold {mitmStatus.running ? 'text-success' : 'text-text-muted'}">
                  {mitmStatus.running ? 'Running' : 'Stopped'}
                </div>
              </div>
              <div class="p-2.5 rounded-lg bg-surface-2 border border-border/60 space-y-0.5">
                <span class="text-text-subtle">Root CA</span>
                <div class="font-semibold {mitmStatus.certExists ? 'text-success' : 'text-text-muted'}">
                  {mitmStatus.certExists ? 'Installed' : 'Not installed'}
                </div>
              </div>
              <div class="p-2.5 rounded-lg bg-surface-2 border border-border/60 space-y-0.5">
                <span class="text-text-subtle">DNS redirect</span>
                <div class="font-semibold {mitmDomainsActive(selectedTool.id) ? 'text-success' : 'text-text-muted'}">
                  {mitmDomainsActive(selectedTool.id) ? 'Active' : 'Inactive'}
                </div>
              </div>
            </div>

            {#if mitmActionError}
              <div class="p-2.5 rounded-lg bg-error/10 border border-error/30 text-error text-xs">
                {mitmActionError}
              </div>
            {/if}

            <div class="flex items-center gap-2">
              {#if mitmStatus.running}
                <Button variant="outline" size="md" class="!bg-error/10 !border-error/20 !text-error hover:!bg-error/20" onclick={handleMitmDisable} disabled={mitmActionPending}>
                  {mitmActionPending ? 'Disabling...' : 'Disable MITM Proxy'}
                </Button>
              {:else}
                <Button variant="primary" size="md" onclick={handleMitmEnable} disabled={mitmActionPending}>
                  {mitmActionPending ? 'Enabling...' : 'Enable MITM Proxy'}
                </Button>
              {/if}
              <Button variant="secondary" size="md" onclick={loadMitmStatus}>
                <RefreshCw class="w-3.5 h-3.5" />
                <span>Refresh</span>
              </Button>
            </div>

            <p class="text-[11px] text-text-muted">
              Enabling binds port 443 and writes /etc/hosts entries, so it
              requires the gateway process to run as root or with
              CAP_NET_BIND_SERVICE. If Enable fails, the error above names the
              exact command to retry with.
            </p>
          {/if}
        </div>

        {#if selectedTool.instructions}
          <div class="space-y-2">
            <span class="text-xs font-bold text-text-main">How it works</span>
            <div class="space-y-2 text-xs">
              {#each selectedTool.instructions as step, idx}
                <div class="flex items-start gap-2.5 p-2.5 rounded-lg bg-surface-2 border border-border/60">
                  <span class="w-5 h-5 rounded-full bg-brand-500/10 text-brand-500 font-bold flex items-center justify-center text-[10px] shrink-0 mt-0.5">
                    {idx + 1}
                  </span>
                  <span class="text-text-muted leading-relaxed select-text flex-1">
                    {step}
                  </span>
                </div>
              {/each}
            </div>
          </div>
        {/if}
      {:else if selectedTool.id === 'hermes'}
        <HermesToolCard installed={!!statuses.hermes?.installed} {apiKeys} />
      {:else if ADAPTER_SUPPORTED_TOOLS.has(selectedTool.id)}
        <CliToolConfigForm
          toolId={selectedTool.id}
          toolName={selectedTool.name}
          {apiKeys}
          installed={!!statuses[selectedTool.id]?.installed}
          has9Router={!!statuses[selectedTool.id]?.has9Router}
          envVars={selectedTool.envVars}
          instructions={selectedTool.instructions}
          onStatusChange={loadStatuses}
        />
      {:else}
        <!-- Quick Copy Snippet (if env variables available) -->
        {#if selectedTool.envVars}
          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold text-text-main">One-Click Environment Setup</span>
              <Button
                variant="ghost"
                size="sm"
                icon={copiedSnippetId === 'all-env' ? 'check' : 'content_copy'}
                onclick={() => {
                  const lines = Object.entries(selectedTool?.envVars || {})
                    .map(([k, v]) => `export ${k}="${k.includes('KEY') ? snippetApiKey : v}"`)
                    .join('\n')
                  copyText(lines, 'all-env')
                }}
                class="!h-auto !p-0 text-brand-500 hover:!bg-transparent hover:opacity-80"
              >
                {copiedSnippetId === 'all-env' ? 'Copied!' : 'Copy Export Commands'}
              </Button>
            </div>

            <div class="p-3 rounded-xl bg-bg border border-border font-mono text-xs text-text-main space-y-1.5 select-all">
              {#each Object.entries(selectedTool.envVars) as [key, val]}
                <div class="flex items-center justify-between gap-2">
                  <span class="text-text-muted">export {key}="<span class="text-brand-400">{key.includes('KEY') ? snippetApiKey : val}</span>"</span>
                  <IconButton
                    icon={copiedSnippetId === key ? 'check' : 'content_copy'}
                    label="Copy single variable"
                    size="sm"
                    onclick={() => copyText(`export ${key}="${key.includes('KEY') ? snippetApiKey : val}"`, key)}
                  />
                </div>
              {/each}
            </div>
          </div>
        {/if}

        <!-- Step-by-Step Instructions -->
        {#if selectedTool.instructions}
          <div class="space-y-2">
            <span class="text-xs font-bold text-text-main">Setup Instructions</span>
            <div class="space-y-2 text-xs">
              {#each selectedTool.instructions as step, idx}
                <div class="flex items-start gap-2.5 p-2.5 rounded-lg bg-surface-2 border border-border/60">
                  <span class="w-5 h-5 rounded-full bg-brand-500/10 text-brand-500 font-bold flex items-center justify-center text-[10px] shrink-0 mt-0.5">
                    {idx + 1}
                  </span>
                  <span class="text-text-muted leading-relaxed select-text flex-1">
                    {step}
                  </span>
                </div>
              {/each}
            </div>
          </div>
        {/if}
      {/if}
    </div>
    {#snippet footer()}
      <div class="flex items-center gap-1.5 text-xs text-text-subtle font-mono mr-auto">
        <Key class="w-3.5 h-3.5 text-brand-500" />
        <span>Active Token: {noApiKey ? 'none created' : `${effectiveApiKey.slice(0, 10)}••••`}</span>
      </div>
      <Button variant="primary" size="md" onclick={() => (selectedTool = null)}>
        Done
      </Button>
    {/snippet}
  </Modal>
{/if}
