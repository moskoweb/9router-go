<script lang="ts">
  // Extracted from ProviderDetailView.svelte: the "Connect {provider}" modal —
  // Kiro's seven-way method picker, the per-method Kiro forms, the generic
  // device-code / OAuth-popup / manual-callback flow shared by every other
  // provider, and the provider-specific extra fields (autoclaw captcha host,
  // cursor auto-import, gitlab PAT, iflow cookie). The parent still owns every
  // handler (each one talks to the API and refreshes the connection list) and
  // every piece of state that outlives this modal; the two-way bound input
  // values use $bindable so the parent's plain $state variables keep working
  // unchanged.
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import { CODEX_REDIRECT_URI } from '../../lib/oauth-handoff'

  interface Props {
    isOpen: boolean
    onClose: () => void
    providerName: string
    providerId: string
    isClineOAuth: boolean
    isConnecting: boolean
    isPollingDevice: boolean
    oauthError: string | null
    oauthAuthUrl: string
    copiedAuthUrl: boolean
    callbackInput: string
    deviceUserCode: string
    deviceInterval: number
    autoclawCaptchaHost: HTMLElement | null
    autoclawCaptchaBusy: boolean
    specialToken: string
    specialExtra: string
    specialBaseUrl: string
    gitlabBaseUrl: string
    gitlabClientId: string
    gitlabClientSecret: string
    kiroMethod: string | null
    kiroIdcStartUrl: string
    kiroIdcRegion: string
    kiroApiKey: string
    kiroApiKeyRegion: string
    kiroRefreshToken: string
    kiroCliProxyJson: string
    kiroSocialAuthUrl: string
    kiroSocialCallback: string
    dashboardCallback: () => string
    onSetKiroMethod: (method: string | null) => void
    onStartKiroDeviceFlow: (authMethod: 'builder-id' | 'idc') => void
    onStartKiroSocial: (provider: 'google' | 'github') => void
    onSubmitKiroApiKey: () => void
    onStartKiroAutoImport: () => void
    onSubmitKiroImport: () => void
    onSubmitKiroCliProxyImport: () => void
    onSubmitKiroSocialCallback: () => void
    onCursorAutoImportNow: () => void
    onCopyAuthUrl: () => void
    onPollDeviceOnce: () => void
    onSubmitManualCallback: () => void
    onStopOAuthFlow: () => void
  }

  let {
    isOpen,
    onClose,
    providerName,
    providerId,
    isClineOAuth,
    isConnecting,
    isPollingDevice,
    oauthError,
    oauthAuthUrl = $bindable(),
    copiedAuthUrl,
    callbackInput = $bindable(),
    deviceUserCode,
    deviceInterval,
    autoclawCaptchaHost = $bindable(),
    autoclawCaptchaBusy,
    specialToken = $bindable(),
    specialExtra = $bindable(),
    specialBaseUrl = $bindable(),
    gitlabBaseUrl = $bindable(),
    gitlabClientId = $bindable(),
    gitlabClientSecret = $bindable(),
    kiroMethod,
    kiroIdcStartUrl = $bindable(),
    kiroIdcRegion = $bindable(),
    kiroApiKey = $bindable(),
    kiroApiKeyRegion = $bindable(),
    kiroRefreshToken = $bindable(),
    kiroCliProxyJson = $bindable(),
    kiroSocialAuthUrl,
    kiroSocialCallback = $bindable(),
    dashboardCallback,
    onSetKiroMethod,
    onStartKiroDeviceFlow,
    onStartKiroSocial,
    onSubmitKiroApiKey,
    onStartKiroAutoImport,
    onSubmitKiroImport,
    onSubmitKiroCliProxyImport,
    onSubmitKiroSocialCallback,
    onCursorAutoImportNow,
    onCopyAuthUrl,
    onPollDeviceOnce,
    onSubmitManualCallback,
    onStopOAuthFlow
  }: Props = $props()
</script>

