import { Match, Switch, createSignal, onCleanup, onSettled } from 'solid-js'
import { bubble } from '../lib/chat'
import { isOwn } from '../lib/ownmedia'
import { openDialog } from '../lib/dialog'
import { Icon } from './Icon'

let playing: HTMLAudioElement | null = null

/** Reação em tela cheia: toque ou Esc fecha. */
function Zoom(p: { url: string; alt: string; onClose: () => void }) {
  let box!: HTMLDivElement
  let release = () => {}
  onSettled(() => { release = openDialog(box, () => p.onClose()) })
  onCleanup(() => release())
  return (
    <div class="react-zoom" ref={box} tabindex={-1} role="dialog" aria-modal="true" aria-label="Reação ampliada" onClick={(e) => { e.stopPropagation(); p.onClose() }}>
      <img src={p.url} alt={p.alt} referrerpolicy="no-referrer" />
    </div>
  )
}

/** Conteúdo de uma linha do chat: texto, emoji grande, miniatura (clique amplia) ou chip de som com prévia. */
export function ChatBubble(p: { m: Parameters<typeof bubble>[0] }) {
  const b = () => bubble(p.m)
  const [big, setBig] = createSignal(false)
  const [on, setOn] = createSignal(false)
  const [gone, setGone] = createSignal(false) // mídia do aparelho vale 1 minuto
  let audio: HTMLAudioElement | undefined
  const toggle = (url: string) => {
    if (on()) { audio?.pause(); setOn(false); return }
    playing?.pause()
    audio ??= new Audio(url)
    audio.currentTime = 0
    audio.onended = audio.onpause = () => setOn(false)
    playing = audio
    audio.play().then(() => setOn(true)).catch(() => { setOn(false); if (isOwn(url)) setGone(true) })
  }
  onCleanup(() => audio?.pause())
  return (
    <Switch fallback={<span class="txt">{(b() as { text: string }).text}</span>}>
      <Match when={b().kind === 'emoji'}><span class="txt react-emoji">{(b() as { text: string }).text}</span></Match>
      <Match when={b().kind === 'img' && (b() as { url: string; alt: string })}>{(x) => (
        <>
          {gone() ? <span class="txt muted">Imagem expirada</span> : <button type="button" class="react-thumb" aria-label="Ampliar reação" data-tip="Ampliar" onClick={(e) => { e.stopPropagation(); setBig(true) }}>
            <img src={x().url} alt={x().alt} loading="lazy" decoding="async" referrerpolicy="no-referrer" onError={() => { if (isOwn(x().url)) setGone(true) }} />
          </button>}
          {big() && <Zoom url={x().url} alt={x().alt} onClose={() => setBig(false)} />}
        </>
      )}</Match>
      <Match when={b().kind === 'sound' && (b() as { url: string; name: string })}>{(x) => (
        <span class="txt react-sound">
          🔊 {x().name}{gone() ? ' (expirado)' : ''}
          <button type="button" class="icon-btn small" disabled={gone()} aria-label={on() ? `Parar ${x().name}` : `Ouvir ${x().name}`} data-tip={on() ? 'Parar' : 'Ouvir'}
            onClick={(e) => { e.stopPropagation(); toggle(x().url) }}><Icon name={on() ? 'stop' : 'play'} /></button>
        </span>
      )}</Match>
    </Switch>
  )
}
