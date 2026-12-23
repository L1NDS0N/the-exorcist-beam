import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Batalha naval: duelo rápido, frota escondida, tiros alternados até afundar tudo', async ({ page, browser, contextOptions }) => {
  test.setTimeout(120_000)
  await ensureLogin(page)
  const { tv, guests: [bia], end } = await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Batalha naval', { exact: true }) }).click()
  await page.getByLabel('Tamanho').selectOption('rapido')
  await page.getByRole('button', { name: 'Começar' }).click()

  // cada um ve so a propria frota (3 + 2 + 2 casas)
  await expect(page.locator('[data-testid=nv-place] .nv-s')).toHaveCount(7)
  await expect(tv.getByText('Posicionem suas frotas!')).toBeVisible()
  await bia.getByRole('button', { name: 'Aleatório' }).click()
  await bia.getByRole('button', { name: 'Estou pronto' }).click()
  await expect(bia.getByRole('button', { name: 'Pronto!' })).toBeDisabled()
  await page.getByRole('button', { name: 'Estou pronto' }).click()

  await expect(page.getByTestId('nv-status')).toHaveText('Sua vez: atire!')
  await expect(bia.getByTestId('nv-status')).toHaveText('Vez de teste')
  await expect(bia.locator('[data-testid=nv-mine] .nv-s')).toHaveCount(7)
  await expect(tv.locator('.nv-s')).toHaveCount(0)
  await expect(page.locator('[data-testid=nv-target] .nv-s')).toHaveCount(0)

  for (let i = 0; i < 80 && !(await tv.getByTestId('tv-winner').isVisible()); i++) {
    const who = (await page.getByTestId('nv-status').textContent()) === 'Sua vez: atire!' ? page : bia
    await who.locator('[data-testid=nv-target] rect.nv-sea').first().click()
    await expect(async () => { // passou a vez (ou acabou)
      if (await tv.getByTestId('tv-winner').isVisible()) return
      expect(await who.getByTestId('nv-status').textContent()).not.toBe('Sua vez: atire!')
      await expect(tv.getByTestId('nv-last')).toContainText('→', { timeout: 100 })
    }).toPass()
  }
  await expect(tv.getByTestId('tv-winner')).toHaveText(/^(teste|Bia)$/)
  await end()
})
