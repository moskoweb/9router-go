/**
 * ui-reform-H: the CLI Tools category filter ("All Tools / CLI Agents / IDE &
 * Editors / MITM Proxies") moved from 4 hand-written `<button>` siblings with
 * no group semantics to `lib/ui/SegmentedControl.svelte`, a thin wrapper over
 * bits-ui's `RadioGroup`. Only a live browser can prove the keyboard contract
 * RadioGroup is supposed to own — arrow-key roving tabindex between options
 * and Enter/Space to commit a selection — because `bun test` has no DOM and
 * cannot dispatch a real keystroke or observe focus move between elements.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20501
const SLOW = 30_000

let app: Dashboard
let page: Page

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
  await page.goto(`${app.baseURL}/dashboard/cli-tools`)
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('CLI Tools category filter (SegmentedControl)', () => {
  test('renders as one radiogroup of four radios, not four unrelated buttons', async () => {
    const group = page.getByRole('radiogroup', { name: 'Filter tools by category' })
    await group.waitFor({ timeout: SLOW })
    expect(await group.getByRole('radio').count()).toBe(4)
  })

  test('arrow-key roving tabindex moves the selection, Enter is not needed to commit it', async () => {
    const allTab = page.getByRole('radio', { name: /All Tools/ })
    const cliTab = page.getByRole('radio', { name: 'CLI Agents' })

    await allTab.click()
    expect(await allTab.getAttribute('aria-checked')).toBe('true')

    await allTab.focus()
    await page.keyboard.press('ArrowRight')

    // bits-ui's RadioGroup selects on focus during keyboard navigation (the
    // same behavior a native radiogroup has), so ArrowRight alone moves both
    // focus and the selection to "CLI Agents".
    expect(await cliTab.getAttribute('aria-checked')).toBe('true')
    expect(await allTab.getAttribute('aria-checked')).toBe('false')
  })

  test('selecting a category actually filters the rendered tool grid', async () => {
    const mitmTab = page.getByRole('radio', { name: 'MITM Proxies' })
    await mitmTab.click()
    expect(await mitmTab.getAttribute('aria-checked')).toBe('true')

    // Every visible card heading must be one of the known MITM proxy tools —
    // a filter that silently fails would still show the full unfiltered grid.
    const headings = await page.getByRole('heading', { level: 3 }).allInnerTexts()
    expect(headings.length).toBeGreaterThan(0)
    for (const heading of headings) {
      expect(['Antigravity MITM', 'Kiro MITM']).toContain(heading)
    }
  })
})
