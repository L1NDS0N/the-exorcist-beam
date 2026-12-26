import { expect, test } from '@playwright/test'
import { ADMIN, ensureLogin, lastPairCode, pairCode } from './login'

test('sem login mostra a tela de entrada e a API recusa', async ({ page }) => {
  expect((await page.request.get('/api/state')).status()).toBe(401)
  await page.goto('/')
  await expect(page.getByText('Expulsando o malware do seu projetor')).toBeVisible()
  await expect(page.getByTestId('now-title')).toHaveCount(0)
})

test('aparelho novo: senha e depois o codigo do projetor', async ({ page, context }) => {
  await ensureLogin(page) // garante que o admin existe
  await context.clearCookies()
  await page.goto('/')
  await page.getByLabel('Nome da conta').fill(ADMIN.name)
  await page.getByLabel('Senha').fill(ADMIN.password)
  await page.getByRole('button', { name: 'Entrar', exact: true }).click()
  await expect(page.getByTestId('presence-step')).toBeVisible()
  const code = await pairCode(page) // pede de novo: vale o ultimo codigo mostrado
  await page.getByLabel('Código do projetor').fill(code)
  await expect(page.getByTestId('now-title').locator('visible=true').first()).toBeVisible()
})

test('entrar com senha e sair', async ({ page }) => {
  await ensureLogin(page)
  await page.request.post('/api/auth/logout')
  await page.goto('/')
  await page.getByRole('button', { name: ADMIN.name, exact: true }).click() // conta lembrada neste aparelho
  await page.getByLabel('Senha').fill(ADMIN.password)
  await page.getByRole('button', { name: 'Entrar', exact: true }).click()
  await expect(page.getByTestId('now-title')).toBeVisible()
})

test('entrar com Google pelo codigo (simulado): codigo, confirmacao e sessao', async ({ page, context }) => {
  await context.clearCookies()
  await page.goto('/')
  await page.getByRole('button', { name: 'Entrar com Google' }).click()
  await expect(page.getByTestId('google-code')).toHaveText('ABCD-EFGH')
  await expect(page.getByRole('link', { name: /google\.com\/device/ })).toBeVisible()
  // o Wi-Fi do celular oscila enquanto a pessoa está no site do Google: o código continua na tela
  let drops = 0
  await page.route(/api\/auth\/google\/(?!start)/, (r) => (drops++ < 1 ? r.abort() : r.fallback()))
  await expect.poll(() => drops, { timeout: 8000 }).toBeGreaterThan(1)
  await expect(page.getByTestId('google-msg')).toHaveCount(0)
  await expect(page.getByTestId('presence-step')).toBeVisible({ timeout: 15_000 }) // aparelho novo: o Google diz quem e, o codigo prova que esta na sala
  await page.getByLabel('Código do projetor').fill(await pairCode(page))
  await expect(page.getByTestId('now-title').locator('visible=true').first()).toBeVisible({ timeout: 15_000 })
})
