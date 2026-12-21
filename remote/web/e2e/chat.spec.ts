import { expect, test, type Browser, type BrowserContextOptions } from '@playwright/test'
import { ensureLogin } from './login'

const BIA = { name: 'bia', password: 'segredo2' }

/** Segunda pessoa, em outro navegador. */
async function openAsBia(browser: Browser, options: BrowserContextOptions) {
  const ctx = await browser.newContext(options)
  const page = await ctx.newPage()
  expect((await page.request.post('/api/auth/login', { data: BIA })).status()).toBe(204)
  await page.goto('/')
  return page
}

test.beforeEach(async ({ page }) => {
  await ensureLogin(page)
  await page.request.post('/api/users', { data: { ...BIA, role: 'user', qr: true } }) // 400 se já existe
  await page.goto('/')
})

test('WebSocket sem login é recusado', async ({ playwright, baseURL }) => {
  const anon = await playwright.request.newContext({ baseURL })
  expect((await anon.get('/api/ws')).status()).toBe(401)
  await anon.dispose()
})

test('duas pessoas se veem online, conversam e uma vê a outra sair', async ({ page, browser, contextOptions }) => {
  const bia = await openAsBia(browser, contextOptions)
  const online = page.getByTestId('online')
  await expect(online).toHaveAccessibleName(/2 pessoas online/)
  await expect(bia.getByTestId('online')).toHaveAccessibleName(/2 pessoas online/)

  // com o chat fechado, a mensagem avisa e conta como não lida
  await bia.getByTestId('online').click()
  await expect(bia.getByTestId('online-list')).toContainText('teste')
  await bia.getByLabel('Mensagem', { exact: true }).fill('bora ver um filme?')
  await bia.getByRole('button', { name: 'Enviar' }).click()
  await expect(page.getByTestId('unread')).toHaveText('1')
  await expect(page.getByText('bia: bora ver um filme?')).toBeVisible()

  await online.click()
  await expect(page.getByTestId('unread')).toHaveCount(0)
  const log = page.getByTestId('chat-log')
  await expect(log).toContainText('bora ver um filme?')
  await page.getByRole('button', { name: 'Pausa aí' }).click()
  await expect(bia.getByTestId('chat-log')).toContainText('⏸️')
  await expect(page.getByTestId('online-list')).toContainText('bia')

  await bia.context().close()
  await expect(page.getByTestId('online-list')).not.toContainText('bia')
  await expect(online).toHaveAccessibleName(/1 pessoa online/)
})

test('sem histórico: quem chega depois não vê o que foi dito', async ({ page, browser, contextOptions }) => {
  await page.getByTestId('online').click()
  await page.getByLabel('Mensagem', { exact: true }).fill('segredo de antes')
  await page.getByRole('button', { name: 'Enviar' }).click()
  await expect(page.getByTestId('chat-log')).toContainText('segredo de antes')
  const bia = await openAsBia(browser, contextOptions)
  await bia.getByTestId('online').click()
  await expect(bia.getByTestId('chat-log')).toContainText('não ficam guardadas')
  await expect(bia.getByTestId('chat-log')).not.toContainText('segredo de antes')
  await bia.context().close()
  await page.reload()
  await page.getByTestId('online').click()
  await expect(page.getByTestId('chat-log')).not.toContainText('segredo de antes')
})
