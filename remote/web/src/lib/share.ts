import { createSignal } from 'solid-js'
import { openSocket, type Socket } from './socket'

/** Compartilhar tela/janela como no Meet: getDisplayMedia -> WebRTC direto ao projetor (rede local). */
export const canShare = typeof navigator !== 'undefined' && !!navigator.mediaDevices?.getDisplayMedia

/** Camera do celular ao vivo (#8): getUserMedia no lugar de getDisplayMedia, mesmo caminho WebRTC. */
export const canCamera = typeof navigator !== 'undefined' && !!navigator.mediaDevices?.getUserMedia

export type ShareState = 'off' | 'starting' | 'waiting' | 'live' | 'error'
export const [shareState, setShareState] = createSignal<ShareState>('off')
export const [shareMsg, setShareMsg] = createSignal('')
/** O que esta indo ao projetor: tela/janela/aba ou a camera. */
export const [shareSource, setShareSource] = createSignal<'screen' | 'camera'>('screen')
export type Facing = 'environment' | 'user'
export const [facing, setFacing] = createSignal<Facing>('environment')
export const [torchOn, setTorchOn] = createSignal(false)
export const [hasTorch, setHasTorch] = createSignal(false)
/** Microfone na camera ao vivo: desligado por padrao (microfonia). */
export const [micOn, setMicOn] = createSignal(false)

let stream: MediaStream | null = null
let pc: RTCPeerConnection | null = null
let sock: Socket | null = null

function closePeer() { pc?.close(); pc = null }

export function stopShare(msg = '') {
  sock?.stop(); sock = null
  closePeer()
  stream?.getTracks().forEach((t) => t.stop()); stream = null
  setTorchOn(false)
  setMicOn(false)
  setShareState(msg ? 'error' : 'off'); setShareMsg(msg)
}

async function offer() {
  closePeer()
  const p = new RTCPeerConnection({ iceServers: [] }) // so rede local
  pc = p
  stream!.getTracks().forEach((t) => p.addTrack(t, stream!))
  // camera: transceiver de audio desde o inicio, para ligar o microfone com replaceTrack sem renegociar
  if (shareSource() === 'camera' && !stream!.getAudioTracks().length) p.addTransceiver('audio', { direction: 'sendonly', streams: [stream!] })
  // tela: prioriza nitidez (texto parado); camera: prioriza fluidez
  for (const s of p.getSenders()) {
    if (s.track?.kind !== 'video') continue
    const par = s.getParameters()
    par.encodings = [{ maxBitrate: 4_000_000, maxFramerate: 30 }]
    ;(par as RTCRtpSendParameters & { degradationPreference?: string }).degradationPreference = shareSource() === 'camera' ? 'maintain-framerate' : 'maintain-resolution'
    s.setParameters(par).catch(() => {})
  }
  p.onicecandidate = (e) => { if (e.candidate) sock?.send({ t: 'ice', c: e.candidate }) }
  p.onconnectionstatechange = () => {
    if (p.connectionState === 'connected') setShareState('live')
    if (p.connectionState === 'failed') setShareMsg('A conexão com o projetor falhou (mesma rede Wi-Fi?)')
  }
  await p.setLocalDescription(await p.createOffer())
  sock?.send({ t: 'offer', sdp: p.localDescription })
}

/** Pergunta o que compartilhar (tela, janela ou aba) e envia ao projetor. */
export function startShare() {
  return begin('screen', () => navigator.mediaDevices.getDisplayMedia({
    video: { width: { ideal: 1280 }, height: { ideal: 720 }, frameRate: { ideal: 30 } },
    audio: true, // som da aba/sistema, quando o navegador oferece
  }))
}

// 720p: o projetor e 1024x600; mais que isso so gasta rede e bateria
const cameraVideo = (f: Facing): MediaTrackConstraints => ({ facingMode: { ideal: f }, width: { ideal: 1280 }, height: { ideal: 720 }, frameRate: { ideal: 30 } })

/** Mostra a camera do celular no projetor (microfone opcional: toggleMic). */
export function startCamera() {
  return begin('camera', () => navigator.mediaDevices.getUserMedia({ video: cameraVideo(facing()), audio: false }))
}

const audioSender = () => pc?.getTransceivers().find((t) => t.receiver.track.kind === 'audio')?.sender

/** Liga/desliga o microfone da camera ao vivo (eco e ruido cancelados). */
export async function toggleMic() {
  if (!stream || shareSource() !== 'camera') return
  if (micOn()) {
    stream.getAudioTracks().forEach((t) => { t.stop(); stream!.removeTrack(t) })
    await audioSender()?.replaceTrack(null)
    setMicOn(false)
    return
  }
  try {
    const a = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true } })
    const t = a.getAudioTracks()[0]
    await audioSender()?.replaceTrack(t)
    stream.addTrack(t)
    setMicOn(true)
  } catch {
    setShareMsg('Não deu para abrir o microfone')
  }
}

