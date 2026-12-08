/**
 * Issue #1214: per-provider Thinking control for OpenAI-compatible custom nodes
 * and explicit `Off` option.
 *
 * Previously:
 *   1. `ProviderDetailView.svelte` only rendered the Thinking `<select>` inside
 *      the built-in provider `{:else}` branch, so compatible custom nodes (e.g.
 *      `openai-compatible-chat-amd`) had no Thinking selector in the dashboard
 *      at all.
 *   2. `providerThinkingLevels` filtered out `'none'` and returned `null` when
 *      models lacked `thinkingLevels` metadata, leaving no explicit `Off`
 *      option even when the backend accepted `providerThinking[id] = { mode: "off" }`.
 *
 * The control itself moved from a native `<select>` to `lib/ui/Select.svelte`
 * (a bits-ui wrapper, ui-reform-B) so it is driven here as a listbox trigger +
 * popover rather than through `selectOption`/`inputValue`: bits-ui's trigger
 * carries `role="combobox"` with the same `aria-label`, so the accessible name
 * this test pins is unchanged — only how a click reaches an option changed.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Locator, Page } from '@playwright/test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20461
const SLOW = 60_000

let app: Dashboard
let page: Page

function field(page: Page, label: string) {
  return page
    .locator('label')
    .filter({ hasText: new RegExp(`^${label}`) })
    .locator('xpath=..')
    .locator('input, textarea, select')
    .first()
}

/** The Thinking selector's trigger button (`lib/ui/Select.svelte`). */
function thinkingTrigger(page: Page): Locator {
  return page.getByRole('combobox', { name: 'Provider thinking mode' })
}

/** Opens the Thinking popover and returns its rendered `option` values. */
async function openThinkingOptions(page: Page): Promise<string[]> {
  await thinkingTrigger(page).click()
  const listbox = page.getByRole('listbox')
  await listbox.waitFor({ timeout: 10_000 })
  return listbox.getByRole('option').allTextContents()
}

