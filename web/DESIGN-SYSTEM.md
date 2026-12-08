# 9router-go Dashboard — UI Primitives Quick Reference

Quick-reference for every component in `web/src/lib/ui/`. This complements
`AGENTS.md` §6 (Frontend Engineering & Svelte 5 Standards) — read §6.C for
design tokens and §6.I for the mandatory-usage rules and before/after
examples. This file does not repeat those; it is a per-component cheat sheet:
when to use it, its props, and the shortest working snippet.

All components use Svelte 5 runes (`$props()`, `$bindable()`, snippets). Import
paths below are relative to `web/src/lib/ui/`; adjust the relative prefix
(`../../lib/ui/...`) from your component's actual location.

---

## Actions

### `Button.svelte`

Use for every clickable action — a primary submit, a secondary action, a
destructive delete, an icon-only ghost trigger. Replaces a hand-written
`<button class="...">`.

**Props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `variant` | `'primary' \| 'secondary' \| 'outline' \| 'ghost' \| 'danger' \| 'danger-soft' \| 'success'` | `'primary'` | Visual tone — `danger-soft` is a tinted destructive action (row-level delete next to a page-level save), not the solid `danger` used for the page's main destructive action. Use it instead of overriding `outline`/`ghost` with `!bg-red-500/10` et al. |
| `size` | `'sm' \| 'md' \| 'lg'` | `'md'` | Encodes height/padding/radius/text size — never override these via `class` |
| `type` | `'button' \| 'submit' \| 'reset'` | `'button'` | |
| `icon` / `iconRight` | `string` | `''` | Material Symbols glyph name, rendered left/right of label |
| `disabled` | `boolean` | `false` | |
| `loading` | `boolean` | `false` | Shows a spinner in place of `icon`, disables the button |
| `fullWidth` | `boolean` | `false` | |
| `title` | `string` | `''` | Native tooltip |
| `class` | `string` | `''` | Extra classes — layout/spacing only, not size |
| `onclick` | `(e: MouseEvent) => void` | — | |
| `children` | `Snippet` | — | Label content |

```svelte
<script lang="ts">
  import Button from '../../lib/ui/Button.svelte'
</script>

<Button variant="primary" size="md" icon="save" onclick={handleSave} loading={isSaving}>
  Save changes
</Button>
```

### `IconButton.svelte`

Use for a square, icon-only trigger — close/dismiss, clear search, reorder
up/down, a row's inline remove action. Replaces a hand-written
`<button><span class="material-symbols-outlined">…</span></button>` with no
label slot. `Button.svelte` is still correct when the control has (or might
get) a text label; reach for `IconButton` only when the design is icon-only.

**Props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `icon` | `string` | — required | Material Symbols glyph name |
| `label` | `string` | — required | `aria-label`; the type is `label: string`, not `label?:`, so a caller cannot compile an icon-only button with no accessible name |
| `size` | `'sm' \| 'md'` | `'md'` | 28px / 36px — same control scale as `Button`/`Select` |
| `variant` | `'ghost' \| 'outline' \| 'danger'` | `'ghost'` | Subset of `Button`'s variants: primary/secondary/success have no icon-only use case in the codebase today |
| `disabled` | `boolean` | `false` | |
| `title` | `string` | — | Native tooltip; defaults to `label` when omitted |
| `class` | `string` | `''` | |
| `onclick` | `(e: MouseEvent) => void` | — | |

```svelte
<script lang="ts">
  import IconButton from '../../lib/ui/IconButton.svelte'
</script>

<IconButton icon="close" label="Clear search" size="sm" onclick={clear} />
```

---

## Overlay

### `Modal.svelte`

Use for any dialog that takes over the screen — forms, detail panels, pickers.
Replaces hand-rolled `fixed inset-0` overlays. Owns Escape handling (topmost
dialog only), overlay-click dismissal, background-scroll lock, and the
keyboard focus and the Close button.

