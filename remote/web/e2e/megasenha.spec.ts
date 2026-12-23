import { expect, test, type Page } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

const say = async (p: Page, label: string, button: string, text: string) => {
  await p.getByLabel(label).fill(text)
  await p.getByRole('button', { name: button }).click()
}

test('Megasenha Royale: palavra secreta, dicas validadas, primeiro acerto pontua e rodízio de dealer', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  const { tv, guests: [bia], end } = await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Megasenha Royale', { exact: true }) }).click()
  await page.getByLabel('Tema').selectOption('meu')
  await page.getByLabel('Voltas').selectOption('1')
  await page.getByLabel(/^Palavras/).fill('Girassol\nMaçã\nCachoeira\nTrovão\nDominó')
  // página mais larga que a tela faz o toque cair no lugar errado no celular
  expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBe(0)
  await page.getByRole('button', { name: 'Começar' }).click()

  // só o dealer vê a palavra
  const word = (await page.getByTestId('word').textContent())!
  await expect(tv.getByText('teste dá as dicas')).toBeVisible()
  await expect(bia.getByText('teste está dando as dicas')).toBeVisible()
  for (const p of [tv, bia]) expect((await p.locator('body').innerText()).toUpperCase()).not.toContain(word)
  await expect(bia.getByRole('button', { name: 'Chutar' })).toBeDisabled()

  await say(page, 'Sua dica', 'Dar dica', 'duas palavras')
  await expect(page.getByText('a dica é uma palavra só')).toBeVisible()
  await say(page, 'Sua dica', 'Dar dica', word)
  await expect(page.getByText('essa dica entrega')).toBeVisible()
  await say(page, 'Sua dica', 'Dar dica', 'xadrez')
  await expect(tv.getByTestId('hints')).toContainText('1ª dica')
  await expect(tv.getByTestId('hints')).toContainText('XADREZ')
  await expect(page.getByLabel('Sua dica')).toHaveValue('')

  await say(bia, 'Seu palpite', 'Chutar', 'tabuleiro')
  await expect(tv.getByTestId('guesses')).toContainText('tabuleiro Bia')
  await say(page, 'Sua dica', 'Dar dica', 'peças')
  await expect(bia.getByTestId('hints')).toContainText('PEÇAS')
  await page.waitForTimeout(1000) // um palpite por segundo
  await say(bia, 'Seu palpite', 'Chutar', word.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, ''))
  await expect(tv.getByTestId('tv-word')).toHaveText(word)
  await expect(tv.getByText('Bia acertou!')).toBeVisible()
  await expect(bia.getByText('Você acertou!')).toBeVisible()
  await expect(tv.getByTestId('board').getByRole('listitem').filter({ hasText: 'Bia' })).toContainText('8')
  await expect(tv.getByTestId('board').getByRole('listitem').filter({ hasText: 'teste' })).toContainText('12') // dealer ganha mais

  // rodízio: agora a Bia é a dealer
  await expect(bia.getByTestId('word')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByText('Bia está dando as dicas')).toBeVisible()
  const first = await bia.getByTestId('word').textContent()
  await bia.getByRole('button', { name: 'Trocar a palavra (3)' }).click()
  await expect(bia.getByTestId('word')).not.toHaveText(first!)
  await say(bia, 'Sua dica', 'Dar dica', 'xadrez')
  await bia.getByRole('button', { name: 'Desistir desta palavra' }).click()
  await expect(tv.getByText('Ninguém acertou. Era…')).toBeVisible()
  await expect(tv.getByTestId('tv-winner')).toHaveText('teste', { timeout: 10_000 })
  await end()
})
