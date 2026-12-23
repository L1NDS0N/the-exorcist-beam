import { Match, Switch, createSignal, onCleanup } from 'solid-js'
import { bubble } from '../lib/chat'
import { Icon } from './Icon'

let playing: HTMLAudioElement | null = null

/** Conteúdo de uma linha do chat: texto, emoji grande, miniatura (clique amplia) ou chip de som com prévia. */
export function ChatBubble(p: { m: Parameters<typeof bubble>[0] }) {
  const b = () => bubble(p.m)
  const [big, setBig] = createSignal(false)
  const [on, setOn] = createSignal(false)
  let audio: HTMLAudioElement | undefined
  const toggle = (url: string) => {
    if (on()) { audio?.pause(); setOn(false); return }
    playing?.pause()
    audio ??= new Audio(url)
    audio.currentTime = 0
    audio.onended = audio.onpause = () => setOn(false)
    playing = audio
    audio.play().then(() => setOn(true)).catch(() => setOn(false))
  }
  onCleanup(() => audio?.pause())
  return (
    <Switch fallback={<span class="txt">{(b() as { text: string }).text}</span>}>
      <Match when={b().kind === 'emoji'}><span class="txt react-emoji">{(b() as { text: string }).text}</span></Match>
      <Match when={b().kind === 'img' && (b() as { url: string; alt: string })}>{(x) => (
        <>
          <button type="button" class="react-thumb" aria-label="Ampliar reação" data-tip="Ampliar" onClick={(e) => { e.stopPropagation(); setBig(true) }}>
            <img src={x().url} alt={x().alt} loading="lazy" decoding="async" referrerpolicy="no-referrer" />
          </button>
          {big() && (
            <div class="react-zoom" role="dialog" aria-label="Reação ampliada" onClick={(e) => { e.stopPropagation(); setBig(false) }}>
              <img src={x().url} alt={x().alt} referrerpolicy="no-referrer" />
            </div>
          )}
        </>
      )}</Match>
      <Match when={b().kind === 'sound' && (b() as { url: string; name: string })}>{(x) => (
        <span class="txt react-sound">
          🔊 {x().name}
          <button type="button" class="icon-btn small" aria-label={on() ? `Parar ${x().name}` : `Ouvir ${x().name}`} data-tip={on() ? 'Parar' : 'Ouvir'}
            onClick={(e) => { e.stopPropagation(); toggle(x().url) }}><Icon name={on() ? 'stop' : 'play'} /></button>
        </span>
      )}</Match>
    </Switch>
  )
}
