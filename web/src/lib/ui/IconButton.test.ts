/**
 * IconButton is a thin wrapper, so the one contract worth pinning is the one
 * the component exists to force: `label` always reaches `aria-label` (and,
 * absent an explicit `title`, the native tooltip too) — never an icon-only
 * button with no accessible name. `bun test` has no DOM, so the assertion
 * runs against the compiled module, the same way AddCustomModelModal.test.ts
 * and SkillsView.test.ts assert Svelte output without rendering it.
 */
import { describe, expect, it } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { compile } from 'svelte/compiler'

const SRC = readFileSync(join(import.meta.dirname, 'IconButton.svelte'), 'utf8')

function compiled(): string {
  return compile(SRC, { filename: 'IconButton.svelte', generate: 'client' }).js.code
}

describe('IconButton', () => {
  it('requires label in its Props type (not label?:) so a caller cannot omit it', () => {
    expect(SRC).toMatch(/icon: string\s*\n\s*label: string(?!\?)/)
  })

  it('wires label to aria-label unconditionally', () => {
    expect(compiled()).toContain("'aria-label', $$props.label")
  })

  it('falls back to label for the native title when no title is passed', () => {
    expect(compiled()).toContain("'title', $$props.title ?? $$props.label")
  })

  it('only exposes ghost/outline/danger — no icon-only use case for primary/secondary/success today', () => {
    expect(SRC).toContain("type Variant = 'ghost' | 'outline' | 'danger'")
  })

  it('keeps the icon glyph decorative since the accessible name lives on the button', () => {
    expect(compiled()).toContain('aria-hidden="true"')
  })
})
