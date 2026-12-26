import type { RemoteKey } from './keymap'
import { refreshMe, setMe } from './auth'
import type { ToolDef, ToolResult } from './assistant'
import type { Sample } from './telemetry'

export type Zone = { name: string; celsius: number }
export type Job = { at: string; actions: Action[] }
export type Action = 'pause' | 'sleep' | 'poweroff'
export type NowPlaying = { package: string; app: string; title: string; playing: boolean; session?: boolean; paused?: boolean; artist?: string }
export type State = {
  thermal: Zone[]
  mem: { totalMB: number; availableMB: number; swapTotalMB: number; swapUsedMB: number }
  cpu: number
  cores?: Core[]
  uptimeSec: number
  schedule: Job | null
  nowPlaying: NowPlaying
  serverTime: string
}
export type Settings = {
  idle: { enabled: boolean; minutes: number; warnSeconds: number; keepIfPlaying: boolean; keepIfPanel: boolean }
  duckdns: { domain: string; token?: string; hasToken: boolean }
  /** So leitura: muda no app do projetor. */
  server?: { port: number; https: string; readOnly: boolean; approveLogins: boolean }
  thermal: { enabled: boolean; limitC: number; noReplySeconds: number; reAlertDeltaC: number; reAlertMinutes: number; dnd: boolean }
  telemetry: { enabled: boolean; seconds: number; disk: boolean }
  /** Falar no projetor (#12): admins sempre; users libera os demais. */
  talk?: { users: boolean }
}
export type SettingsPatch = { [K in keyof Settings]?: Partial<Settings[K]> }
/** O que mudou de `old` para `next`, campo a campo. */
export function settingsPatch(old: Settings, next: Settings): SettingsPatch {
  const out: Record<string, Record<string, unknown>> = {}
  for (const [group, fields] of Object.entries(next)) {
    const was = (old as Record<string, object | undefined>)[group] as Record<string, unknown> | undefined
    const diff = Object.entries(fields as object).filter(([k, v]) => was?.[k] !== v)
    if (diff.length) out[group] = Object.fromEntries(diff)
  }
  return out as SettingsPatch
}
/** Nucleo do processador; mhz 0 = o kernel nao informa. */
export type Core = { id: number; online: boolean; pct: number; mhz: number; maxMhz: number }
/** rssMB conta o que ele divide com outros apps; pssMB so a parte dele (ausente = nao medido). */
export type Proc = { pid: number; name: string; rssMB: number; pssMB?: number; protected?: string }

/** Logs do aparelho: quanto cada grupo ocupa no /data. */
export type DevLogs = { groups: { id: string; label: string; bytes: number }[]; total: number; /** Dados do painel: só informa. */ app?: { id: string; label: string; bytes: number }[]; dataFree: number; dataTotal: number }

