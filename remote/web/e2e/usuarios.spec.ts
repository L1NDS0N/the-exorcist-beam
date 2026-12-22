import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'

const NOVO = `e2e${Date.now() % 100000}`

test.beforeEach(async ({ page }) => {
  await ensureLogin(page)
  await page.goto('/')
})

test('admin cria, bloqueia e exclui usuário pelo menu Usuários', async ({ page }) => {
  await page.getByRole('button', { name: /Usuários/ }).locator('visible=true').first().click()
  await expect(page.getByTestId('users-list')).toBeVisible()

  const form = page.getByTestId('new-user')
  await form.getByLabel('Nome do novo usuário').fill(NOVO)
  await form.getByLabel('Senha do novo usuário').fill('segredo9')
  await form.getByRole('button', { name: 'Criar usuário' }).click()
  const row = page.getByTestId(`user-${NOVO}`)
  await expect(row).toBeVisible()

  await page.getByTestId(`block-${NOVO}`).click()
  await expect(row).toContainText('bloqueado')
  expect((await page.request.post('/api/auth/login', { data: { name: NOVO, password: 'segredo9' } })).ok()).toBe(false)
  await ensureLogin(page)
  await page.getByTestId(`block-${NOVO}`).click()
  await expect(row).not.toContainText('bloqueado')

  page.once('dialog', (d) => d.accept())
  await page.getByTestId(`delete-${NOVO}`).click()
  await expect(row).toHaveCount(0)

  await page.getByRole('button', { name: 'Acessos', exact: true }).click()
  await expect(page.getByTestId('history-list')).toBeVisible()
  await page.getByRole('button', { name: 'Online', exact: true }).click()
  await expect(page.getByTestId('sessions-list')).toBeVisible()
})
