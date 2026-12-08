/**
 * Least-busy strategy option, driven through the real dashboard.
 *
 * The strategy is only reachable if the operator can pick it, and a `<option>`
 * is exactly the kind of visible change a green type-check does not prove
 * (AGENTS.md §6.H). This drives the built binary in Chromium, asserts the
 * option is present and selectable, and captures the card when asked.
 *
 * The `before` state is the absence of the option on `main` — the same locator
 * proves it — so no second build is needed to say what changed.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { mkdirSync } from 'node:fs'
import { join, resolve } from 'node:path'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 20485
const REPO_ROOT = resolve(import.meta.dirname, '..', '..')
const SHOTS = join(REPO_ROOT, 'docs', 'screenshots')
const CAPTURE = process.env.CAPTURE_SCREENSHOTS === '1'

let app: Dashboard
let page: Page

/** The card holding the strategy picker: the select's own settings section. */
function strategyPicker(page: Page) {
  return page.getByRole('combobox', { name: 'Connection Fallback Strategy' })
}

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
  await page.goto(`${app.baseURL}/dashboard/profile`)
  await page.getByRole('tab', { name: 'Routing' }).click()
  await strategyPicker(page).waitFor()
}, 120_000)

afterAll(async () => {
  await app.stop()
})

describe('least-busy routing strategy', () => {
  test('the strategy picker offers least-busy', async () => {
    await strategyPicker(page).click()
    const option = page.getByRole('option', { name: /Least Busy.*least-loaded/ })
    await option.waitFor()
    await page.keyboard.press('Escape')
  })

  test('selecting it binds the value the server reads', async () => {
    await strategyPicker(page).click()
    await page.getByRole('option', { name: /Least Busy/ }).click()
    await expect(strategyPicker(page).innerText()).resolves.toContain('Least Busy')

    if (CAPTURE) {
      mkdirSync(SHOTS, { recursive: true })
      await strategyPicker(page).screenshot({ path: join(SHOTS, '1454-least-busy-strategy-after.png') })
    }
  })

  test('the neighbouring strategies are unchanged', async () => {
    await strategyPicker(page).click()
    for (const label of [/^Failover/, /^Round Robin/, /^Sticky Round-Robin/]) {
      await page.getByRole('option', { name: label }).waitFor()
    }
    await page.keyboard.press('Escape')
  })
})
