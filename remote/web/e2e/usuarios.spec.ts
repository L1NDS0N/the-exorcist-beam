import { expect, test } from '@playwright/test'
import { openPage } from './menu'
import { ensureLogin } from './login'

const NOVO = `e2e${Date.now() % 100000}`

test.beforeEach(async ({ page }) => {
  await ensureLogin(page)
  await page.goto('/')
})

test('admin cria, bloqueia e exclui usuário pelo menu Usuários', async ({ page }) => {
  await openPage(page, 'Usuários')
  await expect(page.getByTestId('users-list')).toBeVisible()

  await page.getByRole('button', { name: 'Novo usuário' }).click()
  const form = page.getByTestId('new-user')
  await form.getByLabel('Nome do novo usuário').fill(NOVO)
  await form.getByLabel('Senha do novo usuário').fill('segredo9')
  await form.getByRole('button', { name: 'Criar usuário' }).click()
  await expect(form).toHaveCount(0)
  const row = page.getByTestId(`user-${NOVO}`)
  await expect(row).toBeVisible()

  await row.getByRole('button', { name: `Opções de ${NOVO}` }).click()
  await page.getByTestId(`block-${NOVO}`).click()
  await expect(row).toContainText('bloqueado')
  expect((await page.request.post('/api/auth/login', { data: { name: NOVO, password: 'segredo9' } })).ok()).toBe(false)
  await ensureLogin(page)
  await page.getByTestId(`block-${NOVO}`).click()
  await expect(row).not.toContainText('bloqueado')

  page.once('dialog', (d) => d.accept())
  await page.getByTestId(`delete-${NOVO}`).click()
  await expect(row).toHaveCount(0)

  // o interruptor vale no agente, e não só na tela
  const enabled = async () => (await (await page.request.get('/api/admin/signups')).json()).enabled
  const signup = page.getByTestId('self-signup-toggle')
  await expect(signup).toBeChecked()
  await signup.click()
  await expect.poll(enabled).toBe(false)
  await expect(signup).toBeEnabled()
  await signup.click()
  await expect.poll(enabled).toBe(true)

  await page.getByRole('button', { name: 'Acessos', exact: true }).click()
  await expect(page.getByTestId('history-list')).toBeVisible()
  await page.getByRole('button', { name: 'Online', exact: true }).click()
  await expect(page.getByTestId('sessions-list')).toBeVisible()
})
