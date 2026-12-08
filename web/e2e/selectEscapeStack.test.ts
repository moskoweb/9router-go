/**
 * ui-reform-B: `lib/ui/Select.svelte` (a bits-ui wrapper) opened inside
 * `Modal.svelte` has to participate in this project's own `escapeStack.ts`
 * the same way a dialog nested inside another dialog already does.
 *
 * bits-ui ships its own, entirely separate escape-layer stack
 * (`globalThis.bitsEscapeLayers`). Without `Select.svelte` also registering on
 * this project's shared stack (see that file's header comment), pressing
 * Escape while its popover is open would fire BOTH stacks on the same
 * keypress: bits-ui closes the popover, and the Modal's own handler — pushed
 * earlier, when the Modal opened, and still the "last pushed" entry on this
 * project's stack as far as it knows — closes the Modal too. A live browser is
 * the only thing that can tell the two apart: a compiled-module assertion
 * sees neither stack actually fire.
 *
 * Driven through the real "Add Custom Model" dialog on the OpenAI provider
 * page, whose "Model type" field is now a `Select` (AddCustomModelModal.svelte).
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20463
const SLOW = 60_000

let app: Dashboard
let page: Page

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('Select inside a Modal and the Escape stack', () => {
  test(
    'Escape closes the open Select popover first, then the Modal on a second press',
    async () => {
      await page.goto(`${app.baseURL}/dashboard/providers/openai`)

      const addModelHeading = page.getByText('Add Custom Model')
      await page.getByRole('button', { name: /Add Model/ }).first().click()
      await addModelHeading.waitFor({ timeout: SLOW })

      const modelTypeTrigger = page.getByRole('combobox', { name: 'Model type' })
      await modelTypeTrigger.waitFor({ timeout: SLOW })

      await modelTypeTrigger.click()
      const listbox = page.getByRole('listbox')
      await listbox.waitFor({ timeout: SLOW })

      // First Escape: closes the Select popover. The Modal underneath must
      // still be open — this is the regression this suite exists to catch.
      await page.keyboard.press('Escape')
      await listbox.waitFor({ state: 'hidden', timeout: SLOW })
      expect(await addModelHeading.isVisible()).toBe(true)

      // Second Escape, with no popover open: now it is the Modal's turn.
      await page.keyboard.press('Escape')
      await addModelHeading.waitFor({ state: 'hidden', timeout: SLOW })
    },
    SLOW,
  )

  test(
    'keyboard selection works end to end: open, arrow to an option, Enter picks it',
    async () => {
      await page.getByRole('button', { name: /Add Model/ }).first().click()
      await page.getByText('Add Custom Model').waitFor({ timeout: SLOW })

      const modelTypeTrigger = page.getByRole('combobox', { name: 'Model type' })
      await modelTypeTrigger.waitFor({ timeout: SLOW })
      expect(await modelTypeTrigger.innerText()).toContain('Chat / LLM')

      await modelTypeTrigger.click()
      await page.getByRole('listbox').waitFor({ timeout: SLOW })

      await page.keyboard.press('ArrowDown')
      await page.keyboard.press('Enter')

      await page.getByRole('listbox').waitFor({ state: 'hidden', timeout: SLOW })
      expect(await modelTypeTrigger.innerText()).toContain('Embedding')

      await page.keyboard.press('Escape')
      await page.getByText('Add Custom Model').waitFor({ state: 'hidden', timeout: SLOW })
    },
    SLOW,
  )
})
