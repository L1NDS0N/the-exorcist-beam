import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Jogo da velha: fácil com vitória e difícil com tabuleiro de destino', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  const { tv, guests: [bia, caio], end } = await openTable(page, browser, contextOptions, ['Bia', 'Caio'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Jogo da velha', { exact: true }) }).click()
  await page.getByLabel('Dificuldade').selectOption({ label: 'Fácil (3x3)' })
  await page.getByRole('button', { name: 'Começar' }).click()

  await expect(page.getByTestId('vl-status')).toHaveText('Sua vez')
  await expect(caio.getByText('Você está assistindo')).toBeVisible()
  await expect(bia.getByTestId('cell-0-0')).toBeDisabled()
  for (const [who, c] of [[page, 0], [bia, 3], [page, 1], [bia, 4], [page, 2]] as const) {
    await expect(who.getByTestId(`cell-0-${c}`)).toBeEnabled()
    await who.getByTestId(`cell-0-${c}`).click()
  }
  await expect(tv.getByTestId('vl-status')).toHaveText('teste venceu!')
  await expect(bia.getByTestId('vl-status')).toHaveText('teste venceu!')
  await expect(tv.getByTestId('cell-0-2')).toHaveText('X')
  await expect(tv.getByTestId('tv-winner')).toHaveText('teste', { timeout: 10_000 })

  // difícil: a casa jogada decide o tabuleiro do outro
  await page.getByRole('button', { name: 'Jogar outra' }).click()
  await page.getByTestId('game-item').filter({ has: page.getByText('Jogo da velha', { exact: true }) }).click()
  await page.getByLabel('Dificuldade').selectOption({ label: 'Difícil (9 tabuleiros)' })
  await page.getByRole('button', { name: 'Começar' }).click()
  await page.getByTestId('cell-4-2').click()
  await expect(bia.getByTestId('vl-status')).toHaveText('Sua vez, no tabuleiro 3')
  await expect(tv.getByTestId('board-2')).toHaveClass(/next/)
  await expect(bia.getByTestId('cell-0-0')).toBeDisabled()
  await bia.getByTestId('cell-2-4').click()
  await expect(tv.getByTestId('cell-2-4')).toHaveText('O')
  await expect(page.getByTestId('vl-status')).toHaveText('Sua vez, no tabuleiro 5')
  // quem sai no meio perde: o outro vence
  await bia.getByRole('button', { name: 'Sair' }).click()
  await expect(tv.getByTestId('tv-winner')).toHaveText('teste')
  await end()
})
