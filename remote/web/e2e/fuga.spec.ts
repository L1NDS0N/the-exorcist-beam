import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Fuga pelo Bairro: o telão diz de quem é a vez, conta a aparição e não entrega o ladrão', async ({ page, browser, contextOptions }) => {
  test.setTimeout(90_000)
  await ensureLogin(page)
  const { tv, guests } = await openTable(page, browser, contextOptions, ['Bia', 'Leo'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Fuga pelo Bairro', { exact: true }) }).click()
  await page.getByRole('button', { name: 'Começar' }).click()
  const all = [page, ...guests]
  await expect(page.getByTestId('fg-role')).toBeVisible()
  const roles = await Promise.all(all.map((p) => p.getByTestId('fg-role').textContent()))
  const thief = all[roles.findIndex((r) => r!.includes('ladrão ·') || r!.includes('Você é ladrão'))]
  const cops = all.filter((p) => p !== thief)

  await expect(tv.getByTestId('fg-now')).toContainText('Vez do ladrão')
  await expect(tv.getByTestId('fg-count')).toContainText('2')
  await expect(tv.locator('.fg-me')).toHaveCount(0)
  for (let turn = 1; turn <= 3; turn++) {
    // anda para longe da polícia que ficar parada
    await thief.locator('.fg-cell.can').first().click()
    await expect(tv.getByTestId('fg-now')).toContainText('Vez da polícia')
    if (turn < 3) await expect(tv.locator('.fg-board .maybe').first()).toBeVisible()
    if (turn === 2) await tv.screenshot({ path: test.info().outputPath('telao-policia.png') })
    if (turn === 3) {
      await expect(tv.getByTestId('fg-count')).toContainText('apareceu')
      await expect(tv.locator('.fg-seen')).toContainText('agora')
      await tv.screenshot({ path: test.info().outputPath('telao-visto.png') })
    }
    for (const c of cops) await c.locator('.fg-cell.can').first().click()
    if (turn < 3) await expect(tv.getByTestId('fg-now')).toContainText('Vez do ladrão')
  }
  await expect(tv.getByTestId('fg-now')).toContainText('avistado')
  await expect(tv.getByTestId('fg-news')).toHaveCount(0)
  await tv.screenshot({ path: test.info().outputPath('telao-aviso.png') })
  // cabe na tela do projetor, sem rolagem
  const over = await tv.locator('.tv-game > main').evaluate((e) => [e.scrollHeight - e.clientHeight, e.scrollWidth - e.clientWidth])
  expect(Math.max(...over)).toBeLessThanOrEqual(4)
})
