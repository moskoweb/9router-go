<script lang="ts">
  // Icon-only button: a square hit area with a centered glyph, no label slot.
  // Replaces the ~280 hand-written `<button><span class="material-symbols-outlined">…</span></button>`
  // instances across `web/src/components/` (close/remove/reorder-up/down/clear
  // triggers) that don't fit Button.svelte's label+icon layout.
  //
  // `label` is deliberately required (not `label?:`) so the type system itself
  // blocks an icon-only button shipping with no accessible name — the same
  // defect `Toggle.svelte`'s optional `label = 'Toggle'` default silently
  // allows for a switch, this primitive refuses to allow at all.
  //
  // Variant set is a subset of Button's: primary/secondary/success have no
  // icon-only use case anywhere in the audited call sites (every real example
  // is a dismiss, a reorder arrow, or a destructive remove), so they are left
  // out rather than carried along unused. Add one back the day a real caller
  // needs it.
  type Variant = 'ghost' | 'outline' | 'danger'
  type Size = 'sm' | 'md'

  let {
    icon,
    label,
    size = 'md',
    variant = 'ghost',
    disabled = false,
    title,
    expanded,
    class: klass = '',
    onclick
  }: {
    icon: string
    label: string
    size?: Size
    variant?: Variant
    disabled?: boolean
    title?: string
    /** Set only for a disclosure chevron; renders `aria-expanded` when defined. */
    expanded?: boolean
    class?: string
    onclick?: (e: MouseEvent) => void
  } = $props()

  // Same tones as Button.svelte's ghost/outline/danger, square instead of
  // padded-for-text.
  const variants: Record<Variant, string> = {
    outline: 'border border-border text-text-main hover:bg-surface-2 hover:border-brand-500/40',
    ghost: 'text-text-muted hover:bg-surface-2 hover:text-text-main',
    danger: 'text-danger hover:bg-danger/10',
  }

  // sm=28px / md=36px, the same control scale Button/Select use (Button's
  // `sm` is a 28px-tall compact register once you drop its h-10 phone floor;
  // md matches Button md's 36px).
  const sizes: Record<Size, string> = {
    sm: 'h-7 w-7 rounded-[8px]',
    md: 'h-9 w-9 rounded-[10px]',
  }

  const iconSizes: Record<Size, string> = {
    sm: 'text-[16px]',
    md: 'text-[18px]',
  }
</script>

<button
  type="button"
  title={title ?? label}
  aria-label={label}
  aria-expanded={expanded}
  {disabled}
  {onclick}
  class="tap-target inline-flex shrink-0 items-center justify-center transition-all duration-150 ease-out cursor-pointer active:scale-[0.97] disabled:opacity-50 disabled:cursor-not-allowed disabled:active:scale-100 {variants[
    variant
  ]} {sizes[size]} {klass}"
>
  <span class="material-symbols-outlined {iconSizes[size]}" aria-hidden="true">{icon}</span>
</button>
