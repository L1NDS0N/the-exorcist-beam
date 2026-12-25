import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { endRooms, stranger } from './sala'

test.beforeEach(async ({ page }) => {
  page.on('dialog', (d) => d.accept())
  await ensureLogin(page)
  await page.goto('/')
  await endRooms(page)
})

test('sala: abrir pela aba Jogos, convidado entra por apelido, telão acompanha e a sala encerra', async ({ page, browser, contextOptions }) => {
  await page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: 'Jogos' }).click()
  // tocar num jogo abre a sala já com a ficha dele
  await page.getByTestId('game-item').filter({ has: page.getByText('Forca Assombrada', { exact: true }) }).click()
  await expect(page).toHaveURL(/\/sala\/[A-Z]{4}/)
  await expect(page.getByRole('dialog').getByRole('button', { name: 'Fechar' })).toBeVisible()
  await page.getByRole('dialog').getByRole('button', { name: 'Fechar' }).click()
  await expect(page).toHaveURL(/\/sala\/[A-Z]{4}$/)
  const code = page.url().slice(-4)
  await expect(page.getByTestId('players')).toContainText('teste (você)')

  const tv = await stranger(browser, { viewport: { width: 1024, height: 600 }, isMobile: false }, `/tv?sala=${code}`)
  await expect(tv.getByTestId('tv-code')).toHaveText(code)
  await expect(tv.getByRole('img', { name: 'QR para entrar na sala' })).toBeVisible()

  const guest = await stranger(browser, contextOptions, `/sala/${code.toLowerCase()}`)
  await guest.getByLabel('Seu apelido').fill('teste')
  await guest.getByRole('button', { name: 'Entrar no jogo' }).click()
  await expect(guest.getByRole('alert')).toContainText('já tem alguém')
  await guest.getByLabel('Seu apelido').fill('Vó Maria')
  await guest.getByRole('button', { name: 'Entrar no jogo' }).click()
  await expect(guest.getByTestId('players')).toContainText('Vó Maria (você)')
  await expect(guest.getByRole('button', { name: 'Encerrar a sala' })).toHaveCount(0) // só o anfitrião
  await expect(page.getByTestId('players')).toContainText('Vó Maria')
  await expect(tv.getByTestId('tv-players')).toContainText('Vó Maria')

  await guest.reload() // o cookie de convidado devolve o mesmo lugar
  await expect(guest.getByTestId('players').getByRole('listitem')).toHaveCount(2)
  expect((await guest.request.get('/api/state')).status()).toBe(401) // convidado não controla o projetor

  await page.getByRole('button', { name: 'Remover Vó Maria' }).click()
  await expect(guest.getByText('Você saiu da sala.')).toBeVisible()
  await expect(tv.getByTestId('tv-players')).not.toContainText('Vó Maria')

  await page.getByRole('button', { name: 'Encerrar a sala' }).click()
  await expect(page.getByText('A sala foi encerrada.')).toBeVisible()
  await expect(tv.getByText('A sala foi encerrada.')).toBeVisible()
  await expect(tv.getByText('Digite o código da sala')).toBeVisible({ timeout: 8000 })
  await guest.context().close()
  await tv.context().close()
})

test('telão logado acha a sala sozinho, e código errado avisa', async ({ page, context }) => {
  const tv = await context.newPage()
  await tv.goto('/tv')
  await expect(tv.getByText('Abra uma sala em')).toBeVisible()
  const { code } = await (await page.request.post('/api/games/rooms')).json()
  await expect(tv.getByTestId('tv-code')).toHaveText(code, { timeout: 8000 })
  await page.goto('/sala/ZZZZ')
  await expect(page.getByRole('alert')).toContainText('sala não encontrada')
  await page.getByLabel('Código da sala').fill(code.toLowerCase())
  await page.getByRole('button', { name: 'Entrar' }).click()
  await expect(page.getByTestId('players')).toContainText('teste (você)')
  await page.getByRole('button', { name: 'Encerrar a sala' }).click()
  await expect(page.getByText('A sala foi encerrada.')).toBeVisible()
})
