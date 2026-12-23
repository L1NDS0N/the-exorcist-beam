import { createSignal } from 'solid-js'
import { api } from './api'
import { me } from './auth'
import { PROFILES, fitBands, type AudioProfileId } from './audio'

/**
 * Cenas: um toque junta ações que o painel já faz (som, volume, app, aviso e programação da luz).
 * Ficam só neste navegador, por usuário. Nunca desligam o aparelho.
 */
export type Scene = {
  id: string
  name: string
  emoji: string
  volume?: number
  sound?: AudioProfileId
  app?: { package: string; label: string }
  message?: string
  /** Minutos até pausar e apagar a luz. */
  off?: number
}

export const MAX_SCENES = 8
export const MAX_NAME = 14
export const OFF_TIMES = [15, 30, 60, 90, 120]
export const EMOJIS = ['🎬', '🎉', '🌙', '🎵', '🎮', '📺', '☕', '🧒', '🍿', '✨']
/** "Personalizado" fica de fora: depende das bandas ajustadas em Config. */
export const SOUNDS = PROFILES.filter((p) => p.id !== 'custom')

export const defaultScenes = (): Scene[] => [
  { id: 'cinema', name: 'Cinema', emoji: '🎬', volume: 60, sound: 'movie' },
  { id: 'festa', name: 'Festa', emoji: '🎉', volume: 80, sound: 'music', message: '🎉 A festa começou!' },
  { id: 'dormir', name: 'Dormir', emoji: '🌙', volume: 20, sound: 'night', off: 30 },
]

/** Lê o que foi salvo, descartando o que não serve; nada salvo = as três cenas prontas. */
export function normalizeScenes(raw: unknown): Scene[] {
  if (!Array.isArray(raw)) return defaultScenes()
  const out: Scene[] = []
  for (const x of raw as Partial<Scene>[]) {
    if (!x || typeof x !== 'object' || typeof x.id !== 'string' || typeof x.name !== 'string' || !x.name.trim() || out.some((s) => s.id === x.id)) continue
    const s: Scene = { id: x.id, name: x.name.trim().slice(0, MAX_NAME), emoji: EMOJIS.includes(x.emoji!) ? x.emoji! : '✨' }
    if (typeof x.volume === 'number' && x.volume >= 0 && x.volume <= 100) s.volume = Math.round(x.volume)
    if (SOUNDS.some((p) => p.id === x.sound)) s.sound = x.sound
    if (x.app && typeof x.app.package === 'string' && typeof x.app.label === 'string') s.app = { package: x.app.package, label: x.app.label }
    if (typeof x.message === 'string' && x.message.trim()) s.message = x.message.trim().slice(0, 120)
    if (OFF_TIMES.includes(x.off!)) s.off = x.off
    out.push(s)
  }
  return out.slice(0, MAX_SCENES)
}

const key = () => `hy300.scenes.${me()?.name ?? 'anon'}`
const [tick, setTick] = createSignal(0)
export function scenes(): Scene[] {
  tick()
  try { return normalizeScenes(JSON.parse(localStorage.getItem(key()) ?? 'null')) } catch { return defaultScenes() }
}
export function saveScenes(list: Scene[]) {
  try { localStorage.setItem(key(), JSON.stringify(list)) } catch { /* cota cheia: ignora */ }
  setTick((n) => n + 1)
}

/** O que a cena faz, em poucas palavras. O perfil de som só vale para administradores. */
export function describe(s: Scene, admin: boolean): string {
  return [
    s.volume !== undefined && `volume ${s.volume}%`,
    s.sound && admin && `som ${SOUNDS.find((p) => p.id === s.sound)?.label}`,
    s.app && `abre ${s.app.label}`,
    s.message && 'mostra um aviso',
    s.off && `apaga a luz em ${s.off} min`,
  ].filter(Boolean).join(' · ')
}

type Api = Pick<typeof api, 'audio' | 'setAudio' | 'voice' | 'openApp' | 'screenMessage' | 'schedule'>

/** Executa em ordem; um passo que falha não impede os outros. Devolve o que não deu certo. */
export async function runScene(s: Scene, admin: boolean, a: Api = api): Promise<string[]> {
  const failed: string[] = []
  const step = async (label: string, run: () => Promise<unknown>) => { try { await run() } catch { failed.push(label) } }
  if (s.sound && admin) await step('perfil de som', async () => {
    const cur = await a.audio()
    if (cur.audio.profile !== s.sound) await a.setAudio({ profile: s.sound!, bands: fitBands(cur.audio.bands, cur.bands.length), pre: cur.audio.pre })
  })
  if (s.volume !== undefined) await step('volume', () => a.voice(`volume ${s.volume}`))
  if (s.app) await step(s.app.label, () => a.openApp(s.app!.package))
  if (s.message) await step('aviso', () => a.screenMessage({ text: s.message!, ttl: 10, big: false, style: 'toast' }))
  if (s.off) await step('programação', () => a.schedule(['pause', 'sleep'], s.off! * 60))
  return failed
}
