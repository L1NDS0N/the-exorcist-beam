import { createSignal } from 'solid-js'

export type Role = 'admin' | 'user'
export type UserInfo = { name: string; role: Role; qr: boolean; email?: string; display?: string; picture?: string; google?: boolean; password?: boolean }

/** undefined = verificando; null = deslogado. */
export const [me, setMe] = createSignal<UserInfo | null | undefined>(undefined)
export const [needsSetup, setNeedsSetup] = createSignal(false)
/** Modo convidado ligado no projetor e valendo para esta conta: só controle, apps e mídia. O agente barra o resto. */
export const [guest, setGuest] = createSignal(false)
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
    const b = await r.json()
    setGuest(!!b.guest)
    setMe(b.user)
  } else {
    const b = await r.json().catch(() => ({}))
    setNeedsSetup(!!b.setup)
    setGoogleOn(!!b.google)
    setSignupOn(!!b.signup)
    setMe(null)
  }
}

export type PairRef = { secret?: string; code?: string }
export type DeviceInfo = { id: string; agent: string; created: string; lastSeen: string }

export type PairOption =
  | { kind: 'device'; user: UserInfo }
  | { kind: 'google' }
  | { kind: 'qr'; user: UserInfo }
  | { kind: 'password' }
  | { kind: 'signup' }

/**
 * Opcoes depois de ler o QR, na ordem: conta deste aparelho > Google > contas comuns
 * com QR > outra conta (senha) > criar conta. Administradores nunca aparecem na lista
 * sem senha (o agente ja os filtra; aqui e a segunda barreira).
 */
export function pairOptions(o: { device?: UserInfo | null; users: UserInfo[]; google: boolean; signup: boolean }): PairOption[] {
  const out: PairOption[] = []
  if (o.device) out.push({ kind: 'device', user: o.device })
  if (o.google) out.push({ kind: 'google' })
  for (const u of o.users) if (u.role !== 'admin' && u.qr && u.name !== o.device?.name) out.push({ kind: 'qr', user: u })
  out.push({ kind: 'password' })
  if (o.signup) out.push({ kind: 'signup' })
  return out
}

export const authApi = {
  /** Com a aprovacao de logins ligada, devolve o ID do pedido em vez de ja entrar. */
  login: (name: string, password: string) => call<{ id: string } | undefined>('POST', '/api/auth/login', { name, password }),
  loginStatus: (id: string) => call<{ status: string }>('GET', `/api/auth/login/${id}`),
  googleStart: () => call<{ id: string; code: string; url: string }>('POST', '/api/auth/google/start'),
  googleStatus: (id: string) => call<{ status: string; message?: string; name?: string; picture?: string }>('GET', `/api/auth/google/${id}`),
  logout: () => call<void>('POST', '/api/auth/logout'),
  pairStart: () => call<{ expiresAt: string }>('POST', '/api/auth/pair/start'),
  pairUsers: (p: PairRef) => call<{ users: UserInfo[]; setup: boolean; device?: UserInfo | null }>('POST', '/api/auth/pair/users', p),
  pairClaim: (p: PairRef, name: string, password = '') => call<void>('POST', '/api/auth/pair/claim', { ...p, name, password }),
  users: () => call<UserInfo[]>('GET', '/api/users'),
  addUser: (u: { name: string; password: string; role: Role; qr: boolean }) => call<void>('POST', '/api/users', u),
  updateUser: (name: string, role: Role, qr: boolean) => call<void>('PATCH', `/api/users/${encodeURIComponent(name)}`, { role, qr }),
  deleteUser: (name: string) => call<void>('DELETE', `/api/users/${encodeURIComponent(name)}`),
  devices: () => call<DeviceInfo[]>('GET', '/api/me/devices'),
  revokeDevice: (id: string) => call<void>('DELETE', `/api/me/devices/${id}`),
  changePassword: (current: string, password: string) => call<void>('POST', '/api/me/password', { current, password }),
}

/** Le o segredo do QR do endereco (#pair=...) e limpa a barra de endereco. */
export function takePairSecret(): string | null {
  const m = location.hash.match(/^#pair=([\w-]+)$/)
  if (!m) return null
  history.replaceState(null, '', location.pathname)
  return m[1]
}

/** O projetor aceita autocadastro (#69). */
export const [signupOn, setSignupOn] = createSignal(false)

export const signupApi = {
  /** device = logar este aparelho numa conta que ja existe (com a senha). */
  start: (name: string, password: string, device = false) =>
    call<{ id: string; expiresAt: string }>('POST', '/api/auth/signup/start', { name, password, device }),
  confirm: (p: { id?: string; code?: string; secret?: string }) => call<{ name: string }>('POST', '/api/auth/signup/confirm', p),
  cancel: (id: string) => call<void>('POST', '/api/auth/signup/cancel', { id }),
  log: () => call<{ enabled: boolean; log: { at: string; name: string; ip: string; mode: string; result: string }[] }>('GET', '/api/admin/signups'),
}

/** Le o segredo do QR de autocadastro (#signup=...) e limpa a barra de endereco. */
export function takeSignupSecret(): string | null {
  const m = location.hash.match(/^#signup=([\w-]+)$/)
  if (!m) return null
  history.replaceState(null, '', location.pathname)
  return m[1]
}

/** Extrai o segredo de um texto lido no QR (link completo ou so o segredo). */
export function signupSecretFrom(text: string): string | null {
  const m = text.match(/#signup=([\w-]+)/)
  return m ? m[1] : null
}

/** Ponte do app Android (remote/phone): leitor de QR embutido. */
type BeamBridge = { scanQr?: () => void }
export const beamApp = (): BeamBridge | undefined => (globalThis as unknown as { BeamApp?: BeamBridge }).BeamApp
