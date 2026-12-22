import { For, Show, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { Icon } from '../components/Icon'
import type { GameUI } from '.'
import { Spot, Tarja } from '../components/games/Telao'

type View = {
  phase: 'play' | 'reveal'
  round: number
  rounds: number
  /** Carta da mesa, ex. "10♥". */
  top: string
  /** Naipe valendo (muda com o 8). */
  suit: string
  stock: number
  turn: string
  drew: boolean
  seats: { id: string; cards: number }[]
  last?: string
  /** Só no celular do dono. */
  hand?: string[]
  playable?: string[]
  winner?: string
  gained?: number
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const SUITS = ['♠', '♥', '♦', '♣']
const suitName: Record<string, string> = { '♠': 'espadas', '♥': 'copas', '♦': 'ouros', '♣': 'paus' }
const red = (c: string) => c.endsWith('♥') || c.endsWith('♦')

const SAVED = 'hy300.oito'

function Options(p: { start: (o: unknown) => void }) {
  let saved = { rounds: 1 }
  try { saved = { ...saved, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [rounds, setRounds] = createSignal(saved.rounds)
  const go = () => { const o = { rounds: rounds() }; localStorage.setItem(SAVED, JSON.stringify(o)); p.start(o) }
  return (
    <div class="g-options">
      <label class="field">Rodadas
        <select value={String(saved.rounds)} onChange={(e) => setRounds(Number(e.currentTarget.value))}>
          <For each={[1, 2, 3, 5]}>{(n) => <option value={String(n)}>{n === 1 ? '1 rodada' : `${n} rodadas`}</option>}</For>
        </select>
      </label>
      <p class="hint" style={{ margin: 0 }}>Jogue uma carta do mesmo naipe ou do mesmo valor da mesa. O 8 vale sempre e você escolhe o naipe. Sem jogada, compre uma. Quem esvaziar a mão primeiro ganha os pontos das cartas dos outros.</p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

function Card(p: { c: string; big?: boolean }) {
  return <span class={`oc-card ${red(p.c) ? 'red' : ''} ${p.big ? 'big' : ''}`}>{p.c}</span>
}

function Phone(p: P) {
  const v = () => view(p)
  const mine = () => v().phase === 'play' && v().turn === p.room.you
  const [eight, setEight] = createSignal<string>()
  const play = (c: string) => {
    if (c.startsWith('8')) setEight(c)
    else p.link.act('play', { card: c })
  }
  return (
    <>
      <section class={`card oc-table ${mine() ? 'mine' : ''}`}>
        <span class="hint" data-testid="oito-turn">
          {v().phase === 'reveal' ? `${nameOf(p, v().winner)} bateu! +${v().gained}` : mine() ? 'Sua vez!' : `Vez de ${nameOf(p, v().turn)}`}
        </span>
        <div class="oc-mesa"><Card c={v().top} big /> <span class="oc-suit">vale <b class={red(v().suit) ? 'red' : ''}>{v().suit}</b> {suitName[v().suit]}</span></div>
        <Show when={v().last}><small class="muted">{v().last}</small></Show>
      </section>
      <Show when={eight()} keyed>{(c) => (
        <section class="card">
          <span class="hint">Escolha o naipe do {c}</span>
          <div class="oc-suits" role="group" aria-label="Naipe">
            <For each={SUITS}>{(s) => <button class={red(s) ? 'red' : ''} onClick={() => { p.link.act('play', { card: c, suit: s }); setEight(undefined) }}>{s} {suitName[s]}</button>}</For>
          </div>
          <button class="g-skip" onClick={() => setEight(undefined)}>Cancelar</button>
        </section>
      )}</Show>
      <ul class="oc-hand" data-testid="hand" aria-label="Sua mão">
        <For each={v().hand ?? []}>{(c) => (
          <li><button class={`oc-card ${red(c) ? 'red' : ''}`} disabled={!mine() || !v().playable?.includes(c)} onClick={() => play(c)}>{c}</button></li>
        )}</For>
      </ul>
      <Show when={mine()}>
        <div class="g-two">
          <button disabled={v().drew} onClick={() => p.link.act('draw')}><Icon name="plus" /> Comprar</button>
          <button disabled={!v().drew} onClick={() => p.link.act('pass')}>Passar</button>
        </div>
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  return (
    <>
      <Show when={v().phase === 'reveal'} fallback={<Spot room={p.room} id={v().turn} caption="está jogando" />}>
        <Spot room={p.room} id={v().winner} caption="bateu!" stamp={`+${v().gained}`} tone="green" />
      </Show>
      <div class="tv-center oc-tv">
        <Show when={v().phase === 'reveal'}><Tarja emoji="🃏" text={`${nameOf(p, v().winner)} bateu!`} testid="tv-oito-winner" /></Show>
        <div class="oc-mesa">
          <span class="oc-card back" aria-label={`${v().stock} cartas no monte`}>{v().stock}</span>
          <span data-testid="tv-top"><Card c={v().top} big /></span>
          <span class="oc-suit">vale <b class={red(v().suit) ? 'red' : ''} data-testid="tv-suit">{v().suit}</b></span>
        </div>
        <p class="muted" data-testid="tv-last">{v().last || `Rodada ${v().round} de ${v().rounds}`}</p>
        <ul class="oc-seats" data-testid="tv-seats">
          <For each={v().seats}>{(s) => (
            <li class={s.id === v().turn && v().phase === 'play' ? 'turn' : ''}>{nameOf(p, s.id)} <b>{s.cards}</b> 🂠</li>
          )}</For>
        </ul>
      </div>
    </>
  )
}

export const oito: GameUI = { Phone, Tv, Options }
