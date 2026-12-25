import { expect, test, type Page } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Palavra Proibida: armadilha é segredo, cai no telão e quem explica diz quem acertou', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  const { tv, guests: [bia, caio], end } = await openTable(page, browser, contextOptions, ['Bia', 'Caio'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Palavra Proibida', { exact: true }) }).click()
  await page.getByLabel('Armadilhas por pessoa').selectOption('1')
  await page.getByRole('button', { name: 'Começar' }).click()

  // o anfitrião explica primeiro; um convidado arma e o outro adivinha
  await expect(page.getByTestId('word')).toBeVisible()
  const field = (p: Page) => p.getByLabel('Palavra proibida')
  await expect.poll(async () => (await field(bia).count()) + (await field(caio).count())).toBe(1)
  const [arms, guesses, guesser] = await field(bia).count() ? [bia, caio, 'Caio'] : [caio, bia, 'Bia']
  const word = (await page.getByTestId('word').textContent())!
  await expect(arms.getByTestId('word')).toHaveText(word)
  for (const p of [tv, guesses]) expect((await p.locator('body').innerText()).toUpperCase()).not.toContain(word)

  await field(arms).fill('xilofone')
  await arms.getByRole('button', { name: 'Armar' }).click()
  await expect(page.getByTestId('traps')).toContainText('???') // quem explica só sabe quantas são
  await expect(tv.getByTestId('traps')).toContainText('???')
  await arms.getByRole('button', { name: /xilofone/ }).click()
  await expect(tv.getByTestId('traps')).toContainText('xilofone')

  await page.getByRole('button', { name: guesser, exact: true }).click()
  await expect(tv.getByText(`${guesser} acertou!`)).toBeVisible()
  await expect(tv.getByTestId('tv-word')).toHaveText(word)
  for (let i = 0; i < 2; i++) { // as outras duas vezes: o anfitrião pula
    await page.getByRole('button', { name: 'Pular a vez' }).click({ timeout: 15_000 })
  }
  await end()
})
