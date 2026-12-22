import { createSignal } from 'solid-js'

/**
 * Som do telão, todo sintetizado com WebAudio: nenhum arquivo para baixar e quase
 * nada de memória (o projetor tem 1 GB). Efeitos curtos + uma trilha em loop por jogo.
 */

const SAVED = 'hy300.som'
type Prefs = { muted: boolean; volume: number }
const load = (): Prefs => {
  try { return { muted: false, volume: 0.5, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { return { muted: false, volume: 0.5 } }
}
const [prefs, setPrefsSignal] = createSignal<Prefs>(load())
export { prefs as soundPrefs }

let ctx: AudioContext | null = null
let master: GainNode | null = null
let musicBus: GainNode | null = null

/** true quando o navegador ainda não deixou tocar (falta um toque/tecla). */
const [locked, setLocked] = createSignal(true)
export { locked as soundLocked }

function audio(): AudioContext | null {
  if (ctx) return ctx
  const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!AC) return null
  ctx = new AC()
  master = ctx.createGain()
  master.connect(ctx.destination)
  musicBus = ctx.createGain()
  musicBus.gain.value = 0.35 // trilha baixinha, por baixo dos efeitos
  musicBus.connect(master)
  applyVolume()
  ctx.onstatechange = () => setLocked(ctx!.state !== 'running')
  setLocked(ctx.state !== 'running')
  return ctx
}

function applyVolume() {
  if (master) master.gain.value = prefs().muted ? 0 : prefs().volume
}

export function setSound(p: Partial<Prefs>) {
  const next = { ...prefs(), ...p }
  next.volume = Math.min(1, Math.max(0, next.volume))
  setPrefsSignal(next)
  localStorage.setItem(SAVED, JSON.stringify(next))
  applyVolume()
}

/** Chame num gesto do usuário (clique/tecla): libera o áudio. */
export function unlockSound() {
  const c = audio()
  if (c && c.state !== 'running') c.resume().catch(() => {})
}

const freq = (semi: number) => 440 * 2 ** ((semi - 9) / 12) // 0 = dó central (C4)

function tone(at: number, semi: number, dur: number, wave: OscillatorType, gain: number, bus?: AudioNode | null, slide?: number) {
  const c = ctx!
  const o = c.createOscillator()
  const g = c.createGain()
  o.type = wave
  o.frequency.setValueAtTime(freq(semi), at)
  if (slide !== undefined) o.frequency.exponentialRampToValueAtTime(freq(slide), at + dur)
  g.gain.setValueAtTime(0.0001, at)
  g.gain.exponentialRampToValueAtTime(gain, at + 0.01)
  g.gain.exponentialRampToValueAtTime(0.0001, at + dur)
  o.connect(g).connect(bus ?? master!)
  o.start(at)
  o.stop(at + dur + 0.02)
}

function noise(at: number, dur: number, gain: number) {
  const c = ctx!
  const buf = c.createBuffer(1, Math.floor(c.sampleRate * dur), c.sampleRate)
  const d = buf.getChannelData(0)
  for (let i = 0; i < d.length; i++) d[i] = (Math.random() * 2 - 1) * (1 - i / d.length)
  const s = c.createBufferSource()
  const g = c.createGain()
  g.gain.value = gain
  s.buffer = buf
  s.connect(g).connect(master!)
  s.start(at)
}

export type Sfx = 'pop' | 'point' | 'wrong' | 'tick' | 'start' | 'boom' | 'win' | 'stamp' | 'crown' | 'puff'

/** Efeito curto. Sem áudio liberado, não faz nada. */
export function sfx(name: Sfx) {
  const c = audio()
  if (!c || c.state !== 'running' || prefs().muted) return
  const t = c.currentTime + 0.01
  switch (name) {
    case 'pop': tone(t, 12, 0.08, 'triangle', 0.4); break
    case 'tick': tone(t, 24, 0.04, 'square', 0.15); break
    case 'wrong': tone(t, 4, 0.25, 'sawtooth', 0.2, null, -2); break
    case 'point': [12, 16, 19, 24].forEach((n, i) => tone(t + i * 0.06, n, 0.12, 'square', 0.18)); break
    case 'start': [0, 7, 12].forEach((n, i) => tone(t + i * 0.12, n + 7, 0.18, 'triangle', 0.35)); break
    case 'boom': noise(t, 0.7, 0.8); tone(t, -12, 0.6, 'sine', 0.6, null, -30); break
    case 'stamp': noise(t, 0.08, 0.5); tone(t, -5, 0.12, 'square', 0.3, null, -17); break
    case 'crown': [7, 12, 19].forEach((n, i) => tone(t + i * 0.05, n + 12, 0.1, 'triangle', 0.25)); break
    case 'puff': noise(t, 0.35, 0.25); tone(t, 12, 0.3, 'sine', 0.15, null, -12); break
    case 'win': [0, 4, 7, 12, 7, 12, 16, 19].forEach((n, i) => tone(t + i * 0.11, n + 12, 0.2, 'square', 0.2)); break
  }
}

/** Trilha de um jogo: escala (semitons), andamento e timbre. Melodia sorteada na escala, com baixo. */
type Theme = { scale: number[]; bpm: number; wave: OscillatorType; bass: number[] }
const themes: Record<string, Theme> = {
  lobby: { scale: [0, 2, 4, 7, 9, 12], bpm: 96, wave: 'triangle', bass: [-12, -5, -8, -7] },
  adedanha: { scale: [0, 2, 4, 5, 7, 9, 11, 12], bpm: 132, wave: 'square', bass: [-12, -7, -10, -5] },
  megasenha: { scale: [0, 3, 5, 7, 10, 12], bpm: 112, wave: 'triangle', bass: [-12, -9, -7, -5] },
  naval: { scale: [0, 2, 3, 5, 7, 8, 10, 12], bpm: 88, wave: 'sine', bass: [-12, -12, -4, -5] },
  velha: { scale: [0, 4, 7, 11, 12, 14], bpm: 100, wave: 'triangle', bass: [-12, -8, -5, -7] },
  quemsou: { scale: [0, 2, 4, 6, 7, 9, 12], bpm: 120, wave: 'square', bass: [-12, -10, -8, -5] },
  bomba: { scale: [0, 1, 4, 5, 7, 8, 11, 12], bpm: 150, wave: 'sawtooth', bass: [-12, -11, -12, -7] },
  quiz: { scale: [0, 2, 4, 7, 9, 12, 14], bpm: 140, wave: 'square', bass: [-12, -5, -3, -7] },
  memes: { scale: [0, 3, 5, 7, 10, 12], bpm: 110, wave: 'triangle', bass: [-12, -9, -7, -5] },
  oito: { scale: [0, 2, 3, 5, 7, 8, 10, 12], bpm: 125, wave: 'square', bass: [-12, -7, -9, -5] },
  infiltrado: { scale: [0, 1, 3, 5, 7, 8, 10, 12], bpm: 96, wave: 'triangle', bass: [-12, -11, -9, -7] },
  duplas: { scale: [0, 2, 4, 7, 9, 12], bpm: 124, wave: 'square', bass: [-12, -5, -7, -8] },
  pistas: { scale: [0, 2, 3, 7, 8, 12], bpm: 116, wave: 'triangle', bass: [-12, -9, -5, -7] },
}
export const musicThemes = Object.keys(themes)

let loop: number | undefined
let playing = ''

/** Liga a trilha do tema (ou desliga com null). Agenda poucas notas à frente, num timer só. */
export function music(theme: string | null) {
  const id = theme && themes[theme] ? theme : theme ? 'lobby' : ''
  if (id === playing) return
  clearInterval(loop)
  loop = undefined
  playing = id
  if (!id) return
  const th = themes[id]
  const step = 60 / th.bpm / 2 // colcheia
  let next = 0
  let n = 0
  let last = 2
  // padrão de 16 passos, sorteado uma vez: repete, então soa como música e não como ruído
  const pattern = Array.from({ length: 16 }, (_, i) => {
    if (i % 4 !== 0 && Math.random() < 0.3) return null
    last = Math.max(0, Math.min(th.scale.length - 1, last + Math.round(Math.random() * 4 - 2)))
    return th.scale[last] + 12
  })
  loop = window.setInterval(() => {
    const c = ctx
    if (!c || c.state !== 'running' || !musicBus) return
    if (next < c.currentTime) next = c.currentTime + 0.05
    while (next < c.currentTime + 0.3) {
      const i = n % 16
      const note = pattern[i]
      if (note !== null) tone(next, note, step * 0.9, th.wave, 0.12, musicBus)
      if (i % 4 === 0) tone(next, th.bass[(n / 4 | 0) % th.bass.length], step * 3.5, 'triangle', 0.2, musicBus)
      next += step
      n++
    }
  }, 120)
}

/** Movimento reduzido pedido pelo sistema. */
export const reducedMotion = () => window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false

/** Nota avulsa (Sequência Maluca): semitom a partir do dó central, duração em segundos. */
export function note(semi: number, dur = 0.3, wave: OscillatorType = 'triangle') {
  const c = audio()
  if (!c || c.state !== 'running' || prefs().muted) return
  tone(c.currentTime + 0.01, semi, dur, wave, 0.35)
}