<!-- 2. OAuth / Antigravity Connect Modal -->
<Modal {isOpen} {onClose} title={`Connect ${providerName}`} size="lg">
      {#if providerId === 'kiro' && !kiroMethod && !deviceUserCode}
        <p class="text-sm text-text-muted mb-3">Choose your authentication method:</p>
        <!-- Not Button: each option is a two-line card (title + description),
             and Button's fixed single-row height scale (h-7/h-9/h-11) cannot
             fit that without an !important override of the component's own
             size, which the design system forbids (AGENTS.md §6.I.2). Same
             reasoning as TokenSaverView's headroom-engine radio-card group.
             Unlike that group these are one-shot navigation triggers (each
             click opens a different sub-form), not a persistent toggle
             state, so no aria-pressed/role="group" is added here -- plain
             buttons already carry the correct semantics for "pick one to
             proceed". -->
        <div class="space-y-2 mb-4">
          <button type="button" onclick={() => { onSetKiroMethod('builder-id'); onStartKiroDeviceFlow('builder-id') }} disabled={isConnecting} class="w-full p-3 text-left border border-border rounded-lg hover:bg-sidebar transition-colors disabled:opacity-50 cursor-pointer">
            <div class="flex items-start gap-3">
              <span class="material-symbols-outlined text-primary mt-0.5">shield</span>
              <div class="flex-1"><h3 class="font-semibold text-sm mb-0.5">AWS Builder ID</h3><p class="text-xs text-text-muted">Recommended. Free AWS account, device-code flow.</p></div>
            </div>
          </button>
          <button type="button" onclick={() => onSetKiroMethod('idc')} class="w-full p-3 text-left border border-border rounded-lg hover:bg-sidebar transition-colors cursor-pointer">
            <div class="flex items-start gap-3">
              <span class="material-symbols-outlined text-primary mt-0.5">business</span>
              <div class="flex-1"><h3 class="font-semibold text-sm mb-0.5">AWS IAM Identity Center</h3><p class="text-xs text-text-muted">Enterprise with your organization start URL.</p></div>
            </div>
          </button>
          <button type="button" onclick={() => onSetKiroMethod('api-key')} class="w-full p-3 text-left border border-border rounded-lg hover:bg-sidebar transition-colors cursor-pointer">
            <div class="flex items-start gap-3">
              <span class="material-symbols-outlined text-primary mt-0.5">key</span>
              <div class="flex-1"><h3 class="font-semibold text-sm mb-0.5">API Key</h3><p class="text-xs text-text-muted">Long-lived headless Kiro/CodeWhisperer key.</p></div>
            </div>
          </button>
          <button type="button" onclick={() => { onSetKiroMethod('social-google'); onStartKiroSocial('google') }} disabled={isConnecting} class="w-full p-3 text-left border border-border rounded-lg hover:bg-sidebar transition-colors disabled:opacity-50 cursor-pointer">
            <div class="flex items-start gap-3">
              <span class="material-symbols-outlined text-primary mt-0.5">account_circle</span>
              <div class="flex-1"><h3 class="font-semibold text-sm mb-0.5">Google Account</h3><p class="text-xs text-text-muted">Log in with Google, paste callback manually.</p></div>
            </div>
          </button>
          <button type="button" onclick={() => { onSetKiroMethod('social-github'); onStartKiroSocial('github') }} disabled={isConnecting} class="w-full p-3 text-left border border-border rounded-lg hover:bg-sidebar transition-colors disabled:opacity-50 cursor-pointer">
            <div class="flex items-start gap-3">
              <span class="material-symbols-outlined text-primary mt-0.5">code</span>
              <div class="flex-1"><h3 class="font-semibold text-sm mb-0.5">GitHub Account</h3><p class="text-xs text-text-muted">Log in with GitHub, paste callback manually.</p></div>
            </div>
          </button>
          <button type="button" onclick={() => onSetKiroMethod('import')} class="w-full p-3 text-left border border-border rounded-lg hover:bg-sidebar transition-colors cursor-pointer">
            <div class="flex items-start gap-3">
              <span class="material-symbols-outlined text-primary mt-0.5">file_upload</span>
              <div class="flex-1"><h3 class="font-semibold text-sm mb-0.5">Import Token</h3><p class="text-xs text-text-muted">Paste refresh token from Kiro IDE.</p></div>
            </div>
          </button>
          <button type="button" onclick={() => onSetKiroMethod('import-cli-proxy')} class="w-full p-3 text-left border border-border rounded-lg hover:bg-sidebar transition-colors cursor-pointer">
            <div class="flex items-start gap-3">
              <span class="material-symbols-outlined text-primary mt-0.5">data_object</span>
              <div class="flex-1"><h3 class="font-semibold text-sm mb-0.5">Import CLIProxyAPI JSON</h3><p class="text-xs text-text-muted">external_idp auth JSON (Microsoft login).</p></div>
            </div>
          </button>
        </div>
      {/if}
      {#if providerId === 'kiro' && kiroMethod === 'idc' && !deviceUserCode}
        <div class="space-y-3 p-3 border border-border rounded-md bg-sidebar/50 mb-4">
          <div>
            <p class="text-xs font-medium mb-1">IDC Start URL <span class="text-red-500">*</span></p>
            <input bind:value={kiroIdcStartUrl} placeholder="https://your-org.awsapps.com/start" class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono" />
          </div>
          <div>
            <p class="text-xs font-medium mb-1">AWS Region</p>
            <input bind:value={kiroIdcRegion} placeholder="us-east-1" class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono" />
          </div>
          <div class="flex gap-2">
            <Button variant="secondary" size="sm" onclick={() => onSetKiroMethod(null)}>Back</Button>
            <Button variant="primary" size="sm" onclick={() => onStartKiroDeviceFlow('idc')} disabled={isConnecting || !kiroIdcStartUrl.trim()}>{isConnecting ? 'Connecting…' : 'Continue'}</Button>
          </div>
        </div>
      {/if}
      {#if providerId === 'kiro' && kiroMethod === 'api-key'}
        <div class="space-y-3 p-3 border border-border rounded-md bg-sidebar/50 mb-4">
          <input bind:value={kiroApiKey} type="password" placeholder="Kiro / CodeWhisperer API key" class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono" />
          <input bind:value={kiroApiKeyRegion} placeholder="Region (default us-east-1)" class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono" />
          <div class="flex gap-2">
            <Button variant="secondary" size="sm" onclick={() => onSetKiroMethod(null)}>Back</Button>
            <Button variant="primary" size="sm" onclick={onSubmitKiroApiKey} disabled={isConnecting}>{isConnecting ? 'Saving…' : 'Save'}</Button>
          </div>
        </div>
      {/if}
      {#if providerId === 'kiro' && kiroMethod === 'import'}
        <div class="space-y-3 p-3 border border-border rounded-md bg-sidebar/50 mb-4">
          <Button variant="secondary" size="sm" fullWidth onclick={onStartKiroAutoImport} disabled={isConnecting}>{isConnecting ? 'Reading…' : 'Auto-detect from this host'}</Button>
          <input bind:value={kiroRefreshToken} placeholder="Refresh token (aorAAAAAG…)" class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono" />
          <div class="flex gap-2">
            <Button variant="secondary" size="sm" onclick={() => onSetKiroMethod(null)}>Back</Button>
            <Button variant="primary" size="sm" onclick={onSubmitKiroImport} disabled={isConnecting}>{isConnecting ? 'Importing…' : 'Import'}</Button>
          </div>
        </div>
      {/if}
      {#if providerId === 'kiro' && kiroMethod === 'import-cli-proxy'}
        <div class="space-y-3 p-3 border border-border rounded-md bg-sidebar/50 mb-4">
          <textarea bind:value={kiroCliProxyJson} rows={4} placeholder="Paste CLIProxyAPI auth JSON (external_idp)" class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"></textarea>
          <div class="flex gap-2">
            <Button variant="secondary" size="sm" onclick={() => onSetKiroMethod(null)}>Back</Button>
            <Button variant="primary" size="sm" onclick={onSubmitKiroCliProxyImport} disabled={isConnecting}>{isConnecting ? 'Importing…' : 'Import'}</Button>
          </div>
        </div>
      {/if}
      {#if providerId === 'kiro' && (kiroMethod === 'social-google' || kiroMethod === 'social-github')}
        <div class="space-y-3 p-3 border border-border rounded-md bg-sidebar/50 mb-4">
          {#if kiroSocialAuthUrl}
            <p class="text-xs text-text-muted">Open this URL, log in, then paste the callback URL (kiro://…) below:</p>
            <div class="flex gap-2">
              <input readonly value={kiroSocialAuthUrl} class="flex-1 px-2.5 py-1.5 text-xs border border-border rounded-md bg-background text-text-muted select-all font-mono" />
              <Button variant="secondary" size="sm" onclick={() => window.open(kiroSocialAuthUrl, '_blank')}>Open</Button>
            </div>
          {/if}
          <input bind:value={kiroSocialCallback} placeholder="kiro://kiro.kiroAgent/authenticate-success?code=…" class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono" />
          <div class="flex gap-2">
            <Button variant="secondary" size="sm" onclick={() => onSetKiroMethod(null)}>Back</Button>
            <Button variant="primary" size="sm" onclick={onSubmitKiroSocialCallback} disabled={isConnecting}>{isConnecting ? 'Exchanging…' : 'Exchange code'}</Button>
          </div>
        </div>
      {/if}
      {#if providerId !== 'kiro' || kiroMethod || deviceUserCode}
      <div class="flex items-center gap-2 px-3 py-2 border border-border rounded-lg bg-sidebar/50 mb-4">
        <span class="material-symbols-outlined text-base text-primary animate-spin">progress_activity</span>
        <span class="text-sm">
          {providerId === 'freebuff'
            ? 'Waiting for Freebuff authorization… (auto-polling active)'
            : deviceUserCode
              ? `Waiting for device authorization… (auto-check every ${deviceInterval}s)`
              : 'Waiting for popup authorization…'}
        </span>
      </div>

      <div class="flex items-center gap-3 my-3">
        <div class="flex-1 h-px bg-border"></div>
        <span class="text-xs text-text-muted uppercase tracking-wider">
          {providerId === 'freebuff'
            ? 'Authorization link & manual check'
            : isClineOAuth
              ? 'Log in via Cline, then paste the callback'
              : oauthAuthUrl
                ? 'Or paste callback URL manually'
                : 'Manual token import'}
        </span>
        <div class="flex-1 h-px bg-border"></div>
      </div>

      <div class="space-y-4">
        {#if providerId === 'autoclaw'}
          <div
            bind:this={autoclawCaptchaHost}
            class="min-h-[40px]"
            aria-label="AutoClaw security verification"
          ></div>
          {#if autoclawCaptchaBusy}
            <p class="text-xs text-text-muted">Completing security verification…</p>
          {/if}
        {/if}
        {#if providerId === 'cursor'}
          <div class="space-y-2 p-3 border border-border rounded-md bg-sidebar/50">
            <p class="text-xs text-text-muted">Get it from Cursor IDE's <span class="font-mono">state.vscdb</span> (<span class="font-mono">cursorAuth/accessToken</span> + <span class="font-mono">storage.serviceMachineId</span>):</p>
            <input
              bind:value={specialToken}
              placeholder="Access token (cursorAuth/accessToken)"
              class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
            />
            <input
              bind:value={specialExtra}
              placeholder="Machine ID (storage.serviceMachineId)"
              class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
            />
            <Button variant="secondary" size="sm" fullWidth onclick={onCursorAutoImportNow} disabled={isConnecting}>
              {isConnecting ? 'Reading…' : 'Auto-import from Cursor on this host'}
            </Button>
          </div>
        {/if}
        {#if providerId === 'gitlab'}
          <div class="space-y-2 p-3 border border-border rounded-md bg-sidebar/50">
            <p class="text-xs text-text-muted">Or use a Personal Access Token (in addition to the OAuth login above):</p>
            <input
              bind:value={specialToken}
              type="password"
              placeholder="GitLab PAT (scope api, read_user)"
              class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
            />
            <input
              bind:value={specialBaseUrl}
              placeholder="Base URL (default https://gitlab.com)"
              class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
            />
          </div>
        {/if}
        {#if providerId === 'iflow'}
          <div class="space-y-2 p-3 border border-border rounded-md bg-sidebar/50">
            <p class="text-xs text-text-muted">Or use a platform.iflow.cn cookie (in addition to the OAuth login above):</p>
            <input
              bind:value={specialToken}
              placeholder="Cookie (must contain BXAuth=...)"
              class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
            />
          </div>
        {/if}
        {#if deviceUserCode}
          <div class="p-3 border border-border rounded-md bg-sidebar/50 text-center">
            <p class="text-xs text-text-muted mb-1">Enter this code on the login page that opened:</p>
            <p class="text-2xl font-mono font-bold tracking-[0.3em] text-text-main select-all">{deviceUserCode}</p>
          </div>
        {/if}
        {#if oauthAuthUrl}
          <div>
            <p class="text-sm font-medium mb-1">Step 1: Open this URL in your browser</p>
          <div class="flex gap-2">
            <input
              readonly
              value={oauthAuthUrl}
              class="flex-1 px-2.5 py-1.5 text-xs border border-border rounded-md bg-background text-text-muted select-all font-mono"
            />
            <Button variant="secondary" size="sm" icon="open_in_new" onclick={() => window.open(oauthAuthUrl, '_blank')}>
              Open
            </Button>
            <Button variant="secondary" size="sm" icon={copiedAuthUrl ? 'check' : 'content_copy'} onclick={onCopyAuthUrl}>
              {copiedAuthUrl ? 'Copied' : 'Copy'}
            </Button>
          </div>
        </div>
        {/if}

        {#if providerId === 'gitlab'}
          <div class="grid grid-cols-1 gap-2 p-3 border border-border rounded-md bg-sidebar/50 mb-1">
            <p class="text-xs text-text-muted">Self-hosted GitLab / own OAuth app (optional — defaults to gitlab.com without a client):</p>
            <input
              bind:value={gitlabBaseUrl}
              placeholder="Base URL (default https://gitlab.com)"
              class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
            />
            <div class="grid grid-cols-2 gap-2">
              <input
                bind:value={gitlabClientId}
                placeholder="OAuth Client ID"
                class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
              />
              <input
                bind:value={gitlabClientSecret}
                type="password"
                placeholder="OAuth Client Secret"
                class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
              />
            </div>
          </div>
        {/if}
        {#if !deviceUserCode}
        <div>
          <p class="text-sm font-medium mb-1">
            {providerId === 'freebuff'
              ? 'Step 2: Finish in the browser / paste URL / Code / Token'
              : isClineOAuth
                ? 'Step 2: Paste the callback URL here'
                : oauthAuthUrl
                  ? 'Step 2: Paste the callback URL here'
                  : 'Manual token import (no browser login for this provider)'}
          </p>
          <input
            bind:value={callbackInput}
            placeholder={providerId === 'freebuff'
              ? 'https://freebuff.com/onboard?auth_code=... or paste authToken'
              : `${providerId === 'codex' ? CODEX_REDIRECT_URI : dashboardCallback()}?code=...&state=...`}
            class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background focus:outline-none focus:border-primary font-mono"
          />
          <p class="text-xs text-text-muted mt-1">
            {providerId === 'freebuff'
              ? 'If the browser lands on /onboard, finish onboarding in the Freebuff tab, then paste the URL above or click Check & Connect.'
              : isClineOAuth
                ? 'Log in via the Cline tab that opened — the connection completes automatically. If it fails, copy the redirect URL (containing code=...) here and click Connect.'
                : providerId === 'codex' && oauthAuthUrl
                  ? 'If localhost:1455 does not open after sign-in, copy the full URL from that tab into this field and click Connect.'
                : oauthAuthUrl
                  ? 'Complete the login in the browser tab — the connection completes automatically. If it fails, copy the full URL from the browser here.'
                  : 'Paste the access token here, then click Connect.'}
          </p>
        </div>
        {/if}

        {#if oauthError}
          <p class="text-xs text-red-500">{oauthError}</p>
        {/if}

        <div class="flex gap-2 pt-2">
          <Button
            variant="primary"
            size="sm"
            fullWidth
            class="flex-1"
            onclick={() => {
              if (deviceUserCode) {
                onPollDeviceOnce()
              } else {
                onSubmitManualCallback()
              }
            }}
            disabled={isConnecting || isPollingDevice}
          >
            {isConnecting || isPollingDevice ? 'Checking…' : deviceUserCode ? 'Check now' : providerId === 'freebuff' ? 'Check & Connect' : 'Connect'}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            fullWidth
            class="flex-1"
            onclick={onStopOAuthFlow}
          >
            Cancel
          </Button>
        </div>
      </div>
      {/if}
</Modal>