/** Opens the Thinking popover and clicks the option whose label starts with `mode`. */
async function pickThinkingMode(page: Page, mode: string): Promise<void> {
  await thinkingTrigger(page).click()
  const listbox = page.getByRole('listbox')
  await listbox.waitFor({ timeout: 10_000 })
  await listbox.getByRole('option', { name: new RegExp(`^Thinking: ${mode}`, 'i') }).click()
}

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('provider thinking selector (#1214)', () => {
  test('provider filters keep a stable height and account statuses appear once populated', async () => {
    const originalViewport = page.viewportSize()
    try {
      await page.setViewportSize({ width: 360, height: 900 })
      await page.goto(`${app.baseURL}/dashboard/providers/openai`)
      await page.getByText('No connections yet', { exact: true }).waitFor()
      const statuses = page.getByRole('radiogroup', { name: 'Connection status' })
      expect(await statuses.count()).toBe(0)
      expect(await page.getByRole('button', { name: 'Add Connection', exact: true }).count()).toBe(1)

      const capabilities = page.getByRole('group', { name: 'Capabilities', exact: true })
      const vision = capabilities.getByRole('button', { name: 'Vision', exact: true })
      const before = await vision.boundingBox()
      await vision.click()
      expect(await vision.getAttribute('aria-pressed')).toBe('true')
      expect((await vision.boundingBox())?.height).toBe(before?.height)
      expect((await vision.boundingBox())?.width).toBe(before?.width)

      const connection = await page.request.post(`${app.baseURL}/api/connections`, {
        data: { provider: 'openai', name: 'e2e-account', apiKey: 'sk-e2e' },
      })
      expect(connection.ok()).toBe(true)
      await page.reload()
      const active = statuses.getByRole('radio', { name: 'Active 1' })
      await active.waitFor()
      await active.focus()
      await page.keyboard.press('ArrowRight')
      const errors = statuses.getByRole('radio', { name: 'Error 0' })
      expect(await errors.getAttribute('aria-checked')).toBe('true')
      await page.getByText('No connections with errors', { exact: true }).waitFor()
      expect(await page.getByRole('button', { name: 'Add Connection', exact: true }).count()).toBe(1)
    } finally {
      if (originalViewport) await page.setViewportSize(originalViewport)
    }
  }, SLOW)

  test(
    'exposes Thinking control with Off option on OpenAI-compatible custom nodes and persists mode',
    async () => {
      await page.getByRole('link', { name: 'Providers' }).click()
      await page.getByRole('button', { name: 'Add Custom Provider' }).click()
      await page.getByRole('radio', { name: /OpenAI/ }).first().waitFor()

      await field(page, 'Name').fill('AMD Radeon')
      await field(page, 'Prefix').fill('amd')
      await field(page, 'Base URL').fill('https://developer.amd.com.cn/radeon/api/v1')
      await page.getByRole('button', { name: 'Create', exact: true }).click()

      await page.getByText('OpenAI Compatible Details').waitFor()
      await page.waitForURL('**/dashboard/providers/openai-compatible-*')
      const url = new URL(page.url())
      const nodeId = url.pathname.split('/').pop() ?? ''
      expect(nodeId.startsWith('openai-compatible-')).toBe(true)

      await thinkingTrigger(page).waitFor({ timeout: 10_000 })
      expect(await thinkingTrigger(page).innerText()).toContain('Thinking: Auto')

      const options = await openThinkingOptions(page)
      expect(options.map((t) => t.replace(/\s*check\s*$/, '').trim())).toEqual([
        'Thinking: Auto',
        'Thinking: Off',
        'Thinking: On',
      ])
      // Close the popover opened just to read its options, so the next pick
      // starts from a clean closed state.
      await page.keyboard.press('Escape')

      await Promise.all([
        page.waitForResponse(
          (res) =>
            res.url().includes('/api/settings') &&
            res.request().method() === 'PUT' &&
            res.status() === 200,
        ),
        pickThinkingMode(page, 'Off'),
      ])

      const afterSave = await (await page.request.get(`${app.baseURL}/api/settings`)).json()
      expect(afterSave.providerThinking?.[nodeId]?.mode).toBe('off')

      await page.reload()
      await thinkingTrigger(page).waitFor()
      expect(await thinkingTrigger(page).innerText()).toContain('Thinking: Off')

      await Promise.all([
        page.waitForResponse(
          (res) =>
            res.url().includes('/api/settings') &&
            res.request().method() === 'PUT' &&
            res.status() === 200,
        ),
        pickThinkingMode(page, 'Auto'),
      ])

      const afterReset = await (await page.request.get(`${app.baseURL}/api/settings`)).json()
      expect(afterReset.providerThinking?.[nodeId]).toBeUndefined()
    },
    SLOW,
  )

  test(
    'built-in reasoning provider exposes explicit Off option without appending (off) suffix to model ids',
    async () => {
      await page.goto(`${app.baseURL}/dashboard/providers/openai`)
      await thinkingTrigger(page).waitFor({ timeout: 10_000 })

      const options = await openThinkingOptions(page)
      expect(options.some((t) => /^Thinking: Auto/i.test(t))).toBe(true)
      expect(options.some((t) => /^Thinking: Off/i.test(t))).toBe(true)
      await page.keyboard.press('Escape')

      await Promise.all([
        page.waitForResponse(
          (res) =>
            res.url().includes('/api/settings') &&
            res.request().method() === 'PUT' &&
            res.status() === 200,
        ),
        pickThinkingMode(page, 'Off'),
      ])

      await page.reload()
      await thinkingTrigger(page).waitFor()
      expect(await thinkingTrigger(page).innerText()).toContain('Thinking: Off')

      const modelIds = await page.evaluate(() =>
        Array.from(document.querySelectorAll('code'))
          .map((el) => (el.textContent ?? '').trim())
          .filter((t) => t.startsWith('openai/')),
      )
      expect(modelIds.length).toBeGreaterThan(0)
      for (const id of modelIds) {
        expect(id.includes('(off)')).toBe(false)
      }

      await Promise.all([
        page.waitForResponse(
          (res) =>
            res.url().includes('/api/settings') &&
            res.request().method() === 'PUT' &&
            res.status() === 200,
        ),
        pickThinkingMode(page, 'Auto'),
      ])
    },
    SLOW,
  )
})
