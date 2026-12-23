import { expect, test, type Browser, type BrowserContextOptions, type Page } from '@playwright/test'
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

/** Abre a página de Chats e a conversa (no celular a lista vem primeiro). */
async function openConv(page: Page, id = 'global') {
  await page.getByTestId('chat-button').click()
  await page.getByTestId(`conv-${id}`).click()
}

test('topo separado: botão de chat abre a página; avatar abre Perfil e Sair', async ({ page }) => {
  await page.getByTestId('user-button').click()
  const pop = page.getByTestId('user-popover')
  await expect(pop.getByRole('menuitem', { name: 'Perfil' })).toBeVisible()
  await expect(pop.getByRole('menuitem', { name: 'Sair' })).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(pop).toHaveCount(0)
  await page.getByTestId('chat-button').click()
  await expect(page.getByTestId('chats')).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0) // página, não modal
})

test('global: duas pessoas conversam, não lidas e histórico curto', async ({ page, browser, contextOptions }) => {
  const txt = `filme? ${Date.now()}`
  const bia = await openAsBia(browser, contextOptions)
  await openConv(bia)
  await bia.getByLabel('Mensagem', { exact: true }).fill(txt)
  await bia.getByRole('button', { name: 'Enviar' }).click()
  await expect(page.getByTestId('unread')).toHaveText('1')
  await openConv(page)
  await expect(page.getByTestId('unread')).toHaveCount(0)
  await expect(page.getByTestId('chat-log')).toContainText(txt)
  await page.getByRole('button', { name: 'Pausa aí' }).click()
  await expect(bia.getByTestId('chat-log')).toContainText('⏸️')
  await bia.context().close()
  // quem chega depois vê as últimas do global (guardadas só na memória do projetor)
  await page.reload()
  await openConv(page)
  await expect(page.getByTestId('chat-log')).toContainText(txt)
})

test('privado: só os dois leem', async ({ page, browser, contextOptions }) => {
  const txt = `segredo ${Date.now()}`
  await page.request.post('/api/users', { data: { name: 'caio', password: 'segredo3', role: 'user', qr: true } })
  const bia = await openAsBia(browser, contextOptions)
  await page.getByTestId('chat-button').click()
  await expect(page.getByTestId('conv-global')).toBeVisible() // count() não espera a página (lazy) montar
  // conversa já existe (outro projeto do teste) = abre; senão, inicia pelo seletor
  if (await page.getByTestId('conv-bia').count()) await page.getByTestId('conv-bia').click()
  else await page.getByTestId('new-dm').selectOption('bia')
  await page.getByLabel('Mensagem', { exact: true }).fill(txt)
  await page.getByRole('button', { name: 'Enviar' }).click()
  await expect(page.getByTestId('chat-log')).toContainText(txt)
  await bia.getByTestId('chat-button').click()
  await expect(bia.getByTestId('unread-teste')).toHaveText('1')
  await bia.getByTestId('conv-teste').click()
  await expect(bia.getByTestId('chat-log')).toContainText(txt)
  await bia.context().close()

  const ctx = await browser.newContext(contextOptions)
  const caio = await ctx.newPage()
  expect((await caio.request.post('/api/auth/login', { data: { name: 'caio', password: 'segredo3' } })).status()).toBe(204)
  await caio.goto('/')
  await openConv(caio)
  await expect(caio.getByTestId('conv-teste')).toHaveCount(0)
  await expect(caio.getByTestId('chat-log')).not.toContainText(txt)
  await ctx.close()
})

test('perfil: nome, foto por URL com prévia e validação', async ({ page }) => {
  await page.getByTestId('user-button').click()
  await page.getByRole('menuitem', { name: 'Perfil' }).click()
  await page.getByTestId('display').fill('Teste Admin')
  await page.getByRole('group', { name: 'Seções do perfil' }).getByRole('button', { name: 'Foto' }).click()
  await page.getByTestId('photo-url').fill('http://exemplo.com/a.gif')
  await expect(page.getByTestId('photo-error')).toBeVisible()
  await expect(page.getByTestId('save-profile')).toBeDisabled()
  await page.getByTestId('photo-url').fill('https://exemplo.invalid/a.webp')
  await page.getByTestId('save-profile').click()
  await expect(page.getByText('Perfil salvo')).toBeVisible()
  const me = await (await page.request.get('/api/auth/me')).json()
  expect(me.user.display).toBe('Teste Admin')
  expect(me.user.picture).toBe('https://exemplo.invalid/a.webp')
  await page.request.put('/api/me/profile', { data: { display: '', picture: '' } })
})
