import { test, type Page } from '@playwright/test'
import { openPage } from './menu'
import { ensureLogin } from './login'
import { endRooms } from './sala'

test('telas', async ({ page, isMobile }) => {
  test.setTimeout(120_000)
  const shot = async (p: Page, n: string, full = true) => { await p.waitForTimeout(700); await p.screenshot({ path: `telas/${isMobile ? 'celular' : 'pc'}-${n}.png`, fullPage: full }) }
  await ensureLogin(page)
  await endRooms(page)
  await page.goto('/')
  await page.getByTestId('now-title').waitFor()
  await shot(page, '01-inicio')
  await page.getByRole('button', { name: 'Opções da prévia' }).click(); await shot(page, '02-previa', false); await page.keyboard.press('Escape')
  if (isMobile) { await page.getByRole('button', { name: 'Mais', exact: true }).last().click(); await shot(page, '03-mais', false); await page.keyboard.press('Escape') }
  await openPage(page, 'Espelho'); await page.getByRole('button', { name: 'Ao vivo', exact: true }).click(); await shot(page, '04-aovivo')
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  for (const u of ['https://exemplo.com/a.mp4', 'https://exemplo.com/musica.mp3']) await page.request.post('/api/cast/link', { data: { url: u, play: false } })
  await page.route('**/api/cast', async (r) => { const j = await (await r.fetch()).json(); j.status = { title: 'Férias na praia', kind: 'video', playing: true, position: 30000, duration: 120000, speed: 1, boost: 0, eq: -1, presets: ['Rock'] }; await r.fulfill({ json: j }) })
  await page.waitForTimeout(2200); await shot(page, '05-midia'); await page.unroute('**/api/cast')
  await openPage(page, 'Apps'); await page.getByTestId('managed-app').first().waitFor(); await shot(page, '06-apps')
  await page.getByTestId('managed-app').first().click(); await shot(page, '07-app', false); await page.keyboard.press('Escape')
  await openPage(page, 'Jogos'); await page.getByTestId('game-item').first().waitFor(); await shot(page, '08-jogos', false)
  await openPage(page, 'Monitor'); await shot(page, '09-monitor')
  await openPage(page, 'Config'); await shot(page, '10-config')
  await page.request.post('/api/admin/users', { data: { name: 'Bruna', password: 'segredo9', role: 'user' } })
  await openPage(page, 'Usuários'); await page.getByTestId('users-list').waitFor(); await shot(page, '11-usuarios')
  await page.getByRole('button', { name: 'Opções de Bruna' }).click(); await shot(page, '12-usuario-menu', false); await page.keyboard.press('Escape')
  await page.getByRole('button', { name: 'Novo usuário' }).click(); await shot(page, '13-novo', false); await page.keyboard.press('Escape')
  await page.request.delete('/api/admin/users/Bruna')
  await page.getByRole('button', { name: /Chat/ }).first().click(); await shot(page, '14-chats', false)
  await page.evaluate(() => { localStorage.removeItem('hy300.screenTab') })
})
