import { req } from './api'
import type { Role, UserInfo } from './auth'

/** Gerenciamento de usuarios (so admin): /api/admin/*. */
export type AdminUser = UserInfo & { blocked: boolean; root: boolean; sessions: number; created: string }
export type OnlineUser = { name: string; device: string; picture?: string; since: string }
export type SessionInfo = { id: string; user: string; created: string; lastSeen: string; agent: string }
export type Access = { user: string; time: string; agent: string; method: string }

const u = (name: string) => `/api/admin/users/${encodeURIComponent(name)}`
export const usersApi = {
  list: () => req<AdminUser[]>('GET', '/api/admin/users'),
  create: (b: { name: string; password: string; role: Role }) => req<void>('POST', '/api/admin/users', b),
  remove: (name: string) => req<void>('DELETE', u(name)),
  block: (name: string, blocked: boolean) => req<void>('POST', `${u(name)}/block`, { blocked }),
  disconnect: (name: string) => req<{ revoked: number }>('POST', `${u(name)}/disconnect`),
  online: () => req<OnlineUser[]>('GET', '/api/admin/online'),
  sessions: () => req<SessionInfo[]>('GET', '/api/admin/sessions'),
  revoke: (id: string) => req<void>('DELETE', `/api/admin/sessions/${encodeURIComponent(id)}`),
  history: () => req<Access[]>('GET', '/api/admin/history'),
}

/** O root nao pode ser excluido nem bloqueado; ninguem exclui a si mesmo. */
export const canDelete = (x: AdminUser, self?: string) => !x.root && x.name !== self
export const canBlock = (x: AdminUser, self?: string) => !x.root && x.name !== self

/** Navegador e sistema resumidos a partir do user agent ("Chrome · Android"). */
export function shortAgent(ua: string): string {
  if (!ua) return 'desconhecido'
  const b = /Edg\//.test(ua) ? 'Edge' : /OPR\//.test(ua) ? 'Opera' : /Firefox\//.test(ua) ? 'Firefox'
    : /Chrome\//.test(ua) ? 'Chrome' : /Safari\//.test(ua) ? 'Safari' : ''
  const o = /Android/.test(ua) ? 'Android' : /iPhone|iPad/.test(ua) ? 'iOS' : /Windows/.test(ua) ? 'Windows'
    : /Mac OS X/.test(ua) ? 'macOS' : /Linux/.test(ua) ? 'Linux' : ''
  const s = [b, o].filter(Boolean).join(' · ')
  return s || (ua.length > 40 ? ua.slice(0, 40) + '…' : ua)
}

const methods: Record<string, string> = { senha: 'Senha', qr: 'QR', google: 'Google' }
export const methodLabel = (m: string) => methods[m] ?? m

/** Data/hora curta em pt-BR. */
export const when = (iso: string) => new Date(iso).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
