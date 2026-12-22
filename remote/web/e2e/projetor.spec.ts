import { expect, test, type APIRequestContext, type Page } from '@playwright/test'
import { ADMIN, ensureLogin } from './login'
import { LOCAL_PORT } from '../playwright.config'

// O que o app do projetor muda no servidor local (aba Servidor, #37) visto pelo painel.
const admin = (r: APIRequestContext, path: string, data: unknown) => r.post(`http://127.0.0.1:${LOCAL_PORT}/admin/${path}`, { data })

async function passwordLogin(page: Page) {
  await page.goto('/')
  await page.getByRole('button', { name: 'Entrar com senha' }).click()
  await page.getByLabel('Nome').fill(ADMIN.name)
  await page.getByLabel('Senha').fill(ADMIN.password)
  await page.getByRole('button', { name: 'Entrar', exact: true }).click()
}

test.afterEach(async ({ request }) => { await admin(request, 'server', { approveLogins: false, readOnly: false }) })

test('login por senha espera o Autorizar e depois entra', async ({ page }) => {
  await ensureLogin(page)
  await page.request.post('/api/auth/logout')
  await admin(page.request, 'server', { approveLogins: true })
  let answer = 'approval' // o projetor simulado autoriza na hora; aqui a resposta demora
  await page.route('**/api/auth/login/*', (r) => (answer === 'ok' ? r.continue() : r.fulfill({ json: { status: answer } })))
  await passwordLogin(page)
  await expect(page.getByTestId('login-approval')).toBeVisible()
  await page.reload() // fechar a aba nao perde o pedido
  await expect(page.getByTestId('login-approval')).toBeVisible()
  answer = 'ok'
  await expect(page.getByTestId('now-title')).toBeVisible()
})

test('login negado no projetor volta para a senha', async ({ page }) => {
  await ensureLogin(page)
  await page.request.post('/api/auth/logout')
  await admin(page.request, 'server', { approveLogins: true })
  await page.route('**/api/auth/login/*', (r) => r.fulfill({ json: { status: 'denied' } }))
  await passwordLogin(page)
  await expect(page.getByRole('alert')).toHaveText('O login foi negado no projetor.')
})

test('modo só-leitura avisa quem não é o root', async ({ page }) => {
  await ensureLogin(page)
  const user = { name: 'visita', password: 'segredo2' }
  await page.request.post('/api/users', { data: { ...user, role: 'user', qr: false } })
  await admin(page.request, 'server', { readOnly: true })
  await page.request.post('/api/auth/logout')
  expect((await page.request.post('/api/auth/login', { data: user })).status()).toBe(204)
  await page.goto('/')
  await page.getByRole('button', { name: 'Home', exact: true }).locator('visible=true').first().click()
  await expect(page.getByText(/Modo só-leitura/)).toBeVisible()
  await page.request.post('/api/auth/logout')
  await ensureLogin(page)
  await page.request.delete('/api/users/visita')
})
