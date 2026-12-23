import { createSignal } from 'solid-js'
import type { Reaction } from './games'
import { isOwn } from './ownmedia'

/**
 * Reações da sala (#68): toasts no telão e sons de meme do MyInstants.
 * O mp3 toca direto da URL deles, num único <audio> por vez: nada é baixado nem guardado.
 */

export const MYINSTANTS_CREDIT = 'Sons: MyInstants (myinstants.com), enviados pelos usuários do site'
export const MYINSTANTS_URL = 'https://www.myinstants.com'

/** Toasts empilhados: no máximo `max`, cada um some depois de `ttl` ms. */
export type Toast = Reaction & { key: number }
export function pushToast(list: Toast[], r: Reaction, key: number, max = 4): Toast[] {
  return [...list, { ...r, key }].slice(-max)
}

type Player = { src: string; volume: number; play(): Promise<void>; pause(): void; onended: ((e: never) => unknown) | null; onerror: ((e: never) => unknown) | null }
type Make = (src: string) => Player

/** Volume das reações: nunca mais alto que `cap`, mesmo com o telão no máximo. */
export const reactionVolume = (volume: number, cap = 0.6) => Math.max(0, Math.min(cap, volume * cap))

/**
 * Fila curta de sons: um por vez, até `max` esperando (o resto é descartado), e cada um
 * corta em `limitMs` (meme de 1 minuto não trava o telão).
 */
export class SoundQueue {
  private queue: string[] = []
  private cur: Player | null = null
  private timer: ReturnType<typeof setTimeout> | undefined
  private make: Make
  private volume: () => number
  private muted: () => boolean
  private max: number
  private limitMs: number
  constructor(make: Make, volume: () => number, muted: () => boolean, max = 3, limitMs = 8000) {
    this.make = make; this.volume = volume; this.muted = muted; this.max = max; this.limitMs = limitMs
  }
  push(url: string) {
    if (this.muted()) return
    if (this.queue.length >= this.max) return
    this.queue.push(url)
    if (!this.cur) this.next()
  }
  get pending() { return this.queue.length + (this.cur ? 1 : 0) }
  stop() {
    this.queue = []
    this.end()
  }
  private end() {
    clearTimeout(this.timer)
    if (this.cur) { this.cur.onended = this.cur.onerror = null; this.cur.pause(); this.cur.src = '' }
    this.cur = null
  }
  private next() {
    this.end()
    const url = this.queue.shift()
    if (!url || this.muted()) { this.queue = []; return }
    const a = this.make(url)
    this.cur = a
    a.volume = this.volume()
    a.onended = a.onerror = () => this.next()
    this.timer = setTimeout(() => this.next(), isOwn(url) ? 15500 : this.limitMs) // o do aparelho já vem cortado
    a.play().catch(() => this.next())
  }
}

const makeAudio = (src: string): HTMLAudioElement => { const a = new Audio(); a.preload = 'auto'; a.src = src; return a }

// mudo só dos sons de reação, lembrado neste telão
const MUTE = 'hy300.reacoes.mudo'
const [reactMuted, setReactMutedSignal] = createSignal(typeof localStorage !== 'undefined' && localStorage.getItem(MUTE) === '1')
export { reactMuted }
export function setReactMuted(v: boolean) {
  setReactMutedSignal(v)
  try { v ? localStorage.setItem(MUTE, '1') : localStorage.removeItem(MUTE) } catch { /* modo privado */ }
}

/** Fila do telão, criada sob demanda (o celular nunca precisa dela). */
export function tvQueue(volume: () => number, muted: () => boolean) {
  return new SoundQueue(makeAudio, () => reactionVolume(volume()), muted)
}

/** Prévia no celular: um som por vez; tocar outro para o anterior. */
let preview: HTMLAudioElement | null = null
const [previewing, setPreviewing] = createSignal('')
export { previewing }
export function togglePreview(url: string) {
  const same = previewing() === url
  stopPreview()
  if (same) return
  preview = makeAudio(url)
  preview.volume = 0.7
  preview.onended = preview.onerror = () => stopPreview()
  setPreviewing(url)
  preview.play().catch(() => stopPreview())
}
export function stopPreview() {
  if (preview) { preview.onended = preview.onerror = null; preview.pause(); preview.src = ''; preview = null }
  setPreviewing('')
}
