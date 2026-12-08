<script lang="ts">
  // Translator Workbench: a developer/debug tool for hand-inspecting and
  // hand-editing the intermediate files one request/response translation
  // produces (client body -> OpenAI intermediate -> provider target body ->
  // provider reply -> OpenAI reply -> client reply). Backend:
  // internal/handlers/media/translator_workbench.go.
  //
  // This screen never affects real client/gateway traffic by itself: the
  // eight files it reads and writes live under DATA_DIR/translator, a
  // sandbox the normal chat path never touches. The only way this screen
  // reaches a real provider is the explicit Send action below, which is
  // gated behind ConfirmModal.
  //
  // No Monaco (or any other code-editor) wrapper exists anywhere in this
  // dashboard today (web/src/lib/ and web/src/components/ were searched; see
  // .changes/fase10-frontend-translator.md) and `bun` was unavailable in this
  // environment to add and vendor one. Plain <textarea> editors are used
  // instead — monospaced, no-wrap, spellcheck off, which is an honest (if
  // less convenient) way to edit JSON/text by hand.
  import { AlertTriangle, Loader2, RefreshCw, Save, Send } from 'lucide-svelte'
  import Card from '../lib/ui/Card.svelte'
  import Button from '../lib/ui/Button.svelte'
  import Badge from '../lib/ui/Badge.svelte'
  import ConfirmModal from '../lib/ui/ConfirmModal.svelte'
  import Select from '../lib/ui/Select.svelte'
  import { api, ApiError } from '../api/client'
  import { TRANSLATOR_WORKBENCH_FILES, type TranslatorWorkbenchFile } from '../api/endpoints/translator'
  import { notifications } from '../lib/notifications'

  // Per-file state. `loaded` distinguishes "never saved" (404, blank editor,
  // normal) from "not yet attempted" (nothing requested this session), so the
  // UI never has to guess which one it is looking at.
  interface PanelState {
    content: string
    loaded: boolean
    loading: boolean
    saving: boolean
    error: string
  }

  function emptyPanel(): PanelState {
    return { content: '', loaded: false, loading: false, saving: false, error: '' }
  }

  let panels = $state<Record<TranslatorWorkbenchFile, PanelState>>(
    Object.fromEntries(TRANSLATOR_WORKBENCH_FILES.map((f) => [f, emptyPanel()])) as Record<
      TranslatorWorkbenchFile,
      PanelState
    >
  )

  let activeFile = $state<TranslatorWorkbenchFile>(TRANSLATOR_WORKBENCH_FILES[0])
  let loadingAll = $state(false)
  let translating = $state(false)
  let translateStep = $state<1 | 2 | 3>(2)

  // Step 1 result (provider/model/format detection) feeds step 3, which needs
  // provider + model embedded in the OpenAI body it converts.
  let detected = $state<{ provider: string; model: string; sourceFormat: string; targetFormat: string } | null>(
    null
  )

  // Send flow: nothing dispatches until the operator explicitly confirms in
  // the modal below, and the button disables itself the instant a send is in
  // flight so a double-click (or an impatient second click) cannot fire twice.
  let sendModalOpen = $state(false)
  let sending = $state(false)
  let sendError = $state('')

  function fileLabel(name: TranslatorWorkbenchFile): string {
    return name
  }

  function errMessage(err: unknown, fallback: string): string {
    if (err instanceof ApiError && err.status === 404) return ''
    if (err instanceof Error) return err.message
    return fallback
  }

  async function loadOne(file: TranslatorWorkbenchFile) {
    panels[file] = { ...panels[file], loading: true, error: '' }
    try {
      const res = await api.loadTranslatorFile(file)
      panels[file] = { content: res.content ?? '', loaded: true, loading: false, saving: false, error: '' }
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) {
        // Normal state: this file was never saved yet. Blank editor, no error.
        panels[file] = { content: '', loaded: true, loading: false, saving: false, error: '' }
        return
      }
      panels[file] = {
        ...panels[file],
        loading: false,
        error: errMessage(err, `Failed to load ${file}`),
      }
    }
  }

  async function loadAll() {
    loadingAll = true
    await Promise.all(TRANSLATOR_WORKBENCH_FILES.map((f) => loadOne(f)))
    loadingAll = false
  }

  async function saveOne(file: TranslatorWorkbenchFile) {
    panels[file] = { ...panels[file], saving: true, error: '' }
    try {
      await api.saveTranslatorFile(file, panels[file].content)
      panels[file] = { ...panels[file], saving: false, loaded: true }
      notifications.success(`Saved ${file}`)
    } catch (err) {
      panels[file] = { ...panels[file], saving: false, error: errMessage(err, `Failed to save ${file}`) }
      notifications.error(`Failed to save ${file}: ${errMessage(err, 'unknown error')}`)
    }
  }

  function parsePanelJSON(file: TranslatorWorkbenchFile): Record<string, unknown> | null {
    const raw = panels[file].content.trim()
    if (!raw) {
      notifications.error(`${file} is empty — load or write a JSON body first`)
      return null
    }
    try {
      return JSON.parse(raw)
    } catch (err) {
      notifications.error(`${file} is not valid JSON: ${err instanceof Error ? err.message : err}`)
      return null
    }
  }

  // Translate drives the backend's three-step pipeline and writes its output
  // straight into the matching panel, so the operator sees the result without
  // a manual reload. Step 2 writes 3_req_openai.json; step 3 writes
  // 4_req_target.json, which is also the file the task calls out as "the
  // translate output".
  async function runTranslate() {
    translating = true
    try {
      if (translateStep === 1) {
        const body = parsePanelJSON('1_req_client.json')
        if (!body) return
        const res = await api.translateDetect(body)
        detected = res.result
        notifications.success(
          `Detected provider=${res.result.provider} model=${res.result.model} ` +
            `${res.result.sourceFormat} -> ${res.result.targetFormat}`
        )
      } else if (translateStep === 2) {
        const body = parsePanelJSON('1_req_client.json')
        if (!body) return
        const res = await api.translateToOpenAI(body)
        panels['3_req_openai.json'] = {
          content: JSON.stringify(res.result.body, null, 2),
          loaded: true,
          loading: false,
          saving: false,
          error: '',
        }
        activeFile = '3_req_openai.json'
        notifications.success('Translated to the OpenAI intermediate shape (3_req_openai.json)')
      } else {
        const body = parsePanelJSON('3_req_openai.json')
        if (!body) return
        if (!detected?.provider || !detected?.model) {
          notifications.error('Run step 1 (Detect) first so provider/model are known')
          return
        }
        const res = await api.translateToTarget({ ...body, provider: detected.provider, model: detected.model })
        panels['4_req_target.json'] = {
          content: JSON.stringify(res.result.body, null, 2),
          loaded: true,
          loading: false,
          saving: false,
          error: '',
        }
        activeFile = '4_req_target.json'
        notifications.success(`Translated to the target shape for ${detected.provider} (4_req_target.json)`)
      }
    } catch (err) {
      notifications.error(`Translate failed: ${errMessage(err, 'unknown error')}`)
    } finally {
      translating = false
    }
  }

  function openSendConfirm() {
    sendError = ''
    if (!detected?.provider || !detected?.model) {
      notifications.error('Run step 1 (Detect) first so provider/model are known')
      return
    }
    const body = parsePanelJSON('4_req_target.json')
    if (!body) return
    sendModalOpen = true
  }

  async function confirmSend() {
    if (sending) return // never allow a double-fire while one request is in flight
    if (!detected?.provider || !detected?.model) {
      sendModalOpen = false
      return
    }
    const body = parsePanelJSON('4_req_target.json')
    if (!body) {
      sendModalOpen = false
      return
    }
    sending = true
    sendError = ''
    try {
      const res = await api.sendTranslatorWorkbench({
        provider: detected.provider,
        model: detected.model,
        body,
        confirm: true,
      })
      const text = await res.text()
      if (!res.ok) {
        let message = `HTTP ${res.status}`
        try {
          const parsed = JSON.parse(text)
          message = parsed?.error || message
        } catch {
          if (text.trim()) message = text
        }
        sendError = message
        notifications.error(`Send failed: ${message}`)
        return
      }
      panels['5_res_provider.txt'] = {
        content: text,
        loaded: true,
        loading: false,
        saving: false,
        error: '',
      }
      activeFile = '5_res_provider.txt'
      notifications.success('Request sent — provider reply saved to 5_res_provider.txt')
      sendModalOpen = false
    } catch (err) {
      sendError = err instanceof Error ? err.message : 'Send failed'
      notifications.error(`Send failed: ${sendError}`)
    } finally {
      sending = false
    }
  }

  const activePanel = $derived(panels[activeFile])
