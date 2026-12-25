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

test('Noite de Jogos: montar, jogar, pular e chegar ao campeão', async ({ page, browser, contextOptions }) => {
  test.setTimeout(120_000)
  await ensureLogin(page)
  await page.route('https://api.dicionario-aberto.net/**', (r) => r.fulfill({ json: [], headers: { 'access-control-allow-origin': '*' } }))
  const { tv, guests: [bia], end } = await openTable(page, browser, contextOptions, ['Bia'])
  await expect(bia.getByTestId('party')).toHaveCount(0)
  await page.getByRole('button', { name: 'Montar a noite' }).click()
  const setup = page.getByTestId('party-setup')
  await expect(setup.getByRole('button', { name: 'Iniciar a noite' })).toBeDisabled()
  for (const name of ['Batata Quente Silábica', 'Quiz Relâmpago', 'Jogo da velha']) await setup.getByRole('button', { name }).click()
  await setup.getByRole('button', { name: 'Mover Jogo da velha' }).press('ArrowUp')
  await expect(setup.getByTestId('party-pick').nth(1)).toContainText('Jogo da velha')
  await setup.getByRole('button', { name: 'Mover Jogo da velha' }).press('ArrowUp')
  await expect(setup.getByTestId('party-pick').first()).toContainText('Jogo da velha')
  await setup.getByRole('button', { name: 'Iniciar a noite' }).click()

  await expect(tv.getByTestId('tv-party-next')).toContainText('Jogo da velha')
  await expect(bia.getByTestId('party')).toContainText('Jogo 1 de 3')
  await expect(bia.getByTestId('party').getByRole('button')).toHaveCount(0) // só o anfitrião
  await page.getByRole('button', { name: 'Próximo: Jogo da velha' }).click()
  await page.getByRole('button', { name: 'Começar' }).click()
  await expect(tv.getByTestId('tv-party-line')).toContainText('depois: Batata Quente Silábica')
  for (const [who, c] of [[page, 0], [bia, 3], [page, 1], [bia, 4], [page, 2]] as const) await who.getByTestId(`cell-0-${c}`).click()

  await expect(tv.getByTestId('tv-party-next')).toContainText('Batata Quente Silábica', { timeout: 10_000 })
  await expect(tv.getByTestId('tv-party')).toContainText('teste+33')
  await bia.reload() // a noite fica na sala, não no celular
  await expect(bia.getByTestId('party')).toContainText('Jogo 2 de 3')

  await page.getByRole('button', { name: 'Próximo: Batata Quente Silábica' }).click()
  await page.getByLabel('Pavio').selectOption('6')
  await page.getByText('Opções avançadas').click()
  await page.getByLabel('Vidas').selectOption('1')
  await page.getByRole('button', { name: 'Começar' }).click()
  await expect(tv.getByTestId('tv-party-line')).toContainText('teste lidera')
  await expect(tv.getByTestId('tv-winner')).toHaveText('Bia', { timeout: 20_000 }) // estourou no anfitrião

  await page.getByRole('button', { name: 'Pular' }).click()
  await expect(tv.getByTestId('tv-champion')).toHaveText('Empate na noite: teste e Bia')
  await expect(bia.getByTestId('party-champion')).toContainText('Empate na noite: teste e Bia')
  await end()
})
