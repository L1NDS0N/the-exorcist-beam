import { expect, type BrowserContext, type Page } from '@playwright/test'

export const ADMIN = { name: 'teste', password: 'segredo1' }
type User = { name: string; password: string }

/** Lê o código de 6 dígitos que o agente simulado "mostrou" no projetor. */
export async function lastPairCode(page: Page): Promise<string> {
  const calls = (await (await page.request.get('/api/debug/calls')).json()) as string[]
  const am = calls.filter((c) => c.startsWith('am start') && c.includes('--es code')).pop() ?? ''
  const m = am.match(/--es code (\d{6})/)
  expect(m, 'QR deveria ter sido mostrado').not.toBeNull()
  return m![1]
}

/** Pede o código no projetor; o agente aceita um pedido a cada poucos segundos. */
export async function pairCode(page: Page): Promise<string> {
  await expect(async () => {
    expect((await page.request.post('/api/auth/pair/start')).ok()).toBe(true)
  }).toPass({ timeout: 10_000, intervals: [500] })
  return lastPairCode(page)
}

// Cookies de cada conta: o "aparelho" já conhecido entra só com a senha, sem gastar um código por teste.
const known = new Map<string, Awaited<ReturnType<BrowserContext['cookies']>>>()

/** Entra como `user` neste contexto: só a senha se o aparelho já é conhecido, senão senha + código do projetor. */
export async function loginAs(page: Page, user: User) {
  const jar = known.get(user.name)
  if (jar) await page.context().addCookies(jar)
  let r = await page.request.post('/api/auth/login', { data: user })
  if (r.status() === 428) r = await page.request.post('/api/auth/login', { data: { ...user, code: await pairCode(page) } })
  expect(r.status()).toBe(204)
  known.set(user.name, await page.context().cookies())
}

/** Garante sessão: cria o admin pelo QR no primeiro uso, senão entra com senha. */
export async function ensureLogin(page: Page) {
  const me = await page.request.get('/api/auth/me')
  if (me.ok()) return
  if (!(await me.json()).setup) return loginAs(page, ADMIN)
  const r = await page.request.post('/api/auth/pair/claim', { data: { ...ADMIN, code: await pairCode(page) } })
  expect(r.status()).toBe(204)
  known.set(ADMIN.name, await page.context().cookies())
}