**Props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `isOpen` | `boolean` | `false` | |
| `onClose` | `() => void` | — | |
| `title` | `string` | `''` | |
| `icon` | `string` | `''` | Material Symbols glyph next to the title |
| `size` | `'sm' \| 'md' \| 'lg' \| 'xl' \| 'full'` | `'md'` | Max-width only |
| `closeOnOverlay` | `boolean` | `true` | |
| `labelledBy` | `string` | — | ID of the heading for a dialog with a custom header. The built-in header uses `title` and renders a Close button. |
| `class` | `string` | `''` | |
| `children` | `Snippet` | — | Body content (scrolls independently) |
| `footer` | `Snippet` | — | Right-aligned action row |

```svelte
<script lang="ts">
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'
  let isOpen = $state(false)
</script>

<Modal {isOpen} onClose={() => (isOpen = false)} title="Edit connection" size="md">
  <p class="text-text-muted">Form fields go here.</p>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (isOpen = false)}>Cancel</Button>
    <Button variant="primary" onclick={handleSave}>Save</Button>
  {/snippet}
</Modal>
```

### `ConfirmModal.svelte`

Thin wrapper over `Modal` for a yes/no confirmation (delete, disable, reset).
Use this instead of building a one-off confirm dialog with `Modal` directly.

**Props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `isOpen` | `boolean` | `false` | |
| `onClose` / `onConfirm` | `() => void` | — | |
| `title` | `string` | `'Confirm'` | |
| `message` | `string` | `''` | Plain-text body |
| `confirmText` / `cancelText` | `string` | `'Confirm'` / `'Cancel'` | |
| `variant` | same as `Button.variant` | `'danger'` | Confirm button's tone |
| `loading` | `boolean` | `false` | Disables both buttons, shows spinner on confirm |

```svelte
<script lang="ts">
  import ConfirmModal from '../../lib/ui/ConfirmModal.svelte'
  let confirmOpen = $state(false)
</script>

<ConfirmModal
  isOpen={confirmOpen}
  onClose={() => (confirmOpen = false)}
  onConfirm={handleDelete}
  title="Delete connection"
  message="This cannot be undone."
  confirmText="Delete"
  variant="danger"
/>
```

### `Menu.svelte` + `MenuItem.svelte`

Use for an overflow/actions menu when a row or header has more verbs than fit
as individual buttons. Portalled, viewport-clamped, Escape/Tab/outside-click
dismissal already handled — do not write a second copy of this positioning
logic.

**`Menu` props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `label` | `string` | `'Actions'` | Accessible name; visible label is "Menu" |
| `disabled` | `boolean` | `false` | |
| `align` | `'left' \| 'right'` | `'right'` | Panel alignment against trigger |
| `minWidth` | `string` | `'13rem'` | |
| `triggerIcon` | `string` | `'menu'` | |
| `hideLabel` | `boolean` | `false` | Collapses to icon-only even at desktop width |
| `fullWidth` | `boolean` | `false` | For a card-row layout with no icon-only room |
| `iconOnly` | `boolean` | `false` | Matches a row's other icon buttons (no bg/border) |
| `children` | `Snippet` | — | `MenuItem` entries |

**`MenuItem` props**: `label` (required), `icon`, `checkbox` (renders as
`menuitemcheckbox` for a toggle entry), `note` (right-aligned text, e.g.
`"15s"`), `pressed`, `disabled`, `danger` (destructive tone), `onSelect`.

```svelte
<script lang="ts">
  import Menu from '../../lib/ui/Menu.svelte'
  import MenuItem from '../../lib/ui/MenuItem.svelte'
</script>

<Menu label="Row actions">
  <MenuItem label="Edit" icon="edit" onSelect={handleEdit} />
  <MenuItem label="Delete" icon="delete" danger onSelect={handleDelete} />
</Menu>
```

---

## Structure

### `Card.svelte`

Use for any panel — a settings section, a stat block, a list container.
Replaces hand-written `bg-surface border border-border-subtle rounded-[14px]`.

**Props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `title` / `subtitle` | `string` | — | Optional header text |
| `icon` | `Snippet` | — | Icon beside the header |
| `action` | `Snippet` | — | Right-aligned header control (e.g. a `Button` or `Menu`) |
| `padding` | `'none' \| 'xs' \| 'sm' \| 'md' \| 'lg'` | `'md'` | Never set padding via `class` |
| `hover` | `boolean` | `false` | Adds hover elevation + cursor for a clickable card |
| `elev` | `boolean` | `false` | Elevated shadow instead of the default soft shadow |
| `class` | `string` | `''` | Border/background tone overrides only |
| `children` | `Snippet` | — | Body content |

