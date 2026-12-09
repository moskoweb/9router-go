/**
 * Expiry First combo strategy (#1599), driven through the real dashboard.
 *
 * The strategy is only reachable if the operator can pick it: the value lives
 * in `COMBO_STRATEGIES`, which is what every combo card's strategy picker
 * renders. A green type-check does not prove the option renders or that
 * picking it survives the round trip to the server (AGENTS.md §6.H).
 *
 * The picker is a `lib/ui/Combobox.svelte` (ui-reform-E3, a bits-ui wrapper),
 * not a native `<select>`: it is driven here as a text input + listbox
 * popover rather than through `selectOption`/`inputValue`.
 *
 * Proven failing-on-base: on `upstream/main` the option is absent from
 * `COMBO_STRATEGIES`, so the first test's locator finds nothing and
 * `resolveComboStrategy('expiry-first')` falls back to `fallback`.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'
import type { Page } from '@playwright/test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20486
const SHOTS = '/tmp/antigravity/pr1599-screenshots'
const CAPTURE = process.env.CAPTURE_SCREENSHOTS === '1'
const SLOW = 90_000

const COMBO_NAME = 'e2e-expiry-first'
const OPTION_LABEL = 'Expiry First — burn soonest-resetting quota'

let app: Dashboard
let page: Page

/**
 * The strategy Combobox trigger of the combo card. Cards are Cards, not list
 * items, so the trigger is the combobox inside the card that carries the
 * combo's name.
 */
function strategyTrigger(page: Page) {
  return page.getByRole('combobox', { name: 'Combo strategy' })
}

async function openStrategyOptions(page: Page) {
  await strategyTrigger(page).click()
  const listbox = page.getByRole('listbox')
  await listbox.waitFor({ timeout: 10_000 })
  return listbox
}

async function pickStrategy(page: Page, label: string) {
  const listbox = await openStrategyOptions(page)
  await listbox.getByRole('option', { name: label, exact: true }).click()
}

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page

  // A combo to pick the strategy on. Created through the API the card reads,
  // so the test is about the strategy control and not the create form.
  const created = await page.request.post(`${app.baseURL}/api/combos`, {
    data: {
      name: COMBO_NAME,
      kind: 'llm',
      models: ['deepseek/deepseek-chat'],
      strategy: 'fallback'
    }
  })
  expect(created.ok()).toBe(true)

  await page.goto(`${app.baseURL}/dashboard/combos`)
  await strategyTrigger(page).waitFor({ state: 'visible', timeout: 30_000 })
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('expiry-first combo strategy', () => {
  test('the strategy picker offers expiry-first', async () => {
    const listbox = await openStrategyOptions(page)
    const option = listbox.getByRole('option', { name: OPTION_LABEL, exact: true })
    await expect(option.count()).resolves.toBe(1)
    await page.keyboard.press('Escape')
  })

  test('selecting it saves on the combo and survives a reload', async () => {
    await pickStrategy(page, OPTION_LABEL)
    await expect(strategyTrigger(page).inputValue()).resolves.toContain('Expiry First')

    // The value comes back from the server, not from the control it was set
    // in: a reload drops every piece of client state.
    await page.reload()
    await strategyTrigger(page).waitFor({ state: 'visible', timeout: 30_000 })
    await expect(strategyTrigger(page).inputValue()).resolves.toContain('Expiry First')

    if (CAPTURE) {
      mkdirSync(SHOTS, { recursive: true })
      await strategyTrigger(page).screenshot({ path: join(SHOTS, 'after-strategy.png') })
    }
  })

  test('the neighbouring strategies are unchanged', async () => {
    // Adding a case must not drop the existing ones.
    const listbox = await openStrategyOptions(page)
    for (const label of [
      'Inherit global',
      'Fallback — try in order',
      'Round Robin — rotate',
      'Sticky — stay until the limit',
      'Tokenmaxxing — quota-aware',
      'Cascade — cheapest first',
    ]) {
      await expect(
        listbox.getByRole('option', { name: new RegExp(`^${label}`) }).count(),
      ).resolves.toBe(1)
    }
    await page.keyboard.press('Escape')
  }, 15_000)
})
