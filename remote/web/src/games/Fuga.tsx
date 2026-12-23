import { For, Show } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { mayBe, reachable, untilReveal, type Cell } from '../lib/fuga'
import type { GameUI } from '.'
import { Face, Tarja, useAnswered } from '../components/games/Telao'

type Piece = { id: string; x: number; y: number }
type Seen = { x: number; y: number; turn: number }
type View = {
  phase: 'thief' | 'police' | 'news' | 'end'
  turn: number
  turns: number
  reveal: number
  n: number
  walls: Cell[]
  cops: Piece[] | null
  seen: Record<string, Seen>
  caught: Record<string, string>
  moved?: string[]
  news?: string
  winner?: 'policia' | 'ladroes'
  hidden?: Piece[]
  role?: 'ladrao' | 'policia'
  me?: Piece
  pals?: Piece[]
  mine?: Piece
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const playerOf = (p: P, id: string) => p.room.players.find((x) => x.id === id) ?? { name: '?' }
const ago = (n: number) => (n <= 0 ? 'agora' : n === 1 ? 'há 1 turno' : `há ${n} turnos`)
const initial = (p: P, id: string) => nameOf(p, id).slice(0, 2)

/** O mapa: no telão só mostra; no celular, toca numa casa destacada para andar. */
function Board(p: P & { tv?: boolean }) {
  const v = () => view(p)
  const myTurn = () => !p.tv && !!v().me && ((v().phase === 'thief' && v().role === 'ladrao' && !v().caught[v().me!.id]) || (v().phase === 'police' && v().role === 'policia'))
  const reach = () => (myTurn() ? reachable(v().n, v().walls, [v().me!.x, v().me!.y], v().role === 'ladrao' ? 1 : 2) : new Set<string>())
  const cells = () => Array.from({ length: v().n * v().n }, (_, i) => [i % v().n, Math.floor(i / v().n)] as Cell)
  const at = (list: Piece[] | null | undefined, x: number, y: number) => (list ?? []).filter((c) => c.x === x && c.y === y)
  const wall = (x: number, y: number) => v().walls.some((w) => w[0] === x && w[1] === y)
  const seenAt = (x: number, y: number) => Object.entries(v().seen).filter(([, s]) => s.x === x && s.y === y)
  // telão: sombreia onde o ladrão pode estar (só com o que já foi mostrado a todos)
  const maybe = () => {
    const out = new Set<string>()
    if (!p.tv || v().phase === 'end') return out
    const moved = v().phase === 'thief' ? v().turn - 1 : v().turn
    for (const [id, s] of Object.entries(v().seen)) if (!v().caught[id]) for (const c of mayBe(v().n, v().walls, s, moved)) out.add(c)
    for (const c of v().cops ?? []) out.delete(`${c.x},${c.y}`)
    return out
  }
  return (
    <div class={`fg-board ${p.tv ? 'tv' : ''}`} style={{ '--n': v().n }} data-testid="fg-board">
      <For each={cells()}>{([x, y]) => {
        const k = `${x},${y}`
        return (
          <button class={`fg-cell ${wall(x, y) ? 'wall' : ''} ${reach().has(k) ? 'can' : ''} ${v().mine?.x === x && v().mine?.y === y ? 'chosen' : ''} ${maybe().has(k) ? 'maybe' : ''}`}
            disabled={!reach().has(k)} aria-label={`Casa ${x + 1},${y + 1}`} onClick={() => p.link.act('move', { x, y })}>
            <Show when={wall(x, y)}>🏢</Show>
            <For each={at(v().cops, x, y)}>{(c) => <span class="fg-cop"><Show when={p.tv} fallback={<>🚓<small>{initial(p, c.id)}</small></>}><Face player={playerOf(p, c.id)} /><i aria-hidden="true">🚓</i></Show></span>}</For>
            <For each={seenAt(x, y)}>{([id, s]) => <span class={`fg-seen ${v().caught[id] ? 'caught' : p.tv && s.turn > 0 && s.turn === v().turn ? 'fresh' : ''}`}>{v().caught[id] ? '🚔' : '❓'}<small>{v().caught[id] ? 'preso' : p.tv ? ago(v().turn - s.turn) : s.turn ? `t${s.turn}` : 'início'}</small></span>}</For>
            <Show when={!p.tv && v().role === 'ladrao' && v().me?.x === x && v().me?.y === y}><span class="fg-me">🦹</span></Show>
            <For each={p.tv ? [] : at(v().pals, x, y)}>{() => <span class="fg-me">🦹</span>}</For>
            <For each={at(v().hidden, x, y)}>{() => <span class="fg-me">🦹</span>}</For>
          </button>
        )
      }}</For>
    </div>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const status = () => {
    if (v().phase === 'end') return v().winner === 'policia' ? '🚔 A polícia prendeu todo mundo!' : '🦹 Os ladrões escaparam!'
    if (v().phase === 'news') return v().news ?? ''
    if (v().role === 'ladrao') {
      if (v().caught[v().me?.id ?? '']) return '🚔 Você foi preso. Torça pelos comparsas!'
      return v().phase === 'thief' ? (v().mine ? 'Passo escolhido (pode trocar).' : '🦹 Sua vez: ande 1 casa (ou toque onde está para ficar).') : 'A polícia está se mexendo…'
    }
    return v().phase === 'police' ? (v().mine ? 'Movimento escolhido (pode trocar).' : '🚓 Sua vez: ande até 2 casas.') : 'O ladrão está se mexendo em segredo…'
  }
  return (
    <>
      <section class={`card fm-role fg-${v().role}`} data-testid="fg-role">
        <strong>{v().role === 'ladrao' ? '🦹 Você é ladrão' : '🚓 Você é polícia'}</strong>
        <span class="hint">Turno {v().turn} de {v().turns} · ladrão aparece em {untilReveal(v().turn, v().reveal)} turno(s)</span>
      </section>
      <p class="nv-status">{status()}</p>
      <Board {...p} />
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => (v().phase === 'thief' || v().phase === 'police' ? v().moved : undefined))
  const left = () => untilReveal(v().turn, v().reveal)
  // no turno da revelação, depois que o ladrão andou, ele já está à vista
  const showing = () => v().phase !== 'thief' && v().turn % v().reveal === 0
  const free = () => Object.keys(v().seen).filter((id) => !v().caught[id]).length
  // prisão ganha a tarja no centro; avistamento não cobre o mapa, que é o que importa ver
  const jailed = () => !!v().news?.startsWith('🚨')
  const now = () => {
    if (v().phase === 'news') return jailed() ? { cls: 'cop', emoji: '🚨', title: 'Ladrão preso!', text: 'O próximo turno já vai começar.' } : { cls: 'thief', emoji: '👀', title: 'Ladrão avistado!', text: 'Olhem o mapa: ele se esconde de novo no próximo turno.' }
    if (v().phase === 'end') return v().winner === 'policia' ? { cls: 'cop', emoji: '🚔', title: 'A polícia venceu!', text: 'Todos os ladrões foram presos.' } : { cls: 'thief', emoji: '🦹', title: 'Os ladrões escaparam!', text: 'O mapa mostra onde eles estavam.' }
    if (v().phase === 'thief') return { cls: 'thief', emoji: '🦹', title: 'Vez do ladrão', text: 'Ele anda 1 casa em segredo, pelo celular.' }
    return { cls: 'cop', emoji: '🚓', title: 'Vez da polícia', text: 'Cada policial anda até 2 casas. Pise na casa do ladrão para prender.' }
  }
  return (
    <div class="fg-tv">
      <div class="fg-map">
        <Board {...p} tv />
        <Show when={v().phase === 'news' && jailed()}><div class="fg-news" data-testid="fg-news"><Tarja text={v().news ?? ''} /></div></Show>
      </div>
      <aside class="fg-side">
        <section class={`fg-now ${now().cls}`} data-testid="fg-now">
          <span class="fg-big" aria-hidden="true">{now().emoji}</span>
          <div><h2>{now().title}</h2><p>{now().text}</p></div>
        </section>
        <Show when={v().phase !== 'end'}>
          <section class="fg-count" data-testid="fg-count">
            <Show when={showing()} fallback={<><b>{left()}</b><span>{left() === 1 ? 'turno' : 'turnos'} para o ladrão aparecer</span></>}>
              <b>👀</b><span>O ladrão apareceu! Veja o ❓ no mapa</span>
            </Show>
          </section>
        </Show>
        <section class="fg-turn">
          <span>Turno {v().turn} de {v().turns}<Show when={v().phase !== 'end'}> · {free()} {free() === 1 ? 'ladrão solto' : 'ladrões soltos'}</Show></span>
          <progress max={v().turns} value={v().turn} />
          <Show when={v().phase !== 'end'}><small>Se sobrar ladrão solto no fim, eles vencem.</small></Show>
        </section>
        <ul class="fg-legend">
          <li><i>🚓</i> polícia</li>
          <li><i>❓</i> visto aqui</li>
          <li><i class="maybe" /> pode estar aqui</li>
          <li><i>🏢</i> prédio: não passa</li>
        </ul>
      </aside>
    </div>
  )
}

export const fuga: GameUI = { Phone, Tv }
