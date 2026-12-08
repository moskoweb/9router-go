<script lang="ts">
  // Extracted from ProviderDetailView.svelte: the "Compatible Node details"
  // card shown for a custom OpenAI/Anthropic-compatible node — endpoint line
  // + Add API Key / Export / Share / Edit / Delete buttons + capacity status
  // line. Pure presentational — the parent owns every handler and the node
  // object itself.
  import Card from '../../lib/ui/Card.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Badge from '../../lib/ui/Badge.svelte'
  import { nodeLimitsDraftOf, nodeLimitsSummary, nodeLimitsUsageSummary } from '../../lib/node-limits'
  import type { ProviderNode } from '../../api/client'

  interface Props {
    selectedNode: ProviderNode
    isAnthropicCompatibleNode: boolean
    isResponsesNode: boolean
    onAddApiKey: () => void
    onExportKeys: () => void
    onShare: () => void
    onEdit: () => void
    onDelete: (nodeId: string) => void
  }

  let {
    selectedNode,
    isAnthropicCompatibleNode,
    isResponsesNode,
    onAddApiKey,
    onExportKeys,
    onShare,
    onEdit,
    onDelete
  }: Props = $props()
</script>

<!-- 2. Compatible Node details (if custom node) — upstream parity: endpoint line + Add API Key / Edit / Delete -->
<!-- Card's header row is a single title+action line; this panel's header is
       a title+URL block on the left against a five-button cluster on the
       right, so it is kept as plain content inside Card rather than forced
       into the title/action snippet shape. -->
<Card>
  <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
    <div class="min-w-0">
      <h2 class="text-lg font-semibold">
        {isAnthropicCompatibleNode ? 'Anthropic Compatible Details' : 'OpenAI Compatible Details'}
      </h2>
      <p class="break-all text-sm text-text-muted">
        {isAnthropicCompatibleNode
          ? `Messages API · ${(selectedNode.baseUrl || '').replace(/\/$/, '')}/messages`
          : `${isResponsesNode ? 'Responses API' : 'Chat Completions'} · ${(selectedNode.baseUrl || '').replace(/\/$/, '')}/${isResponsesNode ? 'responses' : 'chat/completions'}`}
      </p>
    </div>
    <div class="grid grid-cols-1 gap-2 sm:flex sm:items-center">
      <Button variant="primary" size="sm" icon="add" onclick={onAddApiKey} class="w-full sm:w-auto">
        Add API Key
      </Button>
      <Button variant="secondary" size="sm" icon="download" onclick={onExportKeys} class="w-full sm:w-auto">
        Export Keys
      </Button>
      <Button variant="secondary" size="sm" icon="link" onclick={onShare} class="w-full sm:w-auto">
        Share
      </Button>
      <Button variant="secondary" size="sm" icon="edit" onclick={onEdit} class="w-full sm:w-auto">
        Edit
      </Button>
      <Button variant="danger" size="sm" icon="delete" onclick={() => onDelete(selectedNode.id)} class="w-full sm:w-auto">
        Delete
      </Button>
    </div>
  </div>
  <!-- Status only: the policy is edited in the node's dialog (the same fields as
       Name and Base URL there), so this line answers "what is this node allowed"
       without turning the page into a form. -->
  <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-text-muted">
    <span class="font-medium text-text-main">Capacity</span>
    <span class="font-mono">{nodeLimitsSummary(nodeLimitsDraftOf(selectedNode.limits ?? null))}</span>
    {#if selectedNode.limits}
      <span class="text-text-subtle">·</span>
      <span class="font-mono">{nodeLimitsUsageSummary(selectedNode.limits)}</span>
      {#if selectedNode.limits.expired}
        <Badge tone="error">Contract ended</Badge>
      {:else if selectedNode.limits.tokenQuota > 0 && selectedNode.limits.usedTokens >= selectedNode.limits.tokenQuota}
        <Badge tone="error">Quota spent</Badge>
      {/if}
    {/if}
  </div>
</Card>
