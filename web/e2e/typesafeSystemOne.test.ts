import { afterAll, beforeAll, expect, test } from 'bun:test'
import { startDashboard, type Dashboard } from './harness'

let dashboard: Dashboard | undefined

beforeAll(async () => {
  dashboard = await startDashboard(20761)
}, 20_000)
afterAll(async () => { await dashboard?.stop() })

test('TypeSafe offers Jev models on its System One provider page', async () => {
  if (!dashboard) throw new Error('dashboard did not start')
  const { page, baseURL } = dashboard
  await page.goto(`${baseURL}/dashboard/media-providers/systemone/typesafe`)
  const model = page.getByRole('combobox', { name: 'Model', exact: true })
  await model.click({ timeout: 5_000 })
  for (const name of ['Jev Latest', 'Jev 1.14', 'Jev 1.13']) {
    const option = page.getByRole('option', { name, exact: true })
    await option.waitFor()
    expect(await option.isVisible()).toBe(true)
  }
}, 15_000)
