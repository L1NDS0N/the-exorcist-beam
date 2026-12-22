import { readFile } from 'node:fs/promises'
import { expect, test, type Page } from '@playwright/test'
import { ensureLogin } from './login'

type Settings = { telemetry: { enabled: boolean; seconds: number; disk: boolean } }
const settings = async (page: Page) => (await (await page.request.get('/api/settings')).json()) as Settings
const setTelemetry = async (page: Page, enabled: boolean) => {
  const v = await settings(page)
  await page.request.put('/api/settings', { data: { ...v, telemetry: { enabled, seconds: 10, disk: false } } })
}
const openHistory = async (page: Page) => {
  await page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: 'Monitor' }).click()
  await page.getByRole('group', { name: 'Seção do monitor' }).getByRole('button', { name: 'Histórico' }).click()
}

test.beforeEach(async ({ page }) => {
  await ensureLogin(page)
  await setTelemetry(page, false)
  await page.goto('/')
  await expect(page.getByTestId('now-title')).toBeVisible()
})
test.afterEach(async ({ page }) => { await setTelemetry(page, false) })

test('gravar, abrir o painel, os dados chegam e o lote some do projetor', async ({ page }) => {
  // abas dos outros testes também contam como navegadores; 15 leitores novos ocupam as vagas delas
  const helpers = Array.from({ length: 15 }, (_, i) => `e2e-${i}`)
  const batch = page.waitForResponse((r) => r.url().includes('/api/telemetry?'))
  await page.reload()
  await batch
  for (const c of helpers) await page.request.get(`/api/telemetry?client=${c}&since=0`)

  await openHistory(page)
  const ack = page.waitForResponse((r) => r.url().endsWith('/api/telemetry/ack') && r.status() === 204)
  await page.getByTestId('telemetry-start').click()
  await ack
  await expect(page.getByTestId('your-data')).toContainText(/[1-9]\d* medida/)
  await expect(page.getByTestId('telemetry-off')).toHaveCount(0)
  await setTelemetry(page, false)
  await page.reload() // busca o que tenha entrado até desligar
  await page.waitForResponse((r) => r.url().endsWith('/api/telemetry/ack') && r.status() === 204)

  for (const c of helpers) await page.request.post('/api/telemetry/ack', { data: { client: c, cursor: 1e15 } })
  const left = await (await page.request.get('/api/telemetry?client=e2e-0&since=0')).json()
  expect(left.samples).toEqual([]) // só fica vazio porque o navegador do painel também confirmou
})

/** Ontem à noite: três rodadas de 10 min na tela inicial e 100 min de vídeo que esquenta e gasta RAM. */
function demo() {
  const out = []
  const d = new Date()
  let t = Math.floor(new Date(d.getFullYear(), d.getMonth(), d.getDate() - 1, 17).getTime() / 1000)
  for (let round = 0; round < 3; round++) {
    for (let i = 0; i < 20; i++, t += 30) out.push({ t, c: 60, cpu: 10, ram: 520, swap: 120, on: true, play: false, app: 'com.spocky.projengmenu' })
    for (let i = 0; i < 200; i++, t += 30) out.push({ t, c: Math.min(90, 60 + i * 0.2), cpu: 45, ram: 400, swap: 200, on: true, play: true, app: 'io.github.aedev.flow' })
  }
  return out
}

test('histórico: importar, ler os gráficos, aproximar, exportar e apagar', async ({ page }) => {
  const samples = demo()
  await openHistory(page)
  await expect(page.getByTestId('telemetry-off')).toBeVisible()
  await page.getByTestId('import-file').setInputFiles({ name: 'h.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify({ kind: 'exorcist-beam-telemetria', version: 1, samples })) })
  await expect(page.getByTestId('your-data')).toContainText('660 medidas')

  await page.getByRole('group', { name: 'Período' }).getByRole('button', { name: '7 dias' }).click()
  await expect(page.getByTestId('app-usage')).toContainText('Flow')
  await expect(page.getByTestId('app-usage')).toContainText('4h59')
  await expect(page.getByTestId('light-heat')).toContainText('Total 5h29')
  await expect(page.getByTestId('findings')).toContainText('Depois de 1 h de vídeo, a temperatura sobe 23 °C')
  await expect(page.getByTestId('findings')).toContainText('Quando Flow abre, a RAM livre cai 120 MB')

  const temp = page.getByTestId('chart-temp')
  await expect(temp).toContainText('Alerta 85 °C')
  const plot = temp.getByRole('img')
  await plot.focus()
  await page.keyboard.press('ArrowRight')
  await expect(temp.getByTestId('chart-tip')).toContainText(/Máxima/)

  const range = page.getByTestId('range-label')
  const before = await range.textContent()
  await page.getByRole('button', { name: 'Aproximar' }).click()
  await expect(range).not.toHaveText(before!)
  const zoomed = await range.textContent()
  await plot.scrollIntoViewIfNeeded()
  const b = (await plot.boundingBox())!
  await page.mouse.move(b.x + b.width / 2, b.y + 60)
  await page.mouse.down()
  await page.mouse.move(b.x + b.width / 2 + 80, b.y + 60, { steps: 4 })
  await page.mouse.up()
  await expect(range).not.toHaveText(zoomed!) // arrastar anda no tempo

  // nada vaza para o lado da tela
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)

  const dl = page.waitForEvent('download')
  await page.getByTestId('your-data').getByRole('button', { name: 'JSON' }).click()
  const back = JSON.parse(await readFile((await (await dl).path())!, 'utf8'))
  expect(back.samples).toEqual(samples)

  page.on('dialog', (x) => x.accept())
  await page.getByTestId('your-data').getByRole('button', { name: 'Apagar' }).click()
  await expect(page.getByTestId('your-data')).toContainText('0 medidas')
  await expect(page.getByTestId('chart-temp')).toHaveCount(0)
})

test('admin liga e ajusta a gravação em Config', async ({ page }) => {
  await page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: 'Config' }).click()
  await page.getByRole('group', { name: 'Seção da configuração' }).getByRole('button', { name: 'Projetor', exact: true }).click()
  await page.getByRole('group', { name: 'Seção do projetor' }).getByRole('button', { name: 'Telemetria' }).click()
  const box = page.getByTestId('telemetry-enabled')
  await expect(box).toBeEnabled()
  await expect(box).not.toBeChecked()
  await box.click()
  await page.getByTestId('telemetry-every').selectOption('60')
  await expect.poll(async () => (await settings(page)).telemetry).toEqual({ enabled: true, seconds: 60, disk: false })
  await page.getByTestId('telemetry-disk').click()
  await expect.poll(async () => (await settings(page)).telemetry.disk).toBe(true)
  await box.click()
  await expect.poll(async () => (await settings(page)).telemetry.enabled).toBe(false)
})
