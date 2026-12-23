import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'

test('armazenamento: dados do painel só informam, logs podem ser apagados', async ({ page }) => {
  const rep = { total: 3e6, dataFree: 9e8, dataTotal: 4e9, groups: [{ id: 'agent', label: 'Log do agente', bytes: 3e6 }],
    app: [{ id: 'data', label: 'Contas, ajustes, placar e certificados', bytes: 42000 }, { id: 'icons', label: 'Nomes e ícones dos apps', bytes: 9e5 }] }
  await page.route('**/api/logs', (r) => r.fulfill({ json: rep }))
  await ensureLogin(page)
  await page.goto('/')
  await page.getByRole('button', { name: 'Config', exact: true }).locator('visible=true').first().click()
  await page.getByRole('group', { name: 'Seção da configuração' }).getByRole('button', { name: 'Projetor', exact: true }).click()
  const sub = page.getByRole('button', { name: /Logs|Manutenção|Armazenamento/ }).locator('visible=true').first()
  if (!(await page.getByTestId('devlogs').isVisible())) await sub.click()
  await expect(page.getByTestId('app-data')).toContainText('Contas, ajustes, placar')
  await expect(page.getByTestId('app-data').locator('input, button')).toHaveCount(0)
  await page.getByTestId('devlogs').screenshot({ path: test.info().outputPath('armazenamento.png') })
})
