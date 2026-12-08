<script lang="ts">
  // Port of decolua/9router src/shared/components/Input.js
  type Size = 'sm' | 'md' | 'lg'

  let {
    label = '',
    type = 'text',
    placeholder = '',
    value = $bindable(''),
    error = '',
    hint = '',
    icon = '',
    size = 'md',
    disabled = false,
    required = false,
    min = '',
    max = '',
    step = '',
    minlength = '',
    maxlength = '',
    inputmode = undefined,
    list = '',
    class: klass = '',
    inputClass = '',
    /** Bindable reference to the underlying <input>, for a caller that needs
        to call .focus() on it directly (e.g. autofocusing a modal's search
        field). Same pattern as Button.svelte's own `el` prop. */
    el = $bindable(undefined),
    /**
     * Optional field id. Set it and the label points at the input, so clicking the
     * label focuses the field and a screen reader announces the pair; without one
     * the label is decoration.
     */
    id = '',
    /**
     * Accessible name for a field with no visible `label` (e.g. a search box
     * whose placeholder is the only visible text). Matches Select/Combobox's
     * `ariaLabel` prop name, so a caller migrating a sibling control keeps the
     * same prop name across primitives.
     */
    ariaLabel = '',
    /**
     * Forwarded to the native input. A caller that writes the bound value
     * itself needs this to tell its own write from a keystroke: `change` fires
     * only on blur, and comparing values cannot distinguish an operator typing
     * the same string the caller just wrote.
     */
    oninput = undefined,
    /**
     * Forwarded to the native input. For a caller that commits its write on
     * blur rather than on every keystroke (a URL, a numeric setting saved via
     * a PATCH call) — `bind:value` still keeps the field responsive while typing.
     */
    onblur = undefined,
    /** Forwarded to the native input, for a caller that submits on Enter (e.g. a search field). */
    onkeydown = undefined
  }: {
    label?: string
    type?: string
    placeholder?: string
    /**
     * The field's value. A number is legitimate: Svelte binds `<input
     * type="number">` as a number, so declaring only `string` described the seed
     * and not what the field actually holds after a keystroke.
     */
    value?: string | number
    error?: string
    hint?: string
    icon?: string
    /**
     * Matches Button/Select/Combobox's height scale at the same name, so a
     * row mixing Input with those primitives never shows mismatched heights.
     * Default 'md' stays visually closest to this component's pre-existing
     * fixed padding (py-2.5), so every caller that never set this prop keeps
     * its current look.
     */
    size?: Size
    disabled?: boolean
    required?: boolean
    min?: string
    max?: string
    /** Native `step` attribute, for a numeric field with a non-default increment. */
    step?: string
    /** Native `minlength` attribute, for a field whose validity depends on a minimum length (e.g. a new password). */
    minlength?: string
    /** Native `maxlength` attribute, for a field with a maximum character count (e.g. a display name). */
    maxlength?: string
    /** Native `inputmode` attribute, hinting the on-screen keyboard for a text field that holds a number/decimal (e.g. a dollar amount typed as text so it can carry a token-count shorthand like "1M"). */
    inputmode?: 'text' | 'decimal' | 'numeric' | 'tel' | 'email' | 'url' | 'search' | 'none'
    /** Native `list` attribute, wiring the input to a sibling `<datalist>` for suggestions. */
    list?: string
    class?: string
    inputClass?: string
    id?: string
    ariaLabel?: string
    el?: HTMLInputElement
    oninput?: (event: Event) => void
    onblur?: (event: FocusEvent) => void
    onkeydown?: (event: KeyboardEvent) => void
  } = $props()

  // Height/padding/radius/type-size per size name. Horizontal padding and text
  // size follow Select/Combobox's scale (the sibling form primitives an Input
  // most often sits beside); height follows Button's scale exactly, sm included
  // with its deliberate 'h-10 sm:h-7' mobile tap-target widening (see
  // Button.svelte's comment on the same pair of classes) rather than a flat
  // h-7 that would read as a chip under a thumb on a narrow viewport.
  //
  // Text size stays forced to 16px below the `sm:` breakpoint regardless of
  // `size`: a native `<input>` focused below 16px triggers iOS Safari's
  // auto-zoom, which this component already avoided pre-size-prop with its own
  // `text-[16px] sm:text-sm`. Folding that into each size's own class string
  // (instead of appending a separate `text-[16px] sm:text-sm` after `sizes[size]`
  // in the template) avoids two utilities fighting over `text-sm`/`text-xs` at
  // the same specificity with an outcome that depends on Tailwind's generated
  // CSS order, not on class-string order.
  const sizes: Record<Size, string> = {
    sm: 'h-10 sm:h-7 px-2.5 text-[16px] sm:text-xs rounded-[8px]',
    md: 'h-9 px-3 text-[16px] sm:text-sm rounded-[10px]',
    lg: 'h-11 px-4 text-[16px] sm:text-sm rounded-[10px]',
  }
</script>


<div class="flex flex-col gap-1.5 {klass}">
  {#if label}
    <label class="text-sm font-medium text-text-main" for={id || undefined}>
      {label}
      {#if required}<span class="text-red-500 ml-1">*</span>{/if}
    </label>
  {/if}

  <div class="relative">
    {#if icon}
      <div class="absolute inset-y-0 left-0 flex items-center pl-3 pointer-events-none text-text-muted">
        <span class="material-symbols-outlined text-[20px]">{icon}</span>
      </div>
    {/if}
    <input
      id={id || undefined}
      bind:this={el}
      {type}
      {placeholder}
      {disabled}
      {min}
      {max}
      {step}
      minlength={minlength === '' ? undefined : Number(minlength)}
      maxlength={maxlength === '' ? undefined : Number(maxlength)}
      {inputmode}
      {list}
      aria-label={ariaLabel || undefined}
      bind:value
      {oninput}
      {onblur}
      {onkeydown}
      class="w-full {sizes[size]} text-text-main bg-surface-2 border border-transparent placeholder-text-muted/70 focus:outline-none focus:ring-2 focus:ring-brand-500/30 focus:border-brand-500/40 transition-all duration-150 ease-out disabled:opacity-50 disabled:cursor-not-allowed {icon ? 'pl-10' : ''} {error ? 'ring-1 ring-red-500 focus:ring-2 focus:ring-red-500/40 border-red-500/40' : ''} {inputClass}"
    />
  </div>

  {#if error}
    <p class="text-xs text-red-500 flex items-center gap-1">
      <span class="material-symbols-outlined text-[14px]">error</span>
      {error}
    </p>
  {:else if hint}
    <p class="text-xs text-text-muted">{hint}</p>
  {/if}
</div>
