import { createSignal } from 'solid-js'
import { openSocket, type Socket } from './socket'

/** Compartilhar tela/janela como no Meet: getDisplayMedia -> WebRTC direto ao projetor (rede local). */
export const canShare = typeof navigator !== 'undefined' && !!navigator.mediaDevices?.getDisplayMedia

export type ShareState = 'off' | 'starting' | 'waiting' | 'live' | 'error'
export const [shareState, setShareState] = createSignal<ShareState>('off')
export const [shareMsg, setShareMsg] = createSignal('')

let stream: MediaStream | null = null
let pc: RTCPeerConnection | null = null
let sock: Socket | null = null

function closePeer() { pc?.close(); pc = null }

export function stopShare(msg = '') {
  sock?.stop(); sock = null
  closePeer()
  stream?.getTracks().forEach((t) => t.stop()); stream = null
  setShareState(msg ? 'error' : 'off'); setShareMsg(msg)
}

async function offer() {
  closePeer()
  const p = new RTCPeerConnection({ iceServers: [] }) // so rede local
  pc = p
  stream!.getTracks().forEach((t) => p.addTrack(t, stream!))
  // texto e telas paradas: prioriza nitidez; o projetor e 720p
  for (const s of p.getSenders()) {
    if (s.track?.kind !== 'video') continue
    const par = s.getParameters()
    par.encodings = [{ maxBitrate: 4_000_000, maxFramerate: 30 }]
    ;(par as RTCRtpSendParameters & { degradationPreference?: string }).degradationPreference = 'maintain-resolution'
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
export async function startShare() {
  setShareMsg('')
  setShareState('starting')
  try {
    stream = await navigator.mediaDevices.getDisplayMedia({
      video: { width: { ideal: 1280 }, height: { ideal: 720 }, frameRate: { ideal: 30 } },
      audio: true, // som da aba/sistema, quando o navegador oferece
    })
  } catch {
    setShareState('off') // cancelou a escolha
    return
  }
  // o usuario clicou "Parar de compartilhar" na barra do navegador
  stream.getVideoTracks()[0].onended = () => stopShare()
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
