import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Batata Quente: sílaba no telão, bomba passa, repetida não vale e o anfitrião anula', async ({ page, browser, contextOptions }) => {
  test.setTimeout(90_000) // o pavio de 20 s queima até o fim
  await ensureLogin(page)
  await page.route('https://api.dicionario-aberto.net/**', (r) => r.fulfill({ json: [], headers: { 'access-control-allow-origin': '*' } }))
  const { tv, guests: [bia], end } = await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Batata Quente Silábica', { exact: true }) }).click()
  await page.getByLabel('Pavio').selectOption('20')
  await page.getByRole('button', { name: 'Começar' }).click()

  const syl = (await tv.getByTestId('tv-syllable').textContent())!.trim()
  await expect(page.getByTestId('syllable')).toHaveText(syl)
  await expect(page.getByText('A bomba está com você!')).toBeVisible()
  await expect(bia.getByLabel('Sua palavra')).toHaveCount(0)
  const word = `zz${syl.toLowerCase()}zz`
  await page.getByLabel('Sua palavra').fill(word)
  await expect(tv.getByText(`✍️ ${word}`)).toBeVisible()
  await page.getByRole('button', { name: 'Passar a bomba' }).click()
  await expect(bia.getByText('A bomba está com você!')).toBeVisible()
  await expect(tv.getByText(`teste: ${word}`)).toBeVisible()

  // o dicionário só ajuda o anfitrião a decidir
  await expect(page.getByTestId('dict-hint')).toContainText('não achei')
  await expect(bia.getByTestId('dict-hint')).toHaveCount(0)
  await page.getByRole('button', { name: `Não vale “${word}”` }).click()
  await expect(page.getByTestId('lives')).toContainText('❤️🖤')
  await end()
})

test('Quiz Relâmpago: emoji no telão, resposta errada avisa e a certa só aparece no fim', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  const { tv, guests: [bia] } = await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Quiz Relâmpago', { exact: true }) }).click()
  await page.getByLabel('Perguntas').selectOption('5')
  await page.getByText('Opções avançadas').click()
  await page.getByLabel('Tempo').selectOption('15')
  await page.getByRole('button', { name: 'Começar' }).click()

  await expect(tv.getByTestId('tv-emoji')).toBeVisible({ timeout: 8000 })
  await expect(tv.getByTestId('tv-answer')).toHaveCount(0)
  await bia.getByLabel('Sua resposta').fill('xyzw nada')
  await bia.getByRole('button', { name: 'Responder' }).click()
  await expect(bia.getByRole('status')).toContainText('não é isso')
  const answer = (await tv.getByTestId('tv-answer').textContent({ timeout: 20_000 }))!
  await expect(page.getByTestId('answer')).toHaveText(answer)
  // todos saem: a sala fecha sozinha
  for (const p of [page, bia]) await p.getByRole('button', { name: 'Sair', exact: true }).click()
  await tv.context().close(); await bia.context().close()
})

test('sala: apelido de jogo e botão de projetar para o anfitrião', async ({ page, browser, contextOptions }) => {
  await ensureLogin(page)
  const { tv, guests: [bia] } = await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByRole('button', { name: 'Trocar o apelido de jogo' }).click()
  await page.getByLabel('Apelido nos jogos').fill('Capitão')
  await page.getByRole('button', { name: 'Salvar' }).click()
  await expect(page.getByTestId('my-nick')).toHaveText('Capitão')
  await expect(bia.getByTestId('players')).toContainText('Capitão')
  await expect(tv.getByTestId('tv-players')).toContainText('Capitão')
  await expect(bia.getByTestId('project')).toHaveCount(0)
  await page.getByTestId('project').click()
  await expect(page.getByRole('status')).toContainText('Telão aberto no projetor')
  // volta ao nome da conta para não afetar os outros testes
  await page.getByRole('button', { name: 'Trocar o apelido de jogo' }).click()
  await page.getByLabel('Apelido nos jogos').fill('')
  await page.getByRole('button', { name: 'Salvar' }).click()
  await expect(page.getByTestId('my-nick')).toHaveText('teste')
  await page.getByRole('button', { name: 'Encerrar a sala' }).click()
  await expect(page.getByText('A sala foi encerrada.')).toBeVisible()
  for (const p of [tv, bia]) await p.context().close()
})
