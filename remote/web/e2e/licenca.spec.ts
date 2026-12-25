import { expect, test, type Page } from '@playwright/test'
import { ensureLogin } from './login'

type Mock = { enabled: boolean; supporter: boolean; days: number; snoozed: boolean }
const free: Mock = { enabled: true, supporter: false, days: 30, snoozed: false }

/** O agente simulado começa com 0 dias e guarda a compra entre os testes: aqui o painel vê um projetor com 30 dias. */
const as = (page: Page, l: Mock) => page.route('**/api/license', (r) => r.request().method() === 'GET' ? r.fulfill({ json: l }) : r.continue())

const openPanel = async (page: Page) => {
  await page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: 'Config' }).click()
  await page.getByRole('group', { name: 'Seção da configuração' }).getByRole('button', { name: 'Painel', exact: true }).click()
}

/** App da loja de mentira: devolve a compra que o agente simulado assinou. */
const fakeStore = (page: Page, p: { data: string; signature: string }) => page.addInitScript((p) => {
  const w = window as unknown as Record<string, unknown> & { onBeamPlay(n: unknown): void; doneWith: string[] }
  w.doneWith = []
  w.BeamPlay = {
    check: () => setTimeout(() => w.onBeamPlay({ price: 'R$ 7,00' })),
    buy: () => setTimeout(() => w.onBeamPlay({ purchase: { ...p, confirmed: false } })),
    done: (d: string) => w.doneWith.push(d),
  }
}, p)

test.beforeEach(async ({ page }) => { await ensureLogin(page) })

test('lembrete aparece uma vez por dia, não bloqueia e leva para a loja', async ({ page }) => {
  await as(page, free)
  await page.goto('/')
  const note = page.getByTestId('support-note')
  await expect(note).toContainText('de graça há 30 dias')
  await expect(note.getByRole('link', { name: 'Ver na Google Play' })).toHaveAttribute('href', /play\.google\.com\/store\/apps\/details\?id=io\.exorcist\.beam$/)
  await expect(page.getByTestId('now-title')).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0)
  await note.getByRole('button', { name: 'Agora não' }).click()
  await expect(note).toHaveCount(0)
  await page.reload()
  await expect(page.getByTestId('now-title')).toBeVisible()
  await openPanel(page) // a licença já carregou e o lembrete não voltou
  await expect(page.getByTestId('license-card')).toBeVisible()
  await expect(note).toHaveCount(0)
})

test('sem loja configurada nada aparece', async ({ page }) => {
  await as(page, { ...free, enabled: false })
  await page.goto('/')
  await openPanel(page)
  await expect(page.getByRole('heading', { name: 'App e notificações' })).toBeVisible()
  await expect(page.getByTestId('license-card')).toHaveCount(0)
  await expect(page.getByTestId('support-note')).toHaveCount(0)
})

test('compra recusada pelo projetor não é confirmada na loja', async ({ page }) => {
  await as(page, free)
  await fakeStore(page, { data: '{"packageName":"io.exorcist.beam","productId":"apoiador"}', signature: 'AAAA' })
  await page.goto('/')
  await page.getByTestId('support-note').getByRole('button', { name: 'Comprar licença por R$ 7,00' }).click()
  await expect(page.getByText('o Google Play não confirmou esta compra')).toBeVisible()
  expect(await page.evaluate(() => (window as unknown as { doneWith: string[] }).doneWith)).toEqual([])
  await expect(page.getByTestId('supporter')).toHaveCount(0)
})

test('compra pelo app fica guardada no projetor e vale em outro aparelho', async ({ page, browser }) => {
  const p = await (await page.request.get('/api/debug/purchase')).json()
  await as(page, free)
  await fakeStore(page, p)
  await page.goto('/')
  await page.getByTestId('support-note').getByRole('button', { name: 'Comprar licença por R$ 7,00' }).click()
  await expect(page.getByTestId('supporter')).toBeVisible()
  await expect(page.getByTestId('support-note')).toHaveCount(0)
  expect(await page.evaluate(() => (window as unknown as { doneWith: string[] }).doneWith)).toEqual([p.data])

  // outro navegador, sem mocks: lê o que o projetor guardou
  const other = await browser.newContext({ storageState: await page.context().storageState(), viewport: page.viewportSize(), serviceWorkers: 'block' })
  const pg = await other.newPage()
  expect(await (await pg.request.get('/api/license')).json()).toMatchObject({ enabled: true, supporter: true })
  await pg.goto('/')
  await expect(pg.getByTestId('supporter')).toBeVisible()
  await openPanel(pg)
  await expect(pg.getByTestId('license-card')).toContainText('tem a licença de apoiador')
  expect(await pg.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0)
  await other.close()
})

test('administrador adia o lembrete por 30 dias e o projetor lembra', async ({ page }) => {
  await as(page, free)
  await page.goto('/')
  await page.getByTestId('support-note').getByRole('button', { name: 'Lembrar em 30 dias' }).click()
  await expect(page.getByTestId('support-note')).toHaveCount(0)
  expect(await (await page.request.get('/api/license')).json()).toMatchObject({ snoozed: true })
})
