import { createSignal } from 'solid-js'

export type Role = 'admin' | 'user'
export type UserInfo = { name: string; role: Role; qr: boolean; email?: string; display?: string; picture?: string; google?: boolean; password?: boolean }

/** undefined = verificando; null = deslogado. */
export const [me, setMe] = createSignal<UserInfo | null | undefined>(undefined)
export const [needsSetup, setNeedsSetup] = createSignal(false)
/** Modo convidado ligado no projetor e valendo para esta conta: só controle, apps e mídia. O agente barra o resto. */
export const [guest, setGuest] = createSignal(false)
/** Esta conta pode falar no projetor (administrador, ou liberado para todos na Config). O agente confere de novo. */
export const [mayTalk, setMayTalk] = createSignal(false)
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
    setMayTalk(!!b.talk)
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

/** Resposta do login: entrou, espera Autorizar no projetor, ou falta o QR/codigo (aparelho novo). */
export type LoginResult = { kind: 'ok' } | { kind: 'approval'; id: string } | { kind: 'pair' }

/** Traduz a resposta HTTP do login (204 / 202 / 428). Outros codigos viram erro. */
export async function loginResult(r: Response): Promise<LoginResult> {
  if (r.status === 204) return { kind: 'ok' }
  if (r.status === 202) return { kind: 'approval', id: (await r.json()).id }
  if (r.status === 428) return { kind: 'pair' }
  throw new Error((await r.text()).trim() || `HTTP ${r.status}`)
}

/** Conta lembrada neste aparelho (ja passou pelo QR aqui): so essas aparecem na tela de entrada. */
export type DeviceAccount = { name: string; display?: string; picture?: string; google?: boolean; password?: boolean }

/**
 * Opcoes da tela de entrada: as contas deste aparelho (nunca outras) e "Outra conta", em que a
 * pessoa digita o nome. Contas so com Google nao pedem senha (vao pelo Google).
 */
export function entryOptions(accounts: DeviceAccount[]): ({ kind: 'account'; account: DeviceAccount } | { kind: 'other' })[] {
  return [...accounts.map((account) => ({ kind: 'account' as const, account })), { kind: 'other' as const }]
}

export const authApi = {
  /** Com a aprovacao de logins ligada, devolve o ID do pedido em vez de ja entrar. */
  /** Nome + senha; com ref, leva junto o QR/codigo do projetor (2o fator). */
  login: async (name: string, password: string, ref: PairRef = {}) =>
    loginResult(await fetch('/api/auth/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...ref, name, password }) })),
  googlePair: (id: string, ref: PairRef) => call<void>('POST', `/api/auth/google/${id}/pair`, ref),
  deviceAccounts: () => call<DeviceAccount[]>('GET', '/api/auth/device'),
  forgetDevice: (name: string) => call<void>('DELETE', `/api/auth/device/${encodeURIComponent(name)}`),
  loginStatus: (id: string) => call<{ status: string }>('GET', `/api/auth/login/${id}`),
  googleStart: () => call<{ id: string; code: string; url: string }>('POST', '/api/auth/google/start'),
  googleStatus: (id: string) => call<{ status: string; message?: string; name?: string; picture?: string }>('GET', `/api/auth/google/${id}`),
  logout: () => call<void>('POST', '/api/auth/logout'),
  pairStart: () => call<{ expiresAt: string }>('POST', '/api/auth/pair/start'),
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
  enable: (enabled: boolean) => call<void>('POST', '/api/admin/signups', { enabled }),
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

/** Ponte do app Android (remote/phone): leitor de QR embutido e ditado do Android. */
type BeamBridge = { scanQr?: () => void; listen?: () => void }
export const beamApp = (): BeamBridge | undefined => (globalThis as unknown as { BeamApp?: BeamBridge }).BeamApp
