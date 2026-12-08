<script lang="ts">
  // Extracted from ProviderDetailView.svelte: back button + provider icon,
  // name, website link, connection count, disabled badge and the provider-
  // wide active/inactive toggle. Pure presentational — the parent owns the
  // toggle handler and every derived value.
  import Badge from '../../lib/ui/Badge.svelte'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import { PauseCircle } from 'lucide-svelte'
  import ProviderIcon from './ProviderIcon.svelte'

  interface Props {
    providerId: string
    providerColor: string
    providerName: string
    providerWebsite: string
    providerWebsiteLabel: string
    nodeApiType?: string
    connectionCount: number
    isProviderAllDisabled: boolean
    isProviderActive: boolean
    onBack: () => void
    onToggleProvider: (targetActive: boolean) => void
  }

  let {
    providerId,
    providerColor,
    providerName,
    providerWebsite,
    providerWebsiteLabel,
    nodeApiType,
    connectionCount,
    isProviderAllDisabled,
    isProviderActive,
    onBack,
    onToggleProvider
  }: Props = $props()
</script>

<!-- 0. Header: Back button + Provider Icon & Name -->
<div class="min-w-0">
  <button
    type="button"
    onclick={onBack}
    class="inline-flex items-center gap-1 text-sm text-text-muted hover:text-primary transition-colors mb-4 cursor-pointer"
  >
    <span class="material-symbols-outlined text-lg">arrow_back</span>
    Back to Providers
  </button>

  <div class="flex min-w-0 items-center justify-between gap-3 sm:gap-4">
    <div class="flex min-w-0 items-center gap-3 sm:gap-4">
      <div
        class="flex size-12 shrink-0 items-center justify-center rounded-lg"
        style="background-color: {providerColor}15;"
      >
        <ProviderIcon
          id={providerId}
          apiType={nodeApiType}
          size="lg"
          class="border-transparent bg-transparent"
        />
      </div>

      <div class="min-w-0">
        <div class="flex items-center gap-3 flex-wrap">
          <h1 class="truncate text-2xl font-semibold tracking-tight sm:text-3xl">
            {providerName}
          </h1>
          {#if providerWebsite}
            <a
              href={providerWebsite}
              target="_blank"
              rel="noopener noreferrer"
              class="text-xs text-primary hover:underline inline-flex items-center gap-1"
            >
              <span class="material-symbols-outlined text-sm">open_in_new</span>
              {providerWebsiteLabel}
            </a>
          {/if}
        </div>
        <div class="flex items-center gap-2 flex-wrap">
          <p class="text-text-muted">
            {connectionCount} connection{connectionCount === 1 ? '' : 's'}
          </p>
          {#if isProviderAllDisabled}
            <Badge variant="default" size="sm">
              <span class="flex items-center gap-1">
                <PauseCircle class="w-3 h-3" />
                Disabled
              </span>
            </Badge>
          {/if}
        </div>
      </div>
    </div>

    {#if connectionCount > 0}
      <div class="flex shrink-0 items-center gap-2 self-center ml-auto">
        <Toggle
          size="sm"
          checked={isProviderActive}
          onChange={onToggleProvider}
          title={isProviderActive ? 'Disable all connections for this provider' : 'Enable all connections for this provider'}
        />
      </div>
    {/if}
  </div>
</div>
