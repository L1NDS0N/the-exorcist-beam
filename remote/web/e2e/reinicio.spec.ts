import { execFileSync, spawn, type ChildProcess } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { expect, test, type Browser, type BrowserContextOptions, type Page } from '@playwright/test'
import { ADMIN, pairCode } from './login'
import { openPage } from './menu'

// Agente só deste arquivo, com pasta de dados de verdade: grava pela tela, reinicia e confere em outro navegador.
const PORT = Number(process.env.PW_PORT ?? '8399') + 2
const BASE = `http://127.0.0.1:${PORT}`
const dir = mkdtempSync(join(tmpdir(), 'hy300-'))
const data = join(dir, 'dados')
const bin = join(dir, process.platform === 'win32' ? 'hy300d.exe' : 'hy300d')
let agent: ChildProcess | undefined

async function start() {
  agent = spawn(bin, ['-fake-device', '-data', data, '-addr', `127.0.0.1:${PORT}`, '-local', `127.0.0.1:${PORT + 1000}`], { stdio: 'ignore' })
  await expect.poll(() => fetch(`${BASE}/api/health`).then((r) => r.ok, () => false), { timeout: 10_000 }).toBe(true)
}
async function stop() {
  const p = agent
  agent = undefined
  if (!p || p.exitCode !== null) return
  await new Promise((done) => { p.once('exit', done); p.kill('SIGKILL') }) // como puxar da tomada
}

test.beforeAll(async () => {
  test.setTimeout(120_000)
  execFileSync('go', ['build', '-o', bin, './cmd/hy300d'], { cwd: '../agent', stdio: 'inherit' })
})
test.beforeEach(() => rmSync(data, { recursive: true, force: true }))
test.afterEach(stop)
test.afterAll(() => rmSync(dir, { recursive: true, force: true }))

const opts = (o: BrowserContextOptions) => ({ ...o, baseURL: BASE })
async function firstAdmin(browser: Browser, o: BrowserContextOptions) {
  const page = await (await browser.newContext(opts(o))).newPage()
  const r = await page.request.post('/api/auth/pair/claim', { data: { ...ADMIN, code: await pairCode(page) } })
  expect(r.status()).toBe(204)
  await page.goto('/')
  await expect(page.getByTestId('now-title')).toBeVisible()
  return page
}
/** A mesma pessoa em outro navegador: não herda nada do que está na memória da primeira tela. */
async function otherScreen(browser: Browser, o: BrowserContextOptions, from: Page) {
  const page = await (await browser.newContext({ ...opts(o), storageState: { cookies: await from.context().cookies(), origins: [] } })).newPage()
  await page.goto('/')
  await expect(page.getByTestId('now-title')).toBeVisible()
  return page
}
async function projectorTab(page: Page, name: string) {
  await openPage(page, 'Config')
  const main = page.getByRole('group', { name: 'Seção da configuração' }).getByRole('button', { name: 'Projetor', exact: true })
  const sub = page.getByRole('group', { name: 'Seção do projetor' }).getByRole('button', { name, exact: true })
  await expect(main.or(sub).first()).toBeVisible()
  if (!(await sub.isVisible())) await main.click()
  await sub.click()
}

test('duas telas de Config abertas: uma não desfaz o que a outra salvou', async ({ browser, contextOptions }) => {
  await start()
  const a = await firstAdmin(browser, contextOptions)
  const b = await otherScreen(browser, contextOptions, a)
  await projectorTab(a, 'Proteção')
  await expect(a.getByTestId('idle-minutes')).toHaveValue('5')
  await projectorTab(b, 'Falar')
  await b.getByTestId('talk-users').check()
  await expect(b.getByText('Salvo no projetor')).toBeVisible()
  await a.getByTestId('idle-minutes').fill('17') // esta tela carregou antes da mudança de b
  await a.getByTestId('idle-minutes').blur()
  await expect(a.getByText('Salvo no projetor')).toBeVisible()

  const c = await otherScreen(browser, contextOptions, a)
  await projectorTab(c, 'Falar')
  await expect(c.getByTestId('talk-users')).toBeChecked()
  await projectorTab(c, 'Proteção')
  await expect(c.getByTestId('idle-minutes')).toHaveValue('17')
  for (const p of [a, b, c]) await p.context().close()
})

test('o que foi gravado volta depois de reiniciar, e o chat segue na aba aberta', async ({ browser, contextOptions }) => {
  test.slow()
  await start()
  const a = await firstAdmin(browser, contextOptions)
  expect((await a.request.post('/api/users', { data: { name: 'bia', password: 'segredo2', role: 'user' } })).ok()).toBe(true)
  await projectorTab(a, 'Proteção')
  await a.getByTestId('idle-minutes').fill('17')
  await a.getByTestId('idle-minutes').blur()
  await expect(a.getByText('Salvo no projetor')).toBeVisible()
  expect((await a.request.post('/api/schedule', { data: { inSeconds: 3600, actions: ['pause'] } })).ok()).toBe(true)
  await a.getByTestId('chat-button').click()
  await a.getByTestId('conv-global').click()
  const say = async (p: Page, text: string) => {
    await p.getByLabel('Mensagem', { exact: true }).fill(text)
    await p.getByRole('button', { name: 'Enviar' }).click()
    await expect(p.getByTestId('chat-log')).toContainText(text)
  }
  await say(a, 'antes da queda')

  await stop()
  await start()

  const b = await otherScreen(browser, contextOptions, a) // a sessão também sobrevive
  await expect(b.getByTestId('schedule-pill')).toBeVisible()
  await openPage(b, 'Usuários')
  await expect(b.getByTestId('user-bia')).toBeVisible()
  await projectorTab(b, 'Proteção')
  await expect(b.getByTestId('idle-minutes')).toHaveValue('17')
  await b.getByTestId('chat-button').click()
  await b.getByTestId('conv-global').click()
  await say(b, 'depois da queda')
  await expect(a.getByTestId('chat-log')).toContainText('antes da queda')
  await expect(a.getByTestId('chat-log')).toContainText('depois da queda', { timeout: 20_000 }) // a aba reconecta sozinha
  for (const p of [a, b]) await p.context().close()
})

test('desligamento vencido com o projetor fora da tomada não dispara ao ligar', async ({ browser, contextOptions }) => {
  await start()
  const a = await firstAdmin(browser, contextOptions)
  expect((await a.request.post('/api/schedule', { data: { inSeconds: 3600, actions: ['poweroff'] } })).ok()).toBe(true)
  await stop()
  const file = join(data, 'schedule.json')
  const job = JSON.parse(readFileSync(file, 'utf8'))
  writeFileSync(file, JSON.stringify({ ...job, at: new Date(Date.now() - 3600_000).toISOString() }))
  await start()
  await expect.poll(async () => (await a.request.get('/api/schedule')).json()).toBeNull()
  const calls = (await (await a.request.get('/api/debug/calls')).json()) as string[]
  expect(calls.filter((c) => c.startsWith('reboot'))).toEqual([])
  await a.context().close()
})
