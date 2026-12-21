import type { RemoteKey } from './keymap'
import { refreshMe, setMe } from './auth'

export type Zone = { name: string; celsius: number }
export type Day = { date: string; onSec: number; lightSec: number }
export type Job = { at: string; actions: Action[] }
export type Action = 'pause' | 'sleep' | 'poweroff'
export type NowPlaying = { package: string; app: string; title: string; playing: boolean }
export type State = {
  thermal: Zone[]
  mem: { totalMB: number; availableMB: number; swapTotalMB: number; swapUsedMB: number }
  cpu: number
  uptimeSec: number
  awake: boolean
  schedule: Job | null
  today: Day
  nowPlaying: NowPlaying
  serverTime: string
}
export type Settings = {
  lightHistory: boolean
  idle: { enabled: boolean; minutes: number; warnSeconds: number; keepIfPlaying: boolean; keepIfPanel: boolean }
  duckdns: { domain: string; token?: string; hasToken: boolean }
  thermal: { enabled: boolean; limitC: number; noReplySeconds: number; reAlertDeltaC: number; reAlertMinutes: number; dnd: boolean }
}
export type Proc = { pid: number; name: string; rssMB: number }

async function req<T>(method: string, url: string, body?: unknown): Promise<T> {
  const r = await fetch(url, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  if (r.status === 401) { setMe(null); refreshMe() }
  if (!r.ok) throw new Error((await r.text()) || `HTTP ${r.status}`)
  return (r.status === 204 ? undefined : await r.json()) as T
}

export type CertStatus = { domain?: string; active: boolean; notAfter?: string; ip?: string; lastError?: string; busy: boolean }

export type Threat = { package: string; name: string; kind: 'malware' | 'vendor' | 'optional'; why: string; default: boolean; installed: boolean; active: boolean }

export type ManagedApp = { package: string; label: string; system: boolean; enabled: boolean; locked: boolean }
export type StoreHit = { package: string; name: string; summary: string; icon: string }

export type AppInfo = { package: string; label: string; score: number }

export const api = {
  cert: () => req<CertStatus>('GET', '/api/cert'),
  renewCert: () => req<void>('POST', '/api/cert/renew'),
  exorcism: () => req<Threat[]>('GET', '/api/exorcism'),
  exorcise: (packages: string[], disable: boolean) => req<{ failed: string[]; status: Threat[] }>('POST', '/api/exorcism', { packages, disable }),
  manageApps: () => req<ManagedApp[]>('GET', '/api/apps/manage'),
  appVersion: (pkg: string) => req<{ version: string }>('GET', `/api/apps/${encodeURIComponent(pkg)}/version`),
  appDo: (pkg: string, action: string, system: boolean) => req<void>('POST', `/api/apps/${encodeURIComponent(pkg)}/do`, { action, system }),
  async uploadApk(f: File) {
    const r = await fetch('/api/apps/upload', { method: 'POST', body: f, headers: { 'Content-Type': 'application/vnd.android.package-archive' } })
    if (!r.ok) throw new Error((await r.text()).trim() || `HTTP ${r.status}`)
  },
  storeSearch: (q: string) => req<StoreHit[]>('GET', `/api/store/search?q=${encodeURIComponent(q)}`),
  storeInstall: (pkg: string) => req<{ version: string }>('POST', '/api/store/install', { package: pkg }),
  apps: () => req<AppInfo[]>('GET', '/api/apps'),
  openApp: (pkg: string) => req<void>('POST', `/api/apps/${encodeURIComponent(pkg)}/open`),
  action: (name: string) => req<void>('POST', '/api/action', { name }),
  state: (qs = '') => req<State>('GET', `/api/state${qs ? '?' + qs : ''}`),
  settings: () => req<Settings>('GET', '/api/settings'),
  saveSettings: (v: Settings) => req<Settings>('PUT', '/api/settings', v),
  procs: () => req<Proc[]>('GET', '/api/procs'),
  stats: (days = 7) => req<Day[]>('GET', `/api/stats?days=${days}`),
  key: (key: RemoteKey) => req<void>('POST', '/api/input/key', { key }),
  text: (text: string) => req<void>('POST', '/api/input/text', { text }),
  schedule: (actions: Action[], inSeconds: number) => req<Job>('POST', '/api/schedule', { actions, inSeconds }),
  cancelSchedule: () => req<void>('DELETE', '/api/schedule'),
  /** Busca o print; devolve a imagem e se veio preta (DRM). */
  async preview(width = 640): Promise<{ blob: Blob; black: boolean }> {
    const r = await fetch(`/api/preview?w=${Math.round(width)}&t=${Date.now()}`)
    if (!r.ok) throw new Error(`HTTP ${r.status}`)
    return { blob: await r.blob(), black: r.headers.get('X-Black') === 'true' }
  },
}
