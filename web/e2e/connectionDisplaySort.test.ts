import { expect as assert } from '@playwright/test'
import { test } from 'bun:test'
import { startDashboard } from './harness'

test('saves quota routing order on the server and scopes it to the provider', async () => {
  const { page, baseURL, stop } = await startDashboard(20469)
  try {
    for (const [provider, name] of [
      ['deepseek', 'Sort account first'],
      ['deepseek', 'Sort account second'],
      ['anthropic', 'Other provider account'],
    ]) {
      await assert(await page.request.post(`${baseURL}/api/connections`, {
        data: { provider, name, apiKey: 'sk-e2e' },
      })).toBeOK()
    }

    // The endpoint normally gets this order from the provider's quota data.
    await page.route('**/api/providers/client?*', async (route) => {
      const url = new URL(route.request().url())
      if (url.searchParams.get('sort') !== 'sevenDay:asc') return route.continue()
      const response = await route.fetch()
      const data = await response.json()
      data.connections.reverse()
      await route.fulfill({ response, json: data })
    })

    const sort = page.getByRole('combobox', { name: 'Connection routing order' })
    const visibleAccounts = page.getByText(/^Sort account (first|second)$/)
    const label = '7-day quota — closest to empty first'
    await page.goto(`${baseURL}/dashboard/providers/deepseek`)
    await assert(sort).toContainText('Priority (default)')
    const priorityOrder = await visibleAccounts.allTextContents()
    assert(priorityOrder).toHaveLength(2)
    await sort.click()
    await page.getByRole('option', { name: label }).click()
    await assert(visibleAccounts).toHaveText([...priorityOrder].reverse())

    const saved = await page.request.get(`${baseURL}/api/settings`)
    await assert(saved).toBeOK()
    assert((await saved.json()).providerStrategies.deepseek.fallbackStrategy).toBe('sevenDay:asc')
    await page.evaluate(() => localStorage.setItem('connectionDisplaySort:deepseek', 'priority'))
    await page.reload()
    await assert(sort).toContainText(label)
    await assert(visibleAccounts).toHaveText([...priorityOrder].reverse())

    await page.goto(`${baseURL}/dashboard/providers/anthropic`)
    await assert(sort).toContainText('Priority (default)')
  } finally {
    await stop()
  }
}, 60_000)
