import { expect, test } from '@playwright/test'
import { ADMIN, ensureLogin, lastPairCode } from './login'

test('sem login mostra a tela de entrada e a API recusa', async ({ page }) => {
  expect((await page.request.get('/api/state')).status()).toBe(401)
  await page.goto('/')
  await expect(page.getByRole('button', { name: /Mostrar QR no projetor/ })).toBeVisible()
})

test('entrar pelo codigo do projetor', async ({ page }) => {
  await ensureLogin(page) // garante que o admin existe
  await page.request.post('/api/auth/logout')
  await page.goto('/')
  await page.getByRole('button', { name: /Mostrar QR no projetor/ }).click()
  await page.getByLabel('Código do projetor').fill(await lastPairCode(page))
  await page.getByRole('button', { name: new RegExp(ADMIN.name) }).click()
  await expect(page.getByTestId('now-title')).toBeVisible()
})

test('entrar com senha e sair', async ({ page }) => {
  await ensureLogin(page)
  await page.request.post('/api/auth/logout')
  await page.goto('/')
  await page.getByRole('button', { name: 'Entrar com senha' }).click()
  await page.getByLabel('Nome').fill(ADMIN.name)
  await page.getByLabel('Senha').fill(ADMIN.password)
  await page.getByRole('button', { name: 'Entrar', exact: true }).click()
  await expect(page.getByTestId('now-title')).toBeVisible()
})