export async function req<T>(method: string, url: string, body?: unknown): Promise<T> {
  const r = await fetch(url, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  if (r.status === 401) { setMe(null); refreshMe() }
  if (!r.ok) throw new Error((await r.text()) || `HTTP ${r.status}`)
  return (r.status === 204 ? undefined : await r.json()) as T
}

export type { AudioProfile, AudioState } from './audio'
import type { AudioProfile, AudioState } from './audio'

export type ScreenMessage = { text: string; image?: string; sound?: string; ttl: number; big: boolean; style?: 'modal' | 'toast' }

export type CertStatus = { domain?: string; active: boolean; notAfter?: string; ip?: string; lastError?: string; busy: boolean }

export type Threat = { package: string; name: string; kind: 'malware' | 'vendor' | 'optional'; why: string; default: boolean; installed: boolean; active: boolean }

export type ManagedApp = { package: string; label: string; system: boolean; enabled: boolean; locked: boolean }
export type StoreHit = { package: string; name: string; summary: string; icon: string }

export type CastItem = { id: string; name: string; kind: 'video' | 'audio' | 'image' | 'web'; /** só nos arquivos enviados */ file?: string; thumb?: boolean }
export type PlayerStatus = { title: string; kind: string; playing: boolean; position: number; duration: number; speed: number; boost: number; eq: number; presets: string[] }
export type CastState = { queue: CastItem[]; current: number; /** passa sozinho para o próximo */ auto: boolean; status: PlayerStatus | null }

export type AppInfo = { package: string; label: string; score: number }

/** Espelho por ADB sem fio (#7). */
export type AdbMirrorStatus = { state: 'ocioso' | 'pareando' | 'conectando' | 'espelhando' | 'erro'; msg?: string; paired: boolean; phone?: string; apps?: string[] }

export const api = {
  adbMirror: () => req<AdbMirrorStatus>('GET', '/api/adbmirror'),
  adbMirrorPair: () => req<AdbMirrorStatus>('POST', '/api/adbmirror/pair'),
  adbMirrorStart: (quality = 'media', audio = true) => req<AdbMirrorStatus>('POST', '/api/adbmirror/start', { quality, audio }),
  adbMirrorApp: (app: string) => req<void>('POST', '/api/adbmirror/app', { app }),
  adbMirrorStop: () => req<AdbMirrorStatus>('POST', '/api/adbmirror/stop'),
  audio: () => req<AudioState>('GET', '/api/audio'),
  setAudio: (a: AudioProfile) => req<AudioState>('PUT', '/api/audio', a),
  adbMirrorForget: () => req<AdbMirrorStatus>('DELETE', '/api/adbmirror/phone'),
  screenMessage: (m: ScreenMessage) => req<{ id: string }>('POST', '/api/screen/message', m),
  screenMessageClose: () => req<void>('DELETE', '/api/screen/message'),
  soundSearch: (q: string) => req<{ sounds: { title: string; url: string }[] }>('GET', `/api/sounds/search?q=${encodeURIComponent(q)}`),
  phoneTicket: () => req<{ ticket: string; ttl: number }>('POST', '/api/phone/ticket'),
  assistantTools: () => req<ToolDef[]>('GET', '/api/assistant/tools'),
  assistantTool: (name: string, args: unknown) => req<ToolResult>('POST', '/api/assistant/tool', { name, args }),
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
  cast: () => req<CastState>('GET', '/api/cast'),
  async castUpload(f: File, play: boolean) {
    const r = await fetch(`/api/cast/upload?name=${encodeURIComponent(f.name)}${play ? '&play=1' : ''}`, { method: 'POST', body: f })
    if (!r.ok) throw new Error((await r.text()).trim() || `HTTP ${r.status}`)
    return await r.json() as CastItem
  },
  async castThumb(id: string, b: Blob) { await fetch(`/api/cast/${id}/photo`, { method: 'PUT', body: b }) },
  castLink: (url: string, play: boolean) => req<CastItem>('POST', '/api/cast/link', { url, play }),
  castPlay: (id: string, step: number) => req<CastItem>('POST', '/api/cast/play', { id, step }),
  castControl: (cmd: string, v: string) => req<void>('POST', '/api/cast/control', { cmd, v }),
  castAuto: (on: boolean) => req<void>('POST', '/api/cast/auto', { on }),
  castMove: (id: string, to: number) => req<void>('POST', '/api/cast/move', { id, to }),
  castRemove: (id: string) => req<void>('DELETE', `/api/cast/${id}`),
  apps: () => req<AppInfo[]>('GET', '/api/apps'),
  openApp: (pkg: string) => req<void>('POST', `/api/apps/${encodeURIComponent(pkg)}/open`),
  action: (name: string) => req<void>('POST', '/api/action', { name }),
  state: (qs = '') => req<State>('GET', `/api/state${qs ? '?' + qs : ''}`),
  settings: () => req<Settings>('GET', '/api/settings'),
  /** Só os campos que mudaram: o agente mantém o resto, que outra pessoa pode ter mudado. */
  saveSettings: (v: SettingsPatch) => req<Settings>('PUT', '/api/settings', v),
  procs: () => req<Proc[]>('GET', '/api/procs'),
  killProc: (pid: number) => req<void>('POST', `/api/admin/procs/${pid}/kill`),
  telemetry: (client: string, since: number) => req<{ samples: Sample[]; cursor: number }>('GET', `/api/telemetry?client=${client}&since=${since}`),
  telemetryAck: (client: string, cursor: number) => req<void>('POST', '/api/telemetry/ack', { client, cursor }),
  devLogs: () => req<DevLogs>('GET', '/api/logs'),
  clearDevLogs: (groups: string[]) => req<DevLogs>('POST', '/api/logs/clear', { groups }),
  key: (key: RemoteKey) => req<void>('POST', '/api/input/key', { key }),
  voice: (text: string) => req<{ done: string }>('POST', '/api/voice', { text }),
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