</script>

<div class="flex flex-col gap-4">
  <!-- Fixed warning banner: this is a debug tool, not a feature client traffic
       passes through. -->
  <div
    class="flex items-start gap-2 rounded-[10px] border border-warning/30 bg-warning/10 p-3 text-xs text-warning"
  >
    <AlertTriangle class="mt-0.5 h-4 w-4 shrink-0" />
    <p>
      Developer debug tool. Editing these files never affects real client/gateway traffic — they are
      only read when you press <strong>Translate</strong> or <strong>Send</strong> on this page.
      <strong>Send dispatches a real request to a configured provider connection and spends that
        account's real quota.</strong>
      It always asks for explicit confirmation first.
    </p>
  </div>

  <Card padding="sm" class="flex flex-wrap items-center gap-2">
    <Button size="sm" variant="secondary" icon="refresh" onclick={loadAll} loading={loadingAll}>
      Load All
    </Button>

    <div class="mx-2 h-6 w-px bg-border-subtle"></div>

    <span class="text-xs text-text-muted">Translate:</span>
    <Select
      value={String(translateStep)}
      ariaLabel="Translate step"
      size="sm"
      options={[
        { value: '1', label: 'Step 1 — Detect provider/model' },
        { value: '2', label: 'Step 2 — Client → OpenAI intermediate' },
        { value: '3', label: 'Step 3 — OpenAI intermediate → target' },
      ]}
      onChange={(v) => (translateStep = Number(v) as 1 | 2 | 3)}
    />
    <Button size="sm" variant="secondary" onclick={runTranslate} loading={translating}>
      <RefreshCw class="h-3.5 w-3.5" />
      Translate
    </Button>

    {#if detected}
      <Badge tone="primary">{detected.provider} / {detected.model}</Badge>
      <Badge tone="outline">{detected.sourceFormat} → {detected.targetFormat}</Badge>
    {/if}

    <div class="ml-auto flex items-center gap-2">
      <Button size="sm" variant="danger" onclick={openSendConfirm} disabled={sending}>
        <Send class="h-3.5 w-3.5" />
        Send
      </Button>
    </div>
  </Card>

  <Card padding="none" class="flex flex-col">
    <!-- File tabs -->
    <div class="flex flex-wrap gap-1 border-b border-border-subtle px-2 pt-2" role="tablist" aria-label="Workbench files">
      {#each TRANSLATOR_WORKBENCH_FILES as file (file)}
        {@const panel = panels[file]}
        <button
          type="button"
          role="tab"
          aria-selected={activeFile === file}
          onclick={() => (activeFile = file)}
          class="flex items-center gap-1.5 rounded-t-lg border-b-2 px-3 py-2 text-xs font-mono transition cursor-pointer {activeFile ===
          file
            ? 'border-brand-500 text-brand-500'
            : 'border-transparent text-text-muted hover:text-text-main'}"
        >
          {fileLabel(file)}
          {#if panel.loading}
            <Loader2 class="h-3 w-3 animate-spin" />
          {:else if panel.error}
            <span class="h-1.5 w-1.5 rounded-full bg-red-500"></span>
          {:else if panel.loaded && panel.content}
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
          {/if}
        </button>
      {/each}
    </div>

    <!-- Active editor -->
    <div class="flex flex-col gap-2 p-4">
      <div class="flex items-center justify-between">
        <span class="text-xs text-text-muted">
          {#if !activePanel.loaded}
            Not loaded yet — press Load All, or this file was never saved.
          {:else if !activePanel.content}
            Empty — never saved.
          {:else}
            Loaded.
          {/if}
        </span>
        <div class="flex items-center gap-2">
          <Button size="sm" variant="ghost" onclick={() => loadOne(activeFile)} loading={activePanel.loading}>
            <RefreshCw class="h-3.5 w-3.5" />
            Reload
          </Button>
          <Button size="sm" variant="secondary" onclick={() => saveOne(activeFile)} loading={activePanel.saving}>
            <Save class="h-3.5 w-3.5" />
            Save
          </Button>
        </div>
      </div>

      {#if activePanel.error}
        <p role="alert" class="text-xs text-red-500">{activePanel.error}</p>
      {/if}

      <label for="translator-workbench-editor" class="sr-only">{activeFile} content</label>
      <textarea
        id="translator-workbench-editor"
        bind:value={panels[activeFile].content}
        spellcheck="false"
        rows="20"
        class="w-full flex-1 rounded-[10px] border border-transparent bg-surface-2 p-3 font-mono text-xs text-text-main focus:outline-none focus:ring-2 focus:ring-brand-500/30 focus:border-brand-500/40"
        placeholder="(empty — this file has never been saved)"
      ></textarea>
    </div>
  </Card>
</div>

<ConfirmModal
  isOpen={sendModalOpen}
  onClose={() => {
    if (!sending) sendModalOpen = false
  }}
  onConfirm={confirmSend}
  title="Send a real request?"
  message={`This sends a REAL request to the configured ${detected?.provider ?? ''} connection using the body in 4_req_target.json, and will spend that connected account's real quota. This is not a simulation. Continue?`}
  confirmText="Yes, send it"
  cancelText="Cancel"
  variant="danger"
  loading={sending}
/>
{#if sendError}
  <p role="alert" class="mt-2 text-xs text-red-500">{sendError}</p>
{/if}
