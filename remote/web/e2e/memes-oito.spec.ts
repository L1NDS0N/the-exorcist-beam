import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Memes: legenda no celular, voto anônimo no telão e ponto para o mais votado', async ({ page, browser, contextOptions }) => {
  test.setTimeout(90_000)
  await ensureLogin(page)
  const { tv, guests: [bia, caio], end } = await openTable(page, browser, contextOptions, ['Bia', 'Caio'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Memes', { exact: true }) }).click()
  await page.getByLabel('Rodadas').selectOption('1')
  await page.getByRole('button', { name: 'Começar' }).click()

  await expect(tv.getByTestId('tv-meme-title')).toBeVisible()
  const write = async (who: typeof page, top: string) => {
    await who.getByLabel('Texto de cima').fill(top)
    await who.getByRole('button', { name: 'Enviar legenda' }).click()
  }
  await write(page, 'legenda da ana')
  await expect(page.getByTestId('sent')).toBeVisible()
  await write(bia, 'legenda da bia')
  await write(caio, 'legenda do caio')

  await expect(tv.getByTestId('tv-entries').getByRole('listitem')).toHaveCount(3)
  await expect(tv.getByTestId('tv-entries')).not.toContainText('Bia')
  const vote = (who: typeof page, text: string) => who.getByRole('group', { name: 'Seu voto' }).getByRole('button').filter({ hasText: text }).click()
  await expect(page.getByRole('group', { name: 'Seu voto' }).getByRole('button').filter({ hasText: '(a sua)' })).toBeDisabled()
  await vote(page, 'legenda da bia')
  await vote(caio, 'legenda da bia')
  await vote(bia, 'legenda do caio')
  await expect(bia.getByTestId('meme-winner')).toHaveText('Bia')
  await expect(tv.getByTestId('board').getByRole('listitem').filter({ hasText: 'Bia' })).toContainText('1')
  await expect(page.getByRole('button', { name: 'Jogar outra' })).toBeVisible({ timeout: 15_000 })
  await end()
})

test('Oito maluco: mão só no celular, mesa no telão e vez passando', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  const { tv, guests: [bia], end } = await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByTestId('game-item').filter({ has: page.getByText('Oito maluco', { exact: true }) }).click()
  await page.getByRole('button', { name: 'Começar' }).click()

  await expect(page.getByTestId('hand').getByRole('button')).toHaveCount(7)
  await expect(bia.getByTestId('hand').getByRole('button')).toHaveCount(7)
  await expect(tv.getByTestId('hand')).toHaveCount(0)
  await expect(tv.getByTestId('tv-seats')).toContainText('7')
  await expect(page.getByTestId('oito-turn')).toHaveText('Sua vez!')
  await expect(bia.getByTestId('oito-turn')).toHaveText('Vez de teste')

  // compra uma e passa: a vez vai para a Bia
  await page.getByRole('button', { name: 'Comprar' }).click()
  await expect(page.getByTestId('hand').getByRole('button')).toHaveCount(8)
  await page.getByRole('button', { name: 'Passar' }).click()
  await expect(bia.getByTestId('oito-turn')).toHaveText('Sua vez!')
  await expect(tv.getByTestId('tv-last')).toHaveText('teste passou')
  // a Bia sai: sozinho não dá para jogar, a partida acaba
  await bia.getByRole('button', { name: 'Sair' }).click()
  await expect(page.getByRole('button', { name: 'Jogar outra' })).toBeVisible()
  await end()
})
