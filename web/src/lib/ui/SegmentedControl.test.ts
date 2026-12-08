/**
 * SegmentedControl wires value/onChange to bits-ui's RadioGroup rather than
 * reimplementing arrow-key roving tabindex or role="radio" by hand — see the
 * component's header comment for why RadioGroup was chosen over a manual
 * implementation. `bun test` has no DOM, so what is pinned here is the wiring
 * (value binding, onChange forwarding, group semantics delegated to
 * RadioGroup.Root/Item), the way Select.svelte's escape-stack wiring is
 * pinned by `AddCustomModelModal.test.ts` rather than by a DOM test in this
 * file. The live keyboard-navigation contract (arrow moves selection, Enter
 * confirms) is proven in `e2e/cliToolsSegmentedControl.test.ts` with a real
 * Chromium, which is the only thing that can actually dispatch a keystroke
 * and observe focus move.
 */
import { describe, expect, it } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { compile } from 'svelte/compiler'

const SRC = readFileSync(join(import.meta.dirname, 'SegmentedControl.svelte'), 'utf8')

function compiled(): string {
  return compile(SRC, { filename: 'SegmentedControl.svelte', generate: 'client' }).js.code
}

describe('SegmentedControl', () => {
  it('delegates group semantics to bits-ui RadioGroup rather than a hand-rolled roving tabindex', () => {
    expect(SRC).toContain("import { RadioGroup } from 'bits-ui'")
    expect(SRC).toContain('RadioGroup.Root')
    expect(SRC).toContain('RadioGroup.Item')
  })

  it('binds value two-way to RadioGroup.Root', () => {
    expect(compiled()).toContain('get value()')
    expect(compiled()).toContain('set value($$value)')
  })

  it('forwards the new value to onChange when RadioGroup reports a change', () => {
    expect(SRC).toContain('function handleValueChange(next: string): void {')
    expect(SRC).toContain('value = next')
    expect(SRC).toContain('onChange?.(next)')
    expect(compiled()).toContain('onValueChange: handleValueChange')
  })

  it('renders one RadioGroup.Item per option, keyed by value', () => {
    expect(SRC).toContain('{#each options as option (option.value)}')
  })

  it('passes each option disabled flag through to its RadioGroup.Item', () => {
    expect(compiled()).toMatch(/get disabled\(\)\s*\{\s*return \$\.get\(option\)\.disabled;/)
  })

  it('forwards an accessible group name to RadioGroup.Root', () => {
    expect(compiled()).toContain("'aria-label'")
  })
})
