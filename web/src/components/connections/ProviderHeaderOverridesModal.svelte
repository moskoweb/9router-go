<script lang="ts">
  // Per-provider outbound header overrides (issue #101 part 4, upstream
  // decolua/9router v0.5.95 b3cf3fde). Upstream calls this CustomConfigCard.
  import Button from '../../lib/ui/Button.svelte'
  import Input from '../../lib/ui/Input.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import IconButton from '../../lib/ui/IconButton.svelte'
  import { api } from '../../api/client'
  import type { ProviderOverridesResponse } from '../../api/client'
  import { headerNameError, headerValueError } from './headerOverrideValidation'

  interface Props {
    isOpen: boolean
    providerId: string
    onClose: () => void
  }

  let { isOpen, providerId, onClose }: Props = $props()

  interface HeaderRow {
    key: string
    value: string
  }

  const MAX_HEADERS = 20

  let builtin = $state<Record<string, string>>({})
  let blocked = $state<string[]>([])
  let rows = $state<HeaderRow[]>([])
  let loading = $state(false)
  let saving = $state(false)
  let error = $state('')
  let saved = $state(false)

  let blockedSet = $derived(new Set(blocked.map((b) => b.toLowerCase())))
  let hasRows = $derived(rows.some((r) => r.key.trim() !== ''))

  // A blank name is a row being typed, not a header. A blank value is not: the
  // server drops those, so sending them would show an override in the UI that
  // never reaches a request.
  let payload = $derived.by(() => {
    const out: Record<string, string> = {}
    for (const row of rows) {
      const key = row.key.trim()
      const value = row.value.trim()
      if (!key || !value) continue
      out[key] = value
    }
    return out
  })

  let tooMany = $derived(Object.keys(payload).length > MAX_HEADERS)

  // The same rules the server enforces, so the operator finds out in the field
  // rather than in a 400: the RFC 7230 token grammar for a name, and the
  // "no bytes net/http would refuse" rule for a value. Authorization/Cookie/
  // Host and the framing headers are excluded by the server too — this only
  // stops the wasted round trip.
  function rowError(row: HeaderRow): string {
    const key = row.key.trim()
    if (!key) return ''
    const nameError = headerNameError(key)
    if (nameError) return nameError
    if (blockedSet.has(key.toLowerCase())) return 'The gateway owns this header.'
    return headerValueError(row.value)
  }

  let anyRowError = $derived(rows.some((r) => rowError(r) !== ''))

  $effect(() => {
    if (!isOpen) return
    void load()
  })

  async function load() {
    loading = true
    error = ''
    saved = false
    try {
      const data: ProviderOverridesResponse = await api.getProviderOverrides(providerId)
      builtin = data.builtinHeaders ?? {}
      blocked = data.blockedHeaders ?? []
      rows = Object.entries(data.headers ?? {}).map(([key, value]) => ({ key, value }))
      if (rows.length === 0) rows = [{ key: '', value: '' }]
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
      rows = [{ key: '', value: '' }]
    } finally {
      loading = false
    }
  }

  function addRow() {
    rows = [...rows, { key: '', value: '' }]
  }

  function removeRow(index: number) {
    const next = rows.filter((_, i) => i !== index)
    rows = next.length > 0 ? next : [{ key: '', value: '' }]
  }

  async function save() {
    if (saving || tooMany || anyRowError) return
    saving = true
    error = ''
    saved = false
    try {
      await api.saveProviderOverrides(providerId, payload)
      const next = Object.entries(payload)
      rows = next.length > 0 ? next.map(([key, value]) => ({ key, value })) : [{ key: '', value: '' }]
      saved = true
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      saving = false
    }
  }

</script>

<Modal {isOpen} {onClose} title="Custom headers" size="lg">
  <p class="-mt-2 mb-4 text-xs text-text-muted">
    Added to every request this provider receives. An override replaces what the gateway
    sends.
  </p>

      {#if loading}
        <p class="py-6 text-center text-sm text-text-muted">Loading…</p>
      {:else}
        {#if Object.keys(builtin).length > 0}
          <details class="mb-4 rounded-lg border border-border-subtle bg-surface-2 px-3 py-2">
            <summary class="cursor-pointer text-xs font-medium text-text-muted">
              Sent by default ({Object.keys(builtin).length})
            </summary>
            <dl class="mt-2 space-y-1">
              {#each Object.entries(builtin) as [name, value] (name)}
                <div class="flex flex-wrap gap-x-2 text-[11px]">
                  <dt class="font-mono text-text-main">{name}</dt>
                  <dd class="truncate font-mono text-text-muted">{value}</dd>
                </div>
              {/each}
            </dl>
          </details>
        {/if}

        <div class="space-y-2">
          {#each rows as row, index (index)}
            <div class="flex flex-col gap-1">
              <div class="flex flex-wrap items-center gap-2">
                <Input
                  type="text"
                  size="sm"
                  placeholder="Header name"
                  ariaLabel={`Header name ${index + 1}`}
                  value={row.key}
                  oninput={(e) => {
                    const value = (e.target as HTMLInputElement).value
                    rows = rows.map((r, i) => (i === index ? { ...r, key: value } : r))
                  }}
                  class="min-w-0 flex-1"
                  inputClass="font-mono"
                />
                <Input
                  type="text"
                  size="sm"
                  placeholder="Value"
                  ariaLabel={`Header value ${index + 1}`}
                  value={row.value}
                  oninput={(e) => {
                    const value = (e.target as HTMLInputElement).value
                    rows = rows.map((r, i) => (i === index ? { ...r, value } : r))
                  }}
                  class="min-w-0 flex-[2]"
                  inputClass="font-mono"
                />
                <IconButton
                  icon="delete"
                  label={`Remove header ${index + 1}`}
                  size="sm"
                  onclick={() => removeRow(index)}
                  class="shrink-0"
                />
              </div>
              {#if rowError(row)}
                <p class="text-[11px] text-red-600 dark:text-red-400">{rowError(row)}</p>
              {/if}
            </div>
          {/each}
        </div>

        <div class="mt-3 flex items-center justify-between">
          <Button variant="ghost" size="sm" icon="add" onclick={addRow} disabled={rows.length >= MAX_HEADERS}>
            Add header
          </Button>
          <span class="text-[11px] text-text-muted">{Object.keys(payload).length} / {MAX_HEADERS}</span>
        </div>

        {#if tooMany}
          <p class="mt-2 text-[11px] text-red-600 dark:text-red-400">At most {MAX_HEADERS} headers.</p>
        {/if}
        {#if error}
          <p class="mt-2 text-[11px] text-red-600 dark:text-red-400" role="alert">{error}</p>
        {/if}
        {#if saved && !error}
          <p class="mt-2 text-[11px] text-text-muted" role="status">Saved.</p>
        {/if}
      {/if}

  {#snippet footer()}
    <Button variant="ghost" size="sm" onclick={onClose}>
      Close
    </Button>
    <Button variant="primary" size="sm" onclick={save} disabled={saving || loading || tooMany || anyRowError || (!hasRows && saved)} loading={saving}>
      {saving ? 'Saving…' : 'Save headers'}
    </Button>
  {/snippet}
</Modal>
