import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('encerrar a partida no meio volta todos para a sala', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  const { tv, guests: [bia] } = await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Jogo da velha', { exact: true }) }).click()
  await page.getByRole('button', { name: 'Começar' }).click()
  await expect(bia.getByTestId('vl-status')).toBeVisible()
  await expect(bia.getByRole('button', { name: 'Encerrar a partida' })).toHaveCount(0) // só o anfitrião
  await page.getByRole('button', { name: 'Encerrar a partida' }).click()
  for (const p of [page, bia]) await expect(p.getByTestId('players')).toContainText('Bia')
  await expect(tv.getByTestId('tv-players')).toContainText('Bia')
  await page.getByRole('button', { name: 'Encerrar a sala' }).click()
  await expect(page.getByText('A sala foi encerrada.')).toBeVisible()
  for (const p of [tv, bia]) await p.context().close()
})
