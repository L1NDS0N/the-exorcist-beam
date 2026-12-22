import { For, Show, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { reachable, untilReveal, type Cell } from '../lib/fuga'
import type { GameUI } from '.'
import { Tarja, useAnswered } from '../components/games/Telao'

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
const initial = (p: P, id: string) => nameOf(p, id).slice(0, 2)

const SAVED = 'hy300.fuga'
function Options(p: { start: (o: unknown) => void }) {
  let saved = { turns: 15, reveal: 3 }
  try { saved = { ...saved, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* padrão */ }
  const [o, setO] = createSignal(saved)
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Turnos
          <select value={String(saved.turns)} onChange={(e) => setO((x) => ({ ...x, turns: Number(e.currentTarget.value) }))}>
            <For each={[10, 15, 20]}>{(n) => <option value={String(n)}>{n}</option>}</For>
          </select>
        </label>
        <label class="field">Ladrão aparece a cada
          <select value={String(saved.reveal)} onChange={(e) => setO((x) => ({ ...x, reveal: Number(e.currentTarget.value) }))}>
            <For each={[2, 3, 4]}>{(n) => <option value={String(n)}>{n} turnos</option>}</For>
          </select>
        </label>
      </div>
      <p class="hint" style={{ margin: 0 }}>Um ladrão (dois com 5 ou mais) anda 1 casa por turno em segredo pelo celular e só aparece no telão de tempos em tempos. A polícia anda até 2 casas às claras e prende pisando na casa dele. Se o ladrão escapar até o último turno, vence.</p>
      <button class="primary" onClick={() => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }}>Começar</button>
    </div>
  )
}

/** O mapa: no telão só mostra; no celular, toca numa casa destacada para andar. */
function Board(p: P & { tv?: boolean }) {
  const v = () => view(p)
  const myTurn = () => !p.tv && !!v().me && ((v().phase === 'thief' && v().role === 'ladrao' && !v().caught[v().me!.id]) || (v().phase === 'police' && v().role === 'policia'))
  const reach = () => (myTurn() ? reachable(v().n, v().walls, [v().me!.x, v().me!.y], v().role === 'ladrao' ? 1 : 2) : new Set<string>())
  const cells = () => Array.from({ length: v().n * v().n }, (_, i) => [i % v().n, Math.floor(i / v().n)] as Cell)
  const at = (list: Piece[] | null | undefined, x: number, y: number) => (list ?? []).filter((c) => c.x === x && c.y === y)
  const wall = (x: number, y: number) => v().walls.some((w) => w[0] === x && w[1] === y)
  const seenAt = (x: number, y: number) => Object.entries(v().seen).filter(([, s]) => s.x === x && s.y === y)
  return (
    <div class={`fg-board ${p.tv ? 'tv' : ''}`} style={{ '--n': v().n }} data-testid="fg-board">
      <For each={cells()}>{([x, y]) => {
        const k = `${x},${y}`
        return (
          <button class={`fg-cell ${wall(x, y) ? 'wall' : ''} ${reach().has(k) ? 'can' : ''} ${v().mine?.x === x && v().mine?.y === y ? 'chosen' : ''}`}
            disabled={!reach().has(k)} aria-label={`Casa ${x + 1},${y + 1}`} onClick={() => p.link.act('move', { x, y })}>
            <Show when={wall(x, y)}>🏢</Show>
            <For each={at(v().cops, x, y)}>{(c) => <span class="fg-cop">🚓<small>{initial(p, c.id)}</small></span>}</For>
            <For each={seenAt(x, y)}>{([id, s]) => <span class={`fg-seen ${v().caught[id] ? 'caught' : ''}`}>{v().caught[id] ? '🚔' : '❓'}<small>{s.turn ? `t${s.turn}` : 'início'}</small></span>}</For>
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
  return (
    <div class="tv-center fg-tv">
      <p class="muted">🗺️ Turno {v().turn} de {v().turns} · ladrão aparece a cada {v().reveal} turnos</p>
      <Show when={v().phase === 'end'} fallback={
        <Tarja emoji={v().phase === 'news' ? '🚨' : v().phase === 'thief' ? '🦹' : '🚓'} text={v().phase === 'news' ? (v().news ?? '') : v().phase === 'thief' ? 'Ladrão se movendo em segredo…' : 'Polícia, cerquem o ladrão!'} />
      }>
        <Tarja emoji={v().winner === 'policia' ? '🚔' : '🦹'} text={v().winner === 'policia' ? 'A polícia venceu!' : 'Os ladrões escaparam!'} />
      </Show>
      <Board {...p} tv />
      <Show when={v().news && v().phase !== 'news'}><p class="muted">{v().news}</p></Show>
    </div>
  )
}

export const fuga: GameUI = { Phone, Tv, Options }
