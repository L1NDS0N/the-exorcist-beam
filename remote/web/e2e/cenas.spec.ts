import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'

test('cena pronta em um toque e cena nova', async ({ page }) => {
  await ensureLogin(page)
  await page.goto('/')
  await expect(page.getByTestId('scenes')).toBeVisible()
  await page.getByTestId('scene-dormir').click()
  await expect(page.getByRole('status')).toContainText('Dormir')
  const st = await (await page.request.get('/api/state')).json()
  expect(st.schedule.actions).toEqual(['pause', 'sleep'])
  await page.request.delete('/api/schedule')

  await page.getByRole('button', { name: 'Editar cenas' }).click()
  await page.getByRole('button', { name: 'Nova cena' }).click()
  await page.getByLabel('Nome').fill('Café')
  await page.getByRole('button', { name: '☕' }).click()
  await page.getByRole('textbox', { name: 'Aviso na tela' }).fill('Bom dia!')
  await page.screenshot({ path: test.info().outputPath('cena.png') })
  await page.getByRole('button', { name: 'Salvar' }).click()
  await page.getByRole('button', { name: 'Fechar' }).click()
  await page.getByTestId('scenes').getByRole('button', { name: 'Café' }).click()
  await expect(page.getByRole('status')).toContainText('Café ✔')
  await page.reload()
  await expect(page.getByTestId('scenes').getByRole('button', { name: 'Café' })).toBeVisible()
  await page.getByTestId('scenes').scrollIntoViewIfNeeded()
  await page.screenshot({ path: test.info().outputPath('inicio.png') })
})

test('no app do celular quem ouve é o Android', async ({ page }) => {
  await page.addInitScript(() => {
    const g = window as unknown as { BeamApp: unknown; onBeamVoice?: (t: string) => void }
    g.BeamApp = { listen: () => setTimeout(() => g.onBeamVoice?.('pausar'), 50) }
  })
  await ensureLogin(page)
  await page.goto('/')
  await page.getByRole('button', { name: 'Voz' }).locator('visible=true').first().click()
  await expect(page.getByRole('status')).toContainText('Pausando')
})
