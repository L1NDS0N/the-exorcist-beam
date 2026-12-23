import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Quem sou eu: palavra só no telão e para os outros, respostas, acertei/passo e rodízio', async ({ page, browser, contextOptions }) => {
  test.setTimeout(120_000)
  await ensureLogin(page)
  const { tv, guests: [bia], end } = await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Quem sou eu?', { exact: true }) }).click()
  await page.getByRole('combobox', { name: 'Categoria' }).selectOption('animais')
  await page.getByText('Opções avançadas').click()
  await page.getByLabel('Tempo por vez').selectOption('30')
  await page.getByRole('button', { name: 'Começar' }).click()

  await expect(tv.getByTestId('tv-turn')).toHaveText('teste, vire de costas!')
  await expect(page.getByText('Vire de costas para o telão!')).toBeVisible()
  const word = (await tv.getByTestId('tv-word').textContent({ timeout: 10_000 }))!
  await expect(bia.getByTestId('word')).toHaveText(word)
  expect(await page.locator('body').innerText()).not.toContain(word)

  await bia.getByRole('button', { name: 'Sim', exact: true }).click()
  await expect(tv.getByTestId('tally')).toContainText('1 Sim')
  await expect(page.getByTestId('tally')).toContainText('1 Sim')
  await page.getByRole('button', { name: 'Acertei!' }).click()
  await expect(tv.getByTestId('tv-word')).not.toHaveText(word)
  await expect(tv.getByTestId('tally')).toContainText('0 Sim')
  await expect(page.getByTestId('hits')).toHaveText('1 acerto')
  await page.getByRole('button', { name: 'Passo' }).click()
  await expect(tv.getByTestId('board').getByRole('listitem').filter({ hasText: 'teste' })).toContainText('1')

  // fim da vez: mostra o que saiu e passa para a Bia
  await expect(page.getByText('Sua vez acabou')).toBeVisible({ timeout: 35_000 })
  await expect(page.getByTestId('done')).toContainText(word)
  await expect(bia.getByText('Vire de costas para o telão!')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByTestId('word')).toBeVisible({ timeout: 10_000 })
  await expect(tv.getByTestId('tv-word')).toHaveText((await page.getByTestId('word').textContent())!)
  await end()
})
