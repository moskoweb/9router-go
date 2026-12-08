/**
 * The four order-only combo strategies, driven through the real dashboard.
 *
 * The strategies are only reachable if the operator can pick one, and an
 * option in the strategy picker is exactly the kind of visible change a green
 * type-check does not prove (AGENTS.md §6.H). This drives the built binary in
 * Chromium, creates a throwaway combo, asserts each option is present and
 * selectable in the per-combo strategy picker, and captures the card when
 * asked.
 *
 * The picker is a `lib/ui/Combobox.svelte` (ui-reform-E3, a bits-ui wrapper),
 * not a native `<select>`: it is driven here as a text input + listbox
 * popover rather than through `selectOption`/`inputValue`.
 *
 * The `before` state is the base binary with CAPTURE_SCREENSHOTS=1 E2E_BASE=1;
 * the base run skips the assertions (the options don't exist there) and captures
 * the picker with only the original entries.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { mkdirSync } from 'node:fs'
import { join, resolve } from 'node:path'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 20492
const REPO_ROOT = resolve(import.meta.dirname, '..', '..')
const SHOTS = join(REPO_ROOT, 'docs', 'screenshots')
const CAPTURE = process.env.CAPTURE_SCREENSHOTS === '1'
const BASE = process.env.E2E_BASE === '1'

let app: Dashboard
let page: Page

/** The combo card's strategy picker trigger. */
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
  // Create a throwaway combo so the strategy picker renders.
  await page.goto(`${app.baseURL}/dashboard/combos`)
  await page.waitForTimeout(1000)
  await page.getByRole('button', { name: /Create Combo/ }).first().click()
  await page.waitForTimeout(500)
  await page.locator('input[placeholder="my-combo"]').fill('e2e-strategies')
  await page.waitForTimeout(300)
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  await page.waitForTimeout(1500)
}, 120_000)

afterAll(async () => {
  await app.stop()
})

describe('order-only combo strategies', () => {
  test('the strategy picker offers lkgp, least-used, random, strict-random', async () => {
    if (BASE) return
    const listbox = await openStrategyOptions(page)
    for (const label of [
      'Last Known Good — last served first',
      'Least Used — spread requests',
      'Random — shuffle per request',
      'Strict Random — shuffle deck',
    ]) {
      await expect(listbox.getByRole('option', { name: label, exact: true }).count()).resolves.toBe(1)
    }
    await page.keyboard.press('Escape')
  })

  test('selecting lkgp binds the value', async () => {
    if (BASE) return
    await pickStrategy(page, 'Last Known Good — last served first')
    await expect(strategyTrigger(page).inputValue()).resolves.toContain('Last Known Good')
    if (CAPTURE) {
      mkdirSync(SHOTS, { recursive: true })
      await strategyTrigger(page)
        .locator('xpath=ancestor::div[contains(@class,"rounded-")][1]')
        .screenshot({
          path: join(SHOTS, '1627-combo-strategies-after.png'),
        })
    }
  })

  test('advanced routing is collapsed and saves the call budget when opened', async () => {
    const advanced = page.locator('summary').filter({ hasText: 'Advanced routing' })
    const budget = page.getByRole('spinbutton', { name: 'Requests per window for this combo' })

    expect(await budget.isVisible()).toBe(false)
    await advanced.press('Enter')
    await budget.waitFor()
    await budget.fill('12')
    await budget.press('Tab')
    await page.getByRole('spinbutton', { name: 'Budget window in minutes' }).waitFor()
    await page.reload()
    await advanced.waitFor()
    expect(await budget.isVisible()).toBe(false)
    await advanced.click()
    expect(await budget.inputValue()).toBe('12')
  }, 15_000)

  test('the original strategies are unchanged', async () => {
    const listbox = await openStrategyOptions(page)
    for (const label of [
      'Fallback — try in order',
      'Round Robin — rotate',
      'Sticky — stay until the limit',
      'Capacity — prefer free tiers',
      'Cascade — cheapest first',
    ]) {
      await expect(listbox.getByRole('option', { name: label, exact: true }).count()).resolves.toBe(1)
    }
    await page.keyboard.press('Escape')
    if (CAPTURE && BASE) {
      mkdirSync(SHOTS, { recursive: true })
      await strategyTrigger(page)
        .locator('xpath=ancestor::div[contains(@class,"rounded-")][1]')
        .screenshot({
          path: join(SHOTS, '1627-combo-strategies-before.png'),
        })
    }
  })
})
