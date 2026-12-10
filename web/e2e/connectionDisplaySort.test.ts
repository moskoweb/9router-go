import { expect as assert } from '@playwright/test'
import { test } from 'bun:test'
import { startDashboard } from './harness'

test('saves quota routing order on the server and scopes it to the provider', async () => {
  const { page, baseURL, stop } = await startDashboard(20469)
  try {
    const weekday = new Date().getUTCDay()
    for (const [provider, name, priority, daysUntilReset] of [
      ['openai', 'Sort account first', 1, 3],
      ['openai', 'Sort account second', 2, 1],
      ['anthropic', 'Other provider account', 1, 4],
    ] as const) {
      const created = await page.request.post(`${baseURL}/api/connections`, {
        data: { provider, name, priority, apiKey: 'sk-e2e' },
      })
      await assert(created).toBeOK()
      const { id } = await created.json()
      await assert(await page.request.put(`${baseURL}/api/connections/${id}`, {
        data: { resetWeekday: (weekday + daysUntilReset) % 7 },
      })).toBeOK()
    }

    const sort = page.getByRole('combobox', { name: 'Connection routing order' })
    const visibleAccounts = page.getByText(/^Sort account (first|second)$/)
    const label = '7-day quota — next reset first'
    await page.goto(`${baseURL}/dashboard/providers/openai`)
    await assert(sort).toContainText('Priority (default)')
    const priorityOrder = await visibleAccounts.allTextContents()
    assert(priorityOrder).toHaveLength(2)
    await sort.click()
    await page.getByRole('option', { name: label }).click()
    await assert(visibleAccounts).toHaveText([...priorityOrder].reverse())

    await assert(page.getByText('Routing order saved.')).toBeVisible()
    const saved = await page.request.get(`${baseURL}/api/settings`)
    await assert(saved).toBeOK()
    assert((await saved.json()).providerStrategies.openai.fallbackStrategy).toBe('sevenDay:reset')
    await page.evaluate(() => localStorage.setItem('connectionDisplaySort:openai', 'priority'))
    await page.reload()
    await assert(sort).toContainText(label)
    await assert(visibleAccounts).toHaveText([...priorityOrder].reverse())

    const latestReset = '7-day quota — latest reset first'
    await sort.click()
    await page.getByRole('option', { name: latestReset }).click()
    await assert(page.getByText('Routing order saved.')).toBeVisible()
    await page.reload()
    await assert(sort).toContainText(latestReset)
    await assert(visibleAccounts).toHaveText(priorityOrder)

    const mostRemaining = '5h quota — most remaining first'
    await sort.click()
    await page.getByRole('option', { name: mostRemaining }).click()
    await assert(page.getByText('Routing order saved.')).toBeVisible()
    await page.reload()
    await assert(sort).toContainText(mostRemaining)

    await page.goto(`${baseURL}/dashboard/providers/anthropic`)
    await assert(sort).toContainText('Priority (default)')
  } finally {
    await stop()
  }
}, 60_000)