```svelte
<script lang="ts">
  import Card from '../../lib/ui/Card.svelte'
</script>

<Card title="Usage" subtitle="Last 30 days" padding="md">
  <p class="text-text-main">Body content.</p>
</Card>
```

---

## Status

### `Badge.svelte`

Use for any status pill — "Saved", "Active", a tier label, a count chip.
Replaces hand-written `px-2 py-0.5 rounded-full text-xs ...`.

**Props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `tone` (or `variant`, same meaning) | `'default' \| 'neutral' \| 'primary' \| 'success' \| 'warning' \| 'danger' \| 'error' \| 'info' \| 'outline'` | `'default'` | |
| `size` | `'sm' \| 'md' \| 'lg'` | `'md'` | |
| `dot` | `boolean` | `false` | Leading status dot instead of/with text |
| `children` | `Snippet` | — | Label |

```svelte
<script lang="ts">
  import Badge from '../../lib/ui/Badge.svelte'
</script>

<Badge tone="success" size="sm">Saved</Badge>
<Badge tone="warning" dot>Degraded</Badge>
```

### `DeprecatedBadge.svelte`

Specialized badge for a model the gateway has confirmed is gone/cooling-down
upstream. Renders nothing when the model has no deprecation, so it can be
dropped unconditionally into any model row.

**Props**: `provider` (string, required), `model` (string, required).

```svelte
<script lang="ts">
  import DeprecatedBadge from '../../lib/ui/DeprecatedBadge.svelte'
</script>

<DeprecatedBadge provider="openai" model={modelId} />
```

---

## Form

### `Input.svelte`

Use for any labelled text/number field. Replaces a hand-written
`<input class="...">` plus its own label/error/hint markup.

**Props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `label` | `string` | `''` | Pairs with `id` for accessibility |
| `type` | `string` | `'text'` | Any native input type |
| `placeholder` | `string` | `''` | |
| `value` | `string \| number` (`$bindable`) | `''` | |
| `error` | `string` | `''` | Shows red ring + error text instead of `hint` |
| `hint` | `string` | `''` | Shown when there is no `error` |
| `icon` | `string` | `''` | Leading Material Symbols glyph |
| `disabled` / `required` | `boolean` | `false` | |
| `min` / `max` | `string` | `''` | |
| `id` | `string` | `''` | Set this whenever `label` is set |
| `oninput` | `(e: Event) => void` | — | Use to distinguish a keystroke from a programmatic write |
| `class` / `inputClass` | `string` | `''` | Wrapper vs. native `<input>` overrides |

```svelte
<script lang="ts">
  import Input from '../../lib/ui/Input.svelte'
  let apiKey = $state('')
</script>

<Input id="api-key" label="API Key" bind:value={apiKey} placeholder="sk-..." required />
```

### `Toggle.svelte`

Use for any on/off switch. Replaces a hand-rolled checkbox-styled-as-a-switch.

**Props**: `checked` (boolean), `disabled` (boolean), `label` (string,
accessible name), `title` (string, tooltip), `size` (`'sm' | 'md'`, default
`'md'`), `onChange` / `onchange` (`(value: boolean) => void`).

```svelte
<script lang="ts">
  import Toggle from '../../lib/ui/Toggle.svelte'
  let enabled = $state(false)
</script>

<Toggle checked={enabled} label="Enable streaming" onChange={(v) => (enabled = v)} />
```

### `CountedSelect.svelte`

Not a general-purpose select — a specific filter-pill dropdown where each
option carries a count (e.g. "Active (12)"). Use it only for that shape; for a
plain options list use `Select` below.

**Props**: `value` (string), `options` (`{ value, label, count }[]`),
`ariaLabel`, `align` (`'left' | 'right'`), `minWidth`, `onChange`.

