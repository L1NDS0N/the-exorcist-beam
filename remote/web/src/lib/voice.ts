import { createSignal } from 'solid-js'
import { api } from './api'
import { notify } from './store'
import { beamApp } from './auth'

/** Comando de voz: o navegador transcreve (Web Speech API, pt-BR) e manda so o texto ao projetor. */
type Recognition = {
  lang: string; interimResults: boolean; maxAlternatives: number
  onresult: ((e: { results: ArrayLike<ArrayLike<{ transcript: string }>> }) => void) | null
  onerror: ((e: { error: string }) => void) | null
  onend: (() => void) | null
  start(): void; stop(): void
}
type Ctor = new () => Recognition
const w = typeof window !== 'undefined' ? (window as unknown as { SpeechRecognition?: Ctor; webkitSpeechRecognition?: Ctor }) : {}
const Speech = w.SpeechRecognition ?? w.webkitSpeechRecognition

export const [listening, setListening] = createSignal(false)
let rec: Recognition | null = null

/** Ouve uma frase e executa no projetor. Tocar de novo enquanto ouve cancela. */
export function listen() {
  if (rec) { rec.stop(); return }
  if (beamApp()?.listen) return listenApp()
  if (!Speech || !window.isSecureContext) {
    notify('O comando de voz precisa do Chrome e do endereço seguro (Config › Endereço seguro)')
    return
  }
  const r = new Speech()
  r.lang = 'pt-BR'; r.interimResults = false; r.maxAlternatives = 1
  r.onresult = (e) => { send(e.results[0]?.[0]?.transcript ?? '') }
  r.onerror = (e) => {
    if (e.error === 'not-allowed' || e.error === 'service-not-allowed') notify('Libere o microfone para este site nas permissões do navegador')
    else if (e.error === 'network') notify('O reconhecimento de voz do navegador precisa de internet')
    else if (e.error !== 'no-speech' && e.error !== 'aborted') notify('Não deu para ouvir. Tente de novo')
  }
  r.onend = () => { rec = null; setListening(false) }
  rec = r
  setListening(true)
  notify('Fale: "abrir Prime", "volume 30", "pausar"…')
  r.start()
}

/** No app do celular o WebView nao tem reconhecimento de voz: quem ouve e o Android, que devolve em window.onBeamVoice. */
function listenApp() {
  if (listening()) return
  const g = globalThis as unknown as { onBeamVoice?: (text: string | null) => void }
  g.onBeamVoice = (text) => {
    delete g.onBeamVoice
    setListening(false)
    if (text === null) notify('Este celular não tem reconhecimento de voz (instale ou ative o app Google)')
    else send(text)
  }
  setListening(true)
  beamApp()!.listen!()
}

async function send(text: string) {
  if (!text.trim()) return
  try { notify(`${(await api.voice(text)).done} ✔`) } catch (e) { notify((e as Error).message) }
}
