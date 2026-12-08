<script lang="ts">
  import Button from '../../lib/ui/Button.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import { copyToClipboard } from '../../lib/clipboard'
  import { api } from '../../api/client'

  interface Props {
    isOpen?: boolean
    providerId: string
    providerName: string
    onClose: () => void
  }

  let {
    isOpen = false,
    providerId,
    providerName,
    onClose,
  }: Props = $props()

  let keys = $state<Array<{ id: string; name: string; authType: string; key: string }>>([])
  let loading = $state(false)
  let copiedId = $state<string | null>(null)

  $effect(() => {
    if (!isOpen) return
    let cancelled = false
    loading = true
    copiedId = null
    api.exportProviderKeys(providerId)
      .then((res) => {
        if (!cancelled) keys = res?.connections || []
      })
      .catch(() => {
        if (!cancelled) keys = []
      })
      .finally(() => {
        if (!cancelled) loading = false
      })
    return () => {
      cancelled = true
    }
  })

  async function copy(item: { id: string; key: string }) {
    await copyToClipboard(item.key)
    copiedId = item.id
    setTimeout(() => {
      if (copiedId === item.id) copiedId = null
    }, 1500)
  }

  async function copyAll() {
    const text = keys.filter((k) => k.key).map((k) => `${k.name}: ${k.key}`).join('\n')
    await copyToClipboard(text)
    copiedId = '__all__'
    setTimeout(() => {
      if (copiedId === '__all__') copiedId = null
    }, 1500)
  }

  const withKeys = $derived(keys.filter((k) => k.key))
</script>

<Modal {isOpen} {onClose} title={`Export Keys — ${providerName || providerId}`} size="lg">
  <div class="flex flex-col gap-3">
    {#if loading}
      <p class="text-sm text-text-muted">Loading…</p>
    {:else if withKeys.length === 0}
      <p class="text-sm text-text-muted">No keys stored for this provider.</p>
    {:else}
      {#each withKeys as item (item.id)}
        <div class="flex items-center justify-between gap-3 rounded-lg border border-border-subtle bg-surface-2 px-3 py-2">
          <div class="min-w-0 flex-1">
            <p class="truncate text-xs text-text-muted">{item.name}</p>
            <p class="break-all font-mono text-sm text-text-main">{item.key}</p>
          </div>
          <Button
            variant="ghost"
            size="sm"
            icon={copiedId === item.id ? 'check' : 'content_copy'}
            onclick={() => copy(item)}
            title="Copy key"
            class="shrink-0 !p-1.5 {copiedId === item.id ? '!text-green-500' : ''}"
          >
            <span class="sr-only">Copy key</span>
          </Button>
        </div>
      {/each}
    {/if}
  </div>

  {#snippet footer()}
    {#if !loading && withKeys.length > 0}
      <div class="flex w-full items-center justify-between">
        <Button variant="primary" size="sm" icon={copiedId === '__all__' ? 'check' : 'content_copy'} onclick={copyAll}>
          {copiedId === '__all__' ? 'Copied' : 'Copy All'}
        </Button>
        <Button variant="secondary" size="sm" onclick={onClose}>
          Close
        </Button>
      </div>
    {/if}
  {/snippet}
</Modal>
