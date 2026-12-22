import { test } from '@playwright/test'
import { ensureLogin } from './login'

const OUT = '../../docs/ux/img/atual'
const nav = async (page: any, label: string) => {
  const b = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: label })
  await b.first().click()
  await page.waitForTimeout(900)
}

test('ux screenshots', async ({ page }, info) => {
  test.setTimeout(90_000)
  const d = info.project.name
  await ensureLogin(page)
  await page.goto('/')
  await page.waitForTimeout(1200)
  await page.screenshot({ path: `${OUT}/${d}-inicio.png`, fullPage: true })
  await nav(page, 'Espelho')
  await page.screenshot({ path: `${OUT}/${d}-espelho.png`, fullPage: true })
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  await page.waitForTimeout(900)
  await page.screenshot({ path: `${OUT}/${d}-midia-vazio.png`, fullPage: true })
  await page.getByTestId('cast-file').setInputFiles({ name: 'ferias.mp4', mimeType: 'video/mp4', buffer: Buffer.alloc(2048, 1) })
  await page.waitForTimeout(800)
  await page.route('**/api/cast', async (r) => {
    if (r.request().method() !== 'GET') return r.fallback()
    const res = await r.fetch(); const j = await res.json()
    j.status = { title: 'ferias.mp4', kind: 'video', playing: true, position: 83000, duration: 312000, speed: 1, boost: 600, eq: -1, presets: ['Graves', 'Voz', 'Rock'] }
    await r.fulfill({ json: j })
  })
  await page.waitForTimeout(3500)
  await page.screenshot({ path: `${OUT}/${d}-midia.png`, fullPage: true })
  for (const [l, f] of [['Monitor', 'monitor'], ['Apps', 'apps'], ['Jogos', 'jogos'], ['Config', 'config'], ['Usuários', 'usuarios']]) {
    await nav(page, l)
    await page.screenshot({ path: `${OUT}/${d}-${f}.png`, fullPage: true })
  }
  await page.getByRole('button', { name: /Abrir chats/ }).first().click()
  await page.waitForTimeout(900)
  await page.screenshot({ path: `${OUT}/${d}-chats.png`, fullPage: true })
  await page.getByRole('button', { name: /Conta de/ }).first().click()
  await page.getByRole('menuitem', { name: 'Perfil' }).click()
  await page.waitForTimeout(900)
  await page.screenshot({ path: `${OUT}/${d}-perfil.png`, fullPage: true })
})
