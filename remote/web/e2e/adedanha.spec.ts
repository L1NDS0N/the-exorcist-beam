import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Adedanha: categorias editadas, STOP, voto derruba resposta, pontos e vencedor no telão', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  const { tv, guests: [bia], end } = await openTable(page, browser, contextOptions, ['Bia'])

  await page.getByTestId('game-item').filter({ has: page.getByText('Adedanha', { exact: true }) }).click()
  for (const c of ['CEP', 'Animal', 'Comida', 'Objeto', 'Profissão']) await page.getByRole('button', { name: `Tirar ${c}` }).click()
  await page.getByLabel('Nova categoria').fill('Fruta')
  await page.getByRole('dialog').getByRole('button', { name: 'Incluir' }).click()
  await page.getByLabel('Rodadas').selectOption('1')
  await page.getByRole('button', { name: 'Começar' }).click()

  const letter = (await page.getByTestId('letter').textContent({ timeout: 10_000 }))!
  await expect(tv.getByRole('timer')).toBeVisible()
  await bia.getByLabel('Nome').fill(`${letter}eatriz`)
  await expect(tv.getByText('Bia 1/2')).toBeVisible() // progresso sem mostrar a resposta
  await expect(tv.getByText(`${letter}eatriz`)).toHaveCount(0)
  await bia.reload() // recarregar não perde o que foi digitado
  await expect(bia.getByLabel('Nome')).toHaveValue(`${letter}eatriz`)

  await page.getByLabel('Nome').fill(`${letter}inventado`)
  await page.getByRole('button', { name: 'STOP!' }).click()
  await expect(page.getByText('Preencha tudo antes de gritar STOP')).toBeVisible()
  await page.getByLabel('Fruta').fill(`${letter}ÚVA`)
  await bia.getByLabel('Fruta').fill(`${letter.toLowerCase()}uva`) // igual, sem acento
  await page.getByRole('button', { name: 'STOP!' }).click()
  await expect(tv.getByTestId('tv-spot')).toContainText('teste')
  await expect(tv.getByTestId('tv-spot')).toContainText('STOP!')
  await expect(bia.getByLabel('Fruta')).toBeDisabled()

  await expect(bia.getByTestId('vote-cat')).toHaveText(`Nome com ${letter}`)
  await bia.getByTestId('answer').filter({ hasText: 'inventado' }).click()
  await expect(tv.getByTestId('tv-answers').locator('.no')).toContainText('inventado')
  await expect(page.getByTestId('answer').filter({ hasText: 'inventado' })).toBeDisabled() // não vota na própria
  for (const p of [page, bia]) await p.getByRole('button', { name: 'Pronto' }).click()

  await expect(page.getByTestId('vote-cat')).toHaveText(`Fruta com ${letter}`)
  await expect(page.getByTestId('answer')).toHaveCount(1) // as duas iguais viram uma, 5 pontos cada
  for (const p of [page, bia]) await p.getByRole('button', { name: 'Pronto' }).click()

  await expect(tv.getByText('Pontos da rodada')).toBeVisible()
  await expect(tv.getByTestId('board')).toContainText('20') // 15 (só a dela valeu) + 5
  await expect(bia.getByTestId('result')).toHaveText('Você venceu! 🏆', { timeout: 15_000 })
  await expect(tv.getByTestId('tv-winner')).toHaveText('Bia')
  const { ranking } = await (await page.request.get('/api/games')).json()
  expect(ranking.find((r: { name: string }) => r.name === 'Bia').wins).toBeGreaterThan(0)
  await end()
})
