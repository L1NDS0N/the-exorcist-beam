import { For, Show, createSignal, onCleanup } from 'solid-js'
import { stillOf } from '../../lib/emoji'
import type { Reaction, RoomState } from '../../lib/games'
import { pushToast, reactMuted, setReactMuted, tvQueue, type Toast } from '../../lib/reactions'
import { isOwn } from '../../lib/ownmedia'
import type { RoomLink } from '../../lib/room'
import { reducedMotion, soundPrefs } from '../../lib/sound'
import { Icon } from '../Icon'
import { Face } from './Telao'

const RECENT = 90_000

/** Chat ao vivo no telão (#68): as últimas mensagens, com rosto e nome, no canto. */
export function TvChat(p: { room: RoomState }) {
  const who = (id: string) => p.room.players.find((x) => x.id === id)
  // reações já aparecem como aviso no telão; aqui só o texto (o histórico fica no celular)
  // só as recentes (contadas de quando chegaram aqui, sem depender do relógio do projetor);
  // sem nenhuma recente a coluna some e o jogo usa a largura toda
  const seen = new Map<number, number>()
  const [now, setNow] = createSignal(Date.now())
  const tick = setInterval(() => setNow(Date.now()), 5000)
  onCleanup(() => clearInterval(tick))
  const texts = () => {
    const t = now()
    return (p.room.chat ?? []).filter((c) => {
      if (c.kind) return false
      if (!seen.has(c.id)) seen.set(c.id, Date.now())
      return t - seen.get(c.id)! < RECENT
    }).slice(-6)
  }
  return (
    <Show when={texts().length}>
      <ol class="tv-chat" data-testid="tv-chat" aria-live="polite">
        <For each={texts()}>{(c) => (
          <li class={who(c.from)?.ai ? 'ai' : ''}>
            <Face player={who(c.from) ?? { name: '?' }} class="mini" />
            <span><b>{who(c.from)?.name ?? 'alguém'}</b> {c.text}</span>
          </li>
        )}</For>
      </ol>
    </Show>
  )
}

/**
 * Toasts de reação que sobem e somem (4 s); som de meme numa fila curta, com volume
 * limitado e botão de mudo próprio. Imagem animada só sem movimento reduzido.
 */
export function TvReactions(p: { link: RoomLink }) {
  const [toasts, setToasts] = createSignal<Toast[]>([])
  let seq = 0
  const timers = new Set<ReturnType<typeof setTimeout>>()
  const queue = tvQueue(() => soundPrefs().volume, () => reactMuted() || soundPrefs().muted)
  const off = p.link.onReact((r: Reaction) => {
    const key = ++seq
    setToasts((l) => pushToast(l, r, key))
    const t = setTimeout(() => { timers.delete(t); setToasts((l) => l.filter((x) => x.key !== key)) }, 4000)
    timers.add(t)
    if (r.kind === 'sound') queue.push(r.url)
  })
  onCleanup(() => { off(); queue.stop(); for (const t of timers) clearTimeout(t) })
  const pic = (r: Toast) => (reducedMotion() ? (stillOf(r.url) ?? r.url) : r.url)
  return (
    <>
      <ul class="tv-toasts" data-testid="tv-toasts" aria-live="polite">
        <For each={toasts()}>{(r) => (
          <li class="tv-toast" data-testid="tv-toast">
            <Face player={{ name: r.name, picture: r.picture }} class="mini" />
            <span class="tv-toast-text"><b>{r.name}</b> {r.kind === 'sound' ? <>tocou 🔊 <i>{r.label}</i></> : 'reagiu'}</span>
            <Show when={r.kind === 'img'}><img class={isOwn(r.url) ? 'tv-toast-img own' : 'tv-toast-img'} src={pic(r)} alt={r.label ?? ''} decoding="async" referrerpolicy="no-referrer" /></Show>
          </li>
        )}</For>
      </ul>
      <button class="tv-react-mute" data-tip={reactMuted() ? 'Ligar os sons de reação' : 'Silenciar os sons de reação'} aria-label={reactMuted() ? 'Ligar os sons de reação' : 'Silenciar os sons de reação'}
        aria-pressed={String(reactMuted()) as 'true' | 'false'} onClick={() => { setReactMuted(!reactMuted()); if (reactMuted()) queue.stop() }}>
        <Icon name={reactMuted() ? 'mute' : 'mood'} />
      </button>
    </>
  )
}
