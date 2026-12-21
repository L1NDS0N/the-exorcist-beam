import { expect, type Page } from '@playwright/test'

export const ADMIN = { name: 'teste', password: 'segredo1' }

/** Le o codigo de 6 digitos que o agente simulado "mostrou" no projetor. */
export async function lastPairCode(page: Page): Promise<string> {
  const calls = (await (await page.request.get('/api/debug/calls')).json()) as string[]
  const am = calls.filter((c) => c.startsWith('am start') && c.includes('--es code')).pop() ?? ''
  const m = am.match(/--es code (\d{6})/)
  expect(m, 'QR deveria ter sido mostrado').not.toBeNull()
  return m![1]
}

/** Garante sessao: cria o admin pelo QR no primeiro uso, senao entra com senha. */
export async function ensureLogin(page: Page) {
  const me = await page.request.get('/api/auth/me')
  if (me.ok()) return
  const { setup } = await me.json()
  if (setup) {
    await page.request.post('/api/auth/pair/start')
    const code = await lastPairCode(page)
    const r = await page.request.post('/api/auth/pair/claim', { data: { code, name: ADMIN.name, password: ADMIN.password } })
    expect(r.status()).toBe(204)
  } else {
    const r = await page.request.post('/api/auth/login', { data: ADMIN })
    expect(r.status()).toBe(204)
  }
}
