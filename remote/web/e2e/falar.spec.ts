import { expect, test } from '@playwright/test'
import { ensureLogin, loginAs } from './login'

test('usuário comum só vê "Falar no projetor" quando está liberado', async ({ page }) => {
  await ensureLogin(page)
  const user = { name: 'dora', password: 'segredo4' }
  await page.request.post('/api/users', { data: { ...user, role: 'user' } })
  const release = async (users: boolean) => {
    const v = await (await page.request.get('/api/settings')).json()
    expect((await page.request.put('/api/settings', { data: { ...v, talk: { users } } })).ok()).toBe(true)
  }
  const media = async () => {
    await page.goto('/')
    await page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: 'Espelho' }).click()
    await page.getByRole('button', { name: 'Enviar mídia' }).click()
    await expect(page.getByTestId('cast-file')).toBeAttached()
  }
  await release(false)
  await media()
  await expect(page.getByTestId('talk-hold')).toBeVisible() // admin sempre pode
  await loginAs(page, user)
  await media()
  await expect(page.getByTestId('talk-hold')).toHaveCount(0)
  await page.context().clearCookies()
  await ensureLogin(page)
  await release(true)
  await loginAs(page, user)
  await media()
  await expect(page.getByTestId('talk-hold')).toBeVisible()
  await page.context().clearCookies()
  await ensureLogin(page)
  await release(false)
})
