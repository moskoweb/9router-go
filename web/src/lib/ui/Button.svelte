<script lang="ts">
  // Port of decolua/9router src/shared/components/Button.js
  import type { Snippet } from 'svelte'

  type Variant = 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'danger-soft' | 'success'
  type Size = 'sm' | 'md' | 'lg'

  let {
    variant = 'primary',
    size = 'md',
    type = 'button',
    icon = '',
    iconRight = '',
    disabled = false,
    loading = false,
    fullWidth = false,
    title = '',
    class: klass = '',
    el = $bindable(undefined),
    onclick,
    children
  }: {
    title?: string
    variant?: Variant
    size?: Size
    type?: 'button' | 'submit' | 'reset'
    icon?: string
    iconRight?: string
    disabled?: boolean
    loading?: boolean
    fullWidth?: boolean
    class?: string
    /** Bindable reference to the underlying <button>, for callers that need
        to call .focus() on it directly (e.g. moving focus into a dialog). */
    el?: HTMLButtonElement
    onclick?: (e: MouseEvent) => void
    children?: Snippet
  } = $props()
  const variants: Record<Variant, string> = {
    primary:
      'bg-brand-500 hover:bg-brand-600 text-white shadow-sm disabled:bg-surface-3 disabled:text-text-muted',
    secondary:
      'bg-surface-2 hover:bg-surface-3 text-text-main border border-border disabled:opacity-50',
    outline:
      'border border-border text-text-main hover:bg-surface-2 hover:border-brand-500/40',
    ghost: 'text-text-muted hover:bg-surface-2 hover:text-text-main',
    danger: 'bg-danger hover:bg-danger/80 text-white shadow-sm disabled:bg-surface-3 disabled:text-text-muted',
    // Tinted, not solid — for a destructive action that should not carry the
    // same visual weight as the primary action on the screen (e.g. a row-level
    // delete next to a page-level save). Reverse-engineered from three ad-hoc
    // `variant="outline"` + `!bg-red-500/10 !text-red-600` overrides found in
    // CliToolsView, ProviderDetailView and ModelBatchBar during the UI audit —
    // centralizing it here so new call sites reuse this instead of inventing
    // another `!important` override.
    'danger-soft': 'bg-danger/10 hover:bg-danger/20 text-danger border border-danger/20 disabled:opacity-50',
    success: 'bg-success hover:bg-success/80 text-white shadow-sm disabled:bg-surface-3 disabled:text-text-muted',
  }

  const sizes: Record<Size, string> = {
    // sm sits at 40px on a phone (thumb minimum is 44 with the visual button
    // plus its shadow/rounding budget) and keeps the compact desktop register
    // from sm: up; h-7 read as a chip, not a control, on a 390px viewport.
    sm: 'h-10 sm:h-7 px-3 text-xs rounded-[8px]',
    md: 'h-9 px-4 text-sm rounded-[10px]',
    lg: 'h-11 px-6 text-sm rounded-[10px]',
  }
</script>

<button
  {type}
  {title}
  bind:this={el}
  class="inline-flex items-center justify-center gap-2 font-semibold transition-all duration-150 ease-out cursor-pointer active:scale-[0.97] disabled:opacity-50 disabled:cursor-not-allowed disabled:active:scale-100 {variants[variant]} {sizes[size]} {fullWidth ? 'w-full' : ''} {klass}"
  disabled={disabled || loading}
  {onclick}
>
  {#if loading}
    <span aria-hidden="true" class="material-symbols-outlined animate-spin text-[18px]">progress_activity</span>
  {:else if icon}
    <span aria-hidden={!!children || !!title} class="material-symbols-outlined text-[18px]">{icon}</span>
  {/if}
  {@render children?.()}
  {#if iconRight && !loading}
    <span aria-hidden="true" class="material-symbols-outlined text-[18px]">{iconRight}</span>
  {/if}
</button>
