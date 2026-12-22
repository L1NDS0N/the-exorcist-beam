import { createSignal } from 'solid-js'

export type Role = 'admin' | 'user'
export type UserInfo = { name: string; role: Role; qr: boolean; email?: string; display?: string; picture?: string; google?: boolean; password?: boolean }

/** undefined = verificando; null = deslogado. */
export const [me, setMe] = createSignal<UserInfo | null | undefined>(undefined)
export const [needsSetup, setNeedsSetup] = createSignal(false)
/** O agente tem login com Google configurado. */
export const [googleOn, setGoogleOn] = createSignal(false)

async function call<T>(method: string, url: string, body?: unknown): Promise<T> {
  const r = await fetch(url, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!r.ok) throw new Error((await r.text()).trim() || `HTTP ${r.status}`)
  return (r.status === 204 || r.status === 201 ? undefined : await r.json()) as T
}

export async function refreshMe() {
  const r = await fetch('/api/auth/me')
  if (r.ok) {
    setMe((await r.json()).user)
  } else {
    const b = await r.json().catch(() => ({}))
    setNeedsSetup(!!b.setup)
    setGoogleOn(!!b.google)
    setMe(null)
  }
}

export type PairRef = { secret?: string; code?: string }

export const authApi = {
  /** Com a aprovacao de logins ligada, devolve o ID do pedido em vez de ja entrar. */
  login: (name: string, password: string) => call<{ id: string } | undefined>('POST', '/api/auth/login', { name, password }),
  loginStatus: (id: string) => call<{ status: string }>('GET', `/api/auth/login/${id}`),
  googleStart: () => call<{ id: string; code: string; url: string }>('POST', '/api/auth/google/start'),
  googleStatus: (id: string) => call<{ status: string; message?: string; name?: string; picture?: string }>('GET', `/api/auth/google/${id}`),
  logout: () => call<void>('POST', '/api/auth/logout'),
  pairStart: () => call<{ expiresAt: string }>('POST', '/api/auth/pair/start'),
  pairUsers: (p: PairRef) => call<{ users: UserInfo[]; setup: boolean }>('POST', '/api/auth/pair/users', p),
  pairClaim: (p: PairRef, name: string, password = '') => call<void>('POST', '/api/auth/pair/claim', { ...p, name, password }),
  users: () => call<UserInfo[]>('GET', '/api/users'),
  addUser: (u: { name: string; password: string; role: Role; qr: boolean }) => call<void>('POST', '/api/users', u),
  updateUser: (name: string, role: Role, qr: boolean) => call<void>('PATCH', `/api/users/${encodeURIComponent(name)}`, { role, qr }),
  deleteUser: (name: string) => call<void>('DELETE', `/api/users/${encodeURIComponent(name)}`),
  changePassword: (current: string, password: string) => call<void>('POST', '/api/me/password', { current, password }),
}

/** Le o segredo do QR do endereco (#pair=...) e limpa a barra de endereco. */
export function takePairSecret(): string | null {
  const m = location.hash.match(/^#pair=([\w-]+)$/)
  if (!m) return null
  history.replaceState(null, '', location.pathname)
  return m[1]
}