```svelte
<script lang="ts">
  import CountedSelect from '../../lib/ui/CountedSelect.svelte'
  let status = $state('all')
</script>

<CountedSelect
  value={status}
  options={[{ value: 'all', label: 'All', count: 20 }, { value: 'active', label: 'Active', count: 12 }]}
  onChange={(v) => (status = v)}
/>
```

### `Select.svelte` / `Combobox.svelte` — in development

Generic replacement for a native `<select>` (85 sites across 43 files use a
native `<select>` today — see `AGENTS.md` §6.I). These are landing from a
parallel branch (`feat/ui-reform-B-primitives`) on top of `bits-ui` (the
headless primitive layer, not the full shadcn-svelte framework).

As of this writing, **neither file exists yet** in `web/src/lib/ui/`. Before
using either, confirm presence and read the actual API — do not copy a shape
from this document:

```bash
ls web/src/lib/ui/Select.svelte web/src/lib/ui/Combobox.svelte
```

If present, check `.changes/` for the fragment that introduced them for the
real prop list and usage example.

### `SegmentedControl.svelte`

Use for a pill-group filter where exactly one option is selected at a time
(a category tab bar, a view-mode switch). Replaces a hand-rolled row of
`<button>` siblings toggled by one `activeX === '...'` state variable — the
pattern reimplemented from scratch in at least 6 files (`CliToolsView.svelte`'s
category filter is the migrated reference case).

Built on bits-ui's `RadioGroup` (not a hand-rolled roving-tabindex): a
segmented control's keyboard contract — exactly one of N named options, arrow
keys rove between them, Enter/Space selects — is precisely
`role="radiogroup"`/`role="radio"`, and `RadioGroup` already implements that.
No popover/portal is involved, so unlike `Select`/`Combobox` there is nothing
to register on `escapeStack.ts`.

**Props**
| Prop | Type | Default | Notes |
| --- | --- | --- | --- |
| `value` | `string` | — (`$bindable`) | Selected option's `value` |
| `options` | `{ value, label, disabled? }[]` | — | |
| `size` | `'sm' \| 'md'` | `'md'` | |
| `ariaLabel` | `string` | — | Accessible name for the `radiogroup`; always set this |
| `class` | `string` | `''` | |
| `onChange` | `(value: string) => void` | — | |

```svelte
<script lang="ts">
  import SegmentedControl from '../../lib/ui/SegmentedControl.svelte'
  let activeCategory = $state<'all' | 'cli' | 'ide' | 'mitm'>('all')
</script>

<SegmentedControl
  value={activeCategory}
  options={[
    { value: 'all', label: 'All Tools (12)' },
    { value: 'cli', label: 'CLI Agents' },
    { value: 'ide', label: 'IDE & Editors' },
    { value: 'mitm', label: 'MITM Proxies' },
  ]}
  ariaLabel="Filter tools by category"
  onChange={(v) => (activeCategory = v as typeof activeCategory)}
/>
```

---

## Documented exceptions to the brand palette

### Tailscale brand color (indigo)

`EndpointView.svelte`'s Tailscale tab (Tunnel Settings modal) and its related
endpoint-row status line use `indigo-400`/`indigo-500`/`indigo-600` instead of
this app's own `brand-500` (terracotta). This is deliberate, not drift: that
section represents a third-party product's own identity (Tailscale's brand
color is indigo), the same way a "Sign in with Google" button keeps Google's
colors rather than being recolored to match the host app. The Cloudflare tab
in the same modal uses `brand-500` throughout, because Cloudflare has no
competing brand-color convention in this UI.

Where a `Button` needs this override, a plain `class="bg-indigo-600
hover:bg-indigo-700"` (no `!important`) is enough: verified in the built
`dist/assets/*.css`, Tailwind v4 emits `.bg-indigo-600{...}` after
`.bg-brand-500{...}`, so the indigo utility wins the normal same-specificity
cascade tie-break without an escape hatch. Re-verify this with a `grep`
against the build output if Tailwind's utility ordering ever changes; it is
not a guarantee from the spec, just the observed behavior of this build.
Do not extend this to any other section of the dashboard: indigo here is
Tailscale's mark, not a second accent color available to the rest of the app.