/** Troca entre a camera traseira e a frontal sem reconectar (replaceTrack). */
export async function flipCamera() {
  if (!stream || shareSource() !== 'camera') return
  const next: Facing = facing() === 'environment' ? 'user' : 'environment'
  // A maioria dos celulares nao abre duas cameras ao mesmo tempo: fecha a atual antes de abrir a outra.
  const old = stream.getVideoTracks()[0]
  old.onended = null
  old.stop()
  stream.removeTrack(old)
  let fresh: MediaStream
  try {
    fresh = await navigator.mediaDevices.getUserMedia({ video: cameraVideo(next), audio: false })
  } catch {
    setShareMsg('Não deu para abrir a outra câmera')
    try { // volta para a que estava
      fresh = await navigator.mediaDevices.getUserMedia({ video: cameraVideo(facing()), audio: false })
    } catch { stopShare(); return }
    const back = fresh.getVideoTracks()[0]
    await pc?.getSenders().find((s) => s.track?.kind === 'video')?.replaceTrack(back)
    stream.addTrack(back)
    back.onended = () => stopShare()
    return
  }
  const track = fresh.getVideoTracks()[0]
  await pc?.getSenders().find((s) => s.track?.kind === 'video')?.replaceTrack(track)
  stream.addTrack(track)
  track.onended = () => stopShare()
  setFacing(next)
  watchTorch()
}

/** Lanterna da camera traseira, quando o aparelho deixa. */
export async function toggleTorch() {
  const t = stream?.getVideoTracks()[0]
  if (!t) return
  const on = !torchOn()
  try {
    await t.applyConstraints({ advanced: [{ torch: on } as MediaTrackConstraintSet] })
    setTorchOn(on)
  } catch {
    setShareMsg('Este celular não deixa ligar a lanterna pelo navegador')
  }
}

function watchTorch() {
  const caps = stream?.getVideoTracks()[0]?.getCapabilities?.() as (MediaTrackCapabilities & { torch?: boolean }) | undefined
  setHasTorch(!!caps?.torch)
  setTorchOn(false)
}

async function begin(source: 'screen' | 'camera', get: () => Promise<MediaStream>) {
  if (shareState() !== 'off' && shareState() !== 'error') stopShare() // troca de tela para camera e vice-versa
  setShareMsg('')
  setShareSource(source)
  setShareState('starting')
  try {
    stream = await get()
  } catch {
    // tela: cancelou a escolha; camera: permissao negada
    if (source === 'camera') stopShare('Libere a câmera para este site nas permissões do navegador')
    else setShareState('off')
    return
  }
  // o usuario clicou "Parar de compartilhar" na barra do navegador (ou a camera foi tomada)
  stream.getVideoTracks()[0].onended = () => stopShare()
  if (source === 'camera') watchTorch()
  setShareState('waiting')
  sock = openSocket('/api/share/ws', {
    message: (d) => {
      const m = d as { t: string; sdp?: RTCSessionDescriptionInit; c?: RTCIceCandidateInit; by?: string }
      if (m.t === 'ready') offer()
      else if (m.t === 'answer' && m.sdp) pc?.setRemoteDescription(m.sdp)
      else if (m.t === 'ice' && m.c) pc?.addIceCandidate(m.c).catch(() => {})
      else if (m.t === 'taken') stopShare(`${m.by ?? 'Outra pessoa'} começou a compartilhar no projetor`)
    },
    down: () => { setShareState('waiting'); return true },
  })
}

/** Celular Android: o navegador nao captura a tela, entao o app emissor (io.exorcist.beam) faz isso. */
export const isAndroid = typeof navigator !== 'undefined' && /Android/i.test(navigator.userAgent)
export const phoneApkUrl = 'https://github.com/L1NDS0N/the-exorcist-beam/releases/latest/download/exorcist-beam-espelho.apk'

/** Link que abre o app emissor com um ticket de uso unico; sem o app, o Chrome cai no download do APK. */
export function phoneMirrorLink(origin: string, ticket: string): string {
  const q = `base=${encodeURIComponent(origin)}&t=${encodeURIComponent(ticket)}`
  return `intent://espelhar?${q}#Intent;scheme=exorcistbeam;package=io.exorcist.beam;S.browser_fallback_url=${encodeURIComponent(phoneApkUrl)};end`
}

/** Ponte injetada pelo app Exorcist Beam (WebView) so na origem do projetor. */
type Bridge = { mirror(base: string, ticket: string): void; hasIr?(): boolean; irPower?(): void }
export const nativeBridge = (): Bridge | undefined => (globalThis as { ExorcistBeam?: Bridge }).ExorcistBeam
/** O celular (app Exorcist Beam) tem emissor infravermelho para ligar o projetor? */
export const hasIr = () => { try { return !!nativeBridge()?.hasIr?.() } catch { return false } }
export const inApp = () => !!nativeBridge() || (typeof navigator !== 'undefined' && / ExorcistBeam\//.test(navigator.userAgent))

/** Dentro do app chama o espelhamento nativo direto; no navegador abre o app pelo intent. */
export function openPhoneMirror(origin: string, ticket: string, go: (url: string) => void = (u) => { location.href = u }) {
  const b = nativeBridge()
  if (b) b.mirror(origin, ticket)
  else go(phoneMirrorLink(origin, ticket))
}
