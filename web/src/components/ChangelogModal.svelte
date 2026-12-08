<script lang="ts">
  import { api } from '../api/client'
  import { marked } from 'marked'
  import Modal from '../lib/ui/Modal.svelte'

  let {
    isOpen = false,
    onClose = () => {},
  }: {
    isOpen?: boolean
    onClose?: () => void
  } = $props()

  let html = $state('')
  let loading = $state(false)
  let error = $state('')

  marked.setOptions({ gfm: true, breaks: true })

  async function fetchChangelog() {
    loading = true
    error = ''
    try {
      const md = await api.getChangelog()
      html = await marked.parse(md)
    } catch (err: any) {
      error = err?.message || 'Failed to load change log'
    } finally {
      loading = false
    }
  }

  $effect(() => {
    if (isOpen && !html && !loading) {
      fetchChangelog()
    }
  })

</script>

<!--
  Exception (documented, not forced): the original header also carried a
  "GitHub Releases" link beside the close button. Modal.svelte's header slot
  only accepts title/icon, so that link moves to the top of the body instead.
-->
<Modal {isOpen} {onClose} title="Change Log" icon="history" size="lg">
  <div class="flex justify-end -mt-2 mb-2">
    <a
      href="https://github.com/luqman-v1/9router-go/releases"
      target="_blank"
      rel="noopener noreferrer"
      class="inline-flex items-center gap-1.5 px-3 py-1 rounded-lg text-xs font-medium text-text-muted hover:text-text-main hover:bg-surface-2 border border-border-subtle transition-colors"
    >
      <span class="material-symbols-outlined text-[16px]">open_in_new</span>
      GitHub Releases
    </a>
  </div>

  <div class="custom-scrollbar">
        {#if loading}
          <div class="flex flex-col items-center justify-center py-16 text-text-muted gap-3">
            <span class="material-symbols-outlined animate-spin text-[32px] text-primary">
              progress_activity
            </span>
            <p class="text-sm font-medium">Loading change log...</p>
          </div>
        {:else if error}
          <div class="flex flex-col items-center justify-center py-12 text-center gap-4">
            <div class="w-12 h-12 rounded-full bg-red-500/10 text-red-500 flex items-center justify-center">
              <span class="material-symbols-outlined text-[24px]">error</span>
            </div>
            <div class="max-w-md">
              <p class="text-sm font-semibold text-text-main">Failed to load change log</p>
              <p class="text-xs text-text-muted mt-1">{error}</p>
            </div>
            <div class="flex items-center gap-3">
              <button
                type="button"
                onclick={fetchChangelog}
                class="px-4 py-2 text-xs font-semibold rounded-lg bg-primary hover:bg-primary-hover text-white transition-colors cursor-pointer"
              >
                Retry
              </button>
              <a
                href="https://github.com/luqman-v1/9router-go/blob/main/CHANGELOG.md"
                target="_blank"
                rel="noopener noreferrer"
                class="px-4 py-2 text-xs font-medium rounded-lg border border-border-subtle text-text-main hover:bg-surface-2 transition-colors"
              >
                View on GitHub
              </a>
            </div>
          </div>
        {:else if html}
          <div class="changelog-body text-text-main">
            <!-- eslint-disable-next-line svelte/no-at-html-tags -->
            {@html html}
          </div>
        {/if}
  </div>
  {#snippet footer()}
    <a
      href="https://github.com/luqman-v1/9router-go/blob/main/CHANGELOG.md"
      target="_blank"
      rel="noopener noreferrer"
      class="text-xs text-text-muted hover:text-primary transition-colors flex items-center gap-1 mr-auto"
    >
      <span>View on GitHub</span>
      <span class="material-symbols-outlined text-[14px]">arrow_outward</span>
    </a>
    <button
      type="button"
      onclick={onClose}
      class="px-4 py-1.5 text-xs font-medium rounded-lg bg-surface-2 hover:bg-surface-3 text-text-main transition-colors cursor-pointer border border-border-subtle"
    >
      Close
    </button>
  {/snippet}
</Modal>
