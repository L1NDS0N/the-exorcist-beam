import { For, Show, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, Stamp, Tarja } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { categories, fetchWords } from '../lib/wordsource'
import { sfx } from '../lib/sound'

type Cell = { label: string; out?: boolean; marked?: boolean }
type View = {
  mode: 'linha' | 'cheia'
  mark: 'auto' | 'manual'
  themed?: boolean
  manual?: boolean
  phase: 'play' | 'won'
  last?: string
  /** Da mais nova para a mais velha. */
  history: string[]
  count: number
  total: number
  winner?: string
  event?: string
  card?: Cell[]
  block?: number
  line?: number[]
  winCard?: Cell[]
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
export const LETTERS = ['B', 'I', 'N', 'G', 'O']


function Card(p: { cells: Cell[]; themed?: boolean; line?: number[]; tap?: (i: number) => void }) {
  return (
    <div class={`bg-card ${p.themed ? 'themed' : ''}`} data-testid="bg-card">
      <Show when={!p.themed}><For each={LETTERS}>{(l) => <b class="bg-head">{l}</b>}</For></Show>
      <For each={p.cells}>{(c, i) => (
        <button class={`bg-cell ${c.marked ? 'marked' : ''} ${c.out && !c.marked ? 'out' : ''} ${p.line?.includes(i()) ? 'win' : ''} ${i() === 12 ? 'free' : ''}`}
          disabled={!p.tap || i() === 12} data-testid={`bg-cell-${i()}`} aria-pressed={String(!!c.marked) as 'true' | 'false'} onClick={() => p.tap?.(i())}>{c.label}</button>
      )}</For>
    </div>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  return (
    <Show when={v().phase === 'play'} fallback={
      <div class="g-big">
        <strong class="g-word">BINGO!</strong>
        <p>{v().winner === p.room.you ? 'Você venceu!' : `${nameOf(p, v().winner)} venceu`}</p>
      </div>
    }>
      <div class="bg">
        <p class="bg-last" data-testid="bg-last">{v().last ? <>Saiu <b>{v().last}</b></> : 'Esperando a primeira bola…'} <small class="muted">({v().count}/{v().total})</small></p>
        <Show when={v().event}><p class="hint" style={{ margin: 0 }}>{v().event}</p></Show>
        <Card cells={v().card ?? []} themed={v().themed} tap={v().mark === 'manual' ? (i) => p.link.act('mark', i) : undefined} />
        <button class="primary bg-shout" disabled={!!v().block} data-testid="bg-shout" onClick={() => p.link.act('bingo')}>
          {v().block ? `Castigo: ${v().block} bolas` : 'BINGO!'}
        </button>
        <Show when={v().manual && p.room.control}><button onClick={() => p.link.act('draw')} data-testid="bg-draw">Sortear bola</button></Show>
      </div>
    </Show>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  createEffect(() => v().count, (n, prev) => { if (prev !== undefined && n > prev) sfx('stamp') })
  return (
    <>
      <Show when={v().winner}><Spot room={p.room} id={v().winner} stamp="BINGO!" tone="yellow" /></Show>
      <div class="tv-center bg tv-bg">
        <Tarja emoji="🎱" text={v().phase === 'won' ? `${nameOf(p, v().winner)} fez BINGO!` : v().mode === 'cheia' ? 'Bingo: cartela cheia' : 'Bingo'} />
        <div class="bg-stage">
          <Show when={v().phase === 'play'} fallback={<Card cells={v().winCard ?? []} themed={v().themed} line={v().line} />}>
            <div class="bg-globe" aria-hidden="true"><For each={[0, 1, 2, 3, 4, 5]}>{(i) => <i style={{ '--i': i }} />}</For></div>
            <Show when={v().last} keyed fallback={<p class="tv-worth">{v().manual ? 'O anfitrião sorteia pelo celular' : 'Girando o globo…'}</p>}>
              {(b) => <strong class="bg-ball" data-testid="tv-bg-ball">{b}</strong>}
            </Show>
          </Show>
          <ol class="bg-history" data-testid="bg-history" aria-label="Bolas sorteadas">
            <For each={v().history.slice(0, 30)}>{(b) => <li>{b}</li>}</For>
          </ol>
        </div>
        <Show when={v().event}><Stamp text={v().event!} tone="red" /></Show>
        <p class="tv-worth">{v().count} de {v().total} bolas</p>
      </div>
    </>
  )
}

async function prepare(o: Record<string, unknown>) {
  const { cats, ...rest } = o as { cats: string[]; theme: string }
  if (rest.theme !== 'web') return rest
  const cards = (await fetchWords(cats, '')).map((w) => ({ word: w.word, theme: w.theme }))
  return { ...rest, cards }
}

export const bingo: GameUI = { Phone, Tv, prepare }
