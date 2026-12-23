import { createSignal } from 'solid-js'
import { captureError } from './capture'

/**
 * Falar no projetor ao vivo (#12), como interfone: segure o botao e a voz sai no alto-falante.
 *
 * Caminho mais leve para o projetor (1 GB): o navegador codifica Opus (WebCodecs, 20 ms, 24 kbps,
 * DTX e FEC) e manda cada quadro por WebSocket binario; o agente so repassa ao app do projetor, que
 * decodifica com MediaCodec e toca abaixando a midia. Sem WebCodecs: PCM 16 kHz (~32 KB/s, so LAN).
 * Nao usa WebRTC: no projetor seria um WebView (activity em primeiro plano, mais memoria).
 *
 * Microfone e conexao ficam abertos so enquanto a pessoa usa: fecham 30 s depois de soltar.
 */

export const TALK_OPUS = 1
export const TALK_PCM = 2
const IDLE_CLOSE_MS = 30_000

export type TalkState = 'off' | 'opening' | 'ready' | 'talking' | 'busy' | 'error'
export const [talkState, setTalkState] = createSignal<TalkState>('off')
export const [talkMsg, setTalkMsg] = createSignal('')
/** Nivel do microfone 0..1 (indicador). */
export const [talkLevel, setTalkLevel] = createSignal(0)

export const canTalk = typeof navigator !== 'undefined' && !!navigator.mediaDevices?.getUserMedia && typeof AudioWorkletNode !== 'undefined'
export const hasOpus = () => typeof (globalThis as { AudioEncoder?: unknown }).AudioEncoder === 'function'

/** Quadro para o agente: [tipo u8][seq u16][ms u32][dados] (big-endian). */
export function talkFrame(type: number, seq: number, ms: number, data: Uint8Array): Uint8Array<ArrayBuffer> {
  const b = new Uint8Array(7 + data.length)
  const v = new DataView(b.buffer)
  v.setUint8(0, type)
  v.setUint16(1, seq & 0xffff)
  v.setUint32(3, ms >>> 0)
  b.set(data, 7)
  return b
}

/** Float32 [-1,1] -> PCM 16 bits little-endian. */
export function toPcm16(f: Float32Array): Uint8Array {
  const b = new Uint8Array(f.length * 2)
  const v = new DataView(b.buffer)
  for (let i = 0; i < f.length; i++) v.setInt16(2 * i, Math.max(-1, Math.min(1, f[i])) * 0x7fff, true)
  return b
}

/** Nivel para o indicador: RMS com ganho visual (voz normal fica perto do meio). */
export function level(f: Float32Array): number {
  let s = 0
  for (let i = 0; i < f.length; i++) s += f[i] * f[i]
  return Math.min(1, Math.sqrt(s / (f.length || 1)) * 4)
}

// worklet: junta 10 ms e manda ao thread principal (o render quantum e de 128 amostras)
const WORKLET = `class T extends AudioWorkletProcessor{constructor(){super();this.b=new Float32Array(Math.round(sampleRate/100));this.n=0}
process(i){const c=i[0]&&i[0][0];if(!c)return true;for(let k=0;k<c.length;k++){this.b[this.n++]=c[k];if(this.n===this.b.length){this.port.postMessage(this.b.slice());this.n=0}}return true}}
registerProcessor('talk-tap',T)`

type Enc = { encode(d: unknown): void; close(): void; configure(c: unknown): void }
let ws: WebSocket | null = null
let ctx: AudioContext | null = null
let mic: MediaStream | null = null
let enc: Enc | null = null
let seq = 0
let pressed = false
let idle = 0
let pending: Float32Array[] = [] // PCM: junta 20 ms

function send(b: Uint8Array<ArrayBuffer>) { if (ws?.readyState === WebSocket.OPEN && talkState() === 'talking') ws.send(b) }

/** Fecha tudo (microfone, audio, conexao). */
export function closeTalk(msg = '') {
  clearTimeout(idle)
  pressed = false
  ws?.close(); ws = null
  try { enc?.close() } catch { /* ja fechado */ }
  enc = null
  ctx?.close().catch(() => {}); ctx = null
  mic?.getTracks().forEach((t) => t.stop()); mic = null
  setTalkLevel(0)
  setTalkState(msg ? 'error' : 'off'); setTalkMsg(msg)
}

async function open(): Promise<boolean> {
  setTalkState('opening'); setTalkMsg('')
  try {
    mic = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true, channelCount: 1 } })
  } catch (e) {
    closeTalk(captureError(e, 'microfone'))
    return false
  }
  try {
    await tap(mic)
  } catch { // sem isto o microfone ficaria aberto e o botão preso em "Abrindo"
    closeTalk('Este navegador não conseguiu preparar o áudio do microfone')
    return false
  }
  return connect()
}

/** Liga o microfone ao codificador: cada quadro vai para o agente enquanto a pessoa está com a palavra. */
async function tap(mic: MediaStream) {
  const opus = hasOpus()
  ctx = new AudioContext({ sampleRate: opus ? 48000 : 16000, latencyHint: 'interactive' })
  const code = URL.createObjectURL(new Blob([WORKLET], { type: 'text/javascript' }))
  await ctx.audioWorklet.addModule(code).finally(() => URL.revokeObjectURL(code))
  const node = new AudioWorkletNode(ctx, 'talk-tap')
  ctx.createMediaStreamSource(mic).connect(node)
  if (opus) {
    const AE = (globalThis as unknown as { AudioEncoder: new (i: { output: (c: { byteLength: number; copyTo(d: Uint8Array): void }) => void; error: (e: Error) => void }) => Enc }).AudioEncoder
    enc = new AE({
      output: (chunk) => { const d = new Uint8Array(chunk.byteLength); chunk.copyTo(d); send(talkFrame(TALK_OPUS, seq++, Date.now(), d)) },
      error: () => closeTalk('O navegador parou de codificar o áudio'),
    })
    enc.configure({ codec: 'opus', sampleRate: 48000, numberOfChannels: 1, bitrate: 24000, opus: { frameDuration: 20000, complexity: 5, usedtx: true, useinbandfec: true, packetlossperc: 5 } })
  }
  let ts = 0
  node.port.onmessage = (e: MessageEvent<Float32Array>) => {
    const f = e.data
    setTalkLevel(talkState() === 'talking' ? level(f) : 0)
    if (talkState() !== 'talking') return
    if (enc) {
      const AD = (globalThis as unknown as { AudioData: new (i: unknown) => { close(): void } }).AudioData
      const d = new AD({ format: 'f32', sampleRate: 48000, numberOfFrames: f.length, numberOfChannels: 1, timestamp: ts, data: f })
      ts += (f.length / 48000) * 1e6
      enc.encode(d); d.close()
    } else {
      pending.push(f)
      if (pending.length < 2) return
      const all = new Float32Array(pending.reduce((n, p) => n + p.length, 0))
      let o = 0
      for (const p of pending) { all.set(p, o); o += p.length }
      pending = []
      send(talkFrame(TALK_PCM, seq++, Date.now(), toPcm16(all)))
    }
  }
}

/** O navegador não conta por que o WebSocket não abriu: pergunta ao projetor se esta conta pode falar. */
export async function refusal(ask: typeof fetch = fetch): Promise<string> {
  try {
    const r = await ask('/api/auth/me')
    if (r.status === 401) return 'Sua sessão terminou: entre de novo'
    if (r.ok && !(await r.json()).talk) return 'Você não tem permissão para falar no projetor'
    return 'O projetor recusou a conexão de voz. Tente de novo'
  } catch { return 'O projetor está fora do ar ou em outra rede' }
}

function connect(): Promise<boolean> {
  return new Promise((done) => {
    const s = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/talk/ws`)
    s.binaryType = 'arraybuffer'
    ws = s
    s.onopen = () => { setTalkState('ready'); done(true) }
    s.onmessage = (m) => {
      const d = JSON.parse(m.data as string) as { t: string; by?: string }
      if (d.t === 'floor') { if (pressed) setTalkState('talking'); else s.send('{"t":"stop"}') }
      else if (d.t === 'busy') { setTalkState('busy'); setTalkMsg(`${d.by ?? 'Outra pessoa'} está falando`) }
      else if (d.t === 'limit') { pressed = false; setTalkState('ready'); setTalkMsg('Limite de 5 minutos seguidos: solte e aperte de novo') }
    }
    s.onclose = async (e) => {
      if (ws !== s) return
      done(false)
      const refused = e.code === 1006 && talkState() === 'opening'
      closeTalk()
      if (refused) closeTalk(await refusal())
    }
  })
}

/** Apertou o botao (ou segurou a tecla): pede a palavra. */
export async function talkDown() {
  if (pressed) return
  pressed = true
  clearTimeout(idle)
  if (!ws) {
    if (!(await open())) return
    if (!pressed) { scheduleClose(); return } // soltou antes de abrir
  }
  await ctx?.resume()
  setTalkMsg('')
  ws?.send('{"t":"start"}')
}

/** Soltou: devolve a palavra e fecha o microfone se ninguem apertar de novo em 30 s. */
export function talkUp() {
  if (!pressed) return
  pressed = false
  if (ws?.readyState === WebSocket.OPEN) ws.send('{"t":"stop"}')
  if (talkState() === 'talking' || talkState() === 'busy') setTalkState('ready')
  setTalkLevel(0)
  scheduleClose()
}

function scheduleClose() { clearTimeout(idle); idle = window.setTimeout(() => closeTalk(), IDLE_CLOSE_MS) }
