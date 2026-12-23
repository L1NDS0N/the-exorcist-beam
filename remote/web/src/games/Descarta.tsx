import { For, Show, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { Icon } from '../components/Icon'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { Spot, Tarja } from '../components/games/Telao'
import { SUITS, face, suitInfo, suitName, type Suit } from '../lib/descarta'
import './descarta.css'

type Seat = { id: string; cards: number; called?: boolean; open?: boolean; total: number }
type View = {
  phase: 'play' | 'reveal'
  round: number
  target: number
  top: string
  suit: string
  stock: number
  turn: string
  dir: number
  pending?: number
  drew: boolean
  stack?: boolean
  seats: Seat[]
  last?: string
  hand?: string[]
  playable?: string[]
  winner?: string
  gained?: number
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

/** Forma do naipe (cor + desenho). */
function Pip(p: { suit: Suit; size?: number; x?: number; y?: number; fill?: string; opacity?: number }) {
  const s = () => (p.size ?? 24) / 24
  return (
    <g transform={`translate(${p.x ?? 0} ${p.y ?? 0}) scale(${s()})`} opacity={p.opacity ?? 1}>
      <path d={suitInfo[p.suit].path} fill={p.suit === 'o' ? 'none' : p.fill ?? suitInfo[p.suit].color} stroke={p.fill ?? suitInfo[p.suit].color} stroke-width={p.suit === 'o' || p.suit === 's' ? 2.4 : 1.2} stroke-linecap="round" stroke-linejoin="round" />
    </g>
  )
}

function SuitIcon(p: { suit: string }) {
  return <Show when={suitInfo[p.suit as Suit]}><svg viewBox="0 0 24 24" aria-hidden="true"><Pip suit={p.suit as Suit} /></svg></Show>
}

/** Carta desenhada em código: moldura escura, faixa diagonal do naipe e símbolo grande. */
export function CardSvg(p: { c: string; back?: boolean }) {
  const f = () => face(p.c)
  return (
    <svg viewBox="0 0 100 140" role="img" aria-label={p.back ? 'carta virada' : f().name}>
      <rect x="1" y="1" width="98" height="138" rx="12" fill="#1b1b2b" stroke="#fff" stroke-width="2" />
      <Show when={!p.back} fallback={<>
        <rect x="8" y="8" width="84" height="124" rx="8" fill="#2b2b48" />
        <For each={SUITS}>{(s, i) => <Pip suit={s} size={30} x={i() % 2 ? 56 : 14} y={i() < 2 ? 28 : 82} />}</For>
      </>}>
        <Show when={!f().wild} fallback={<For each={SUITS}>{(s, i) => <rect x={i() % 2 ? 50 : 8} y={i() < 2 ? 8 : 70} width="42" height="62" rx="6" fill={suitInfo[s].color} />}</For>}>
          <path d="M8 40 L92 8 L92 100 L8 132 Z" fill={f().color} />
          <Pip suit={f().suit!} size={64} x={18} y={38} fill="#fff" opacity={0.25} />
        </Show>
        <text x="50" y="86" text-anchor="middle" font-size={f().label.length > 1 ? '40' : '52'} font-weight="900" fill="#fff" stroke="#0008" stroke-width="2" paint-order="stroke" font-family="system-ui, sans-serif">{f().label}</text>
        <text x="14" y="26" font-size="18" font-weight="800" fill="#fff" font-family="system-ui, sans-serif">{f().label}</text>
        <Show when={f().suit}><Pip suit={f().suit!} size={16} x={72} y={116} fill="#fff" /></Show>
      </Show>
    </svg>
  )
}

function Card(p: { c: string; big?: boolean; huge?: boolean; fly?: boolean }) {
  return <span class={`ds-card ${p.big ? 'big' : ''} ${p.huge ? 'huge' : ''} ${p.fly ? 'fly' : ''}`}><CardSvg c={p.c} /></span>
}

function SuitTag(p: { suit: string }) {
  return <span class="ds-pip" data-testid="ds-suit"><SuitIcon suit={p.suit} /> {suitName(p.suit)}</span>
}

function Phone(p: P) {
  const v = () => view(p)
  const mine = () => v().phase === 'play' && v().turn === p.room.you
  const me = () => v().seats.find((s) => s.id === p.room.you)
  const [wild, setWild] = createSignal<string>()
  const play = (c: string) => (c.startsWith('*') ? setWild(c) : p.link.act('play', { card: c }))
  const catchable = () => v().seats.filter((s) => s.open && s.id !== p.room.you)
  return (
    <>
      <section class={`card ${mine() ? 'mine' : ''}`}>
        <span class="hint" data-testid="ds-turn">
          {v().phase === 'reveal' ? `${nameOf(p, v().winner)} descartou tudo! +${v().gained}` : mine() ? 'Sua vez!' : `Vez de ${nameOf(p, v().turn)}`}
        </span>
        <div class="ds-mesa"><Card c={v().top} big /> <span>vale <SuitTag suit={v().suit} /></span></div>
        <Show when={v().pending}><strong class="ds-pending">Compre {v().pending}{v().stack ? ' ou empilhe' : ''}</strong></Show>
        <Show when={v().last}><small class="muted">{v().last}</small></Show>
      </section>
      <Show when={catchable().length}>
        <For each={catchable()}>{(s) => <button class="ds-ultima" onClick={() => p.link.act('catch', s.id)}>Pegar {nameOf(p, s.id)}: não disse “Última!”</button>}</For>
      </Show>
      <Show when={wild()} keyed>{(c) => (
        <section class="card">
          <span class="hint">Escolha o naipe do {face(c).name}</span>
          <div class="ds-suits" role="group" aria-label="Naipe">
            <For each={SUITS}>{(s) => <button onClick={() => { p.link.act('play', { card: c, suit: s }); setWild(undefined) }}><SuitIcon suit={s} /> {suitInfo[s].name}</button>}</For>
          </div>
          <button class="g-skip" onClick={() => setWild(undefined)}>Cancelar</button>
        </section>
      )}</Show>
      <ul class="ds-hand" data-testid="hand" aria-label="Sua mão">
        <For each={v().hand ?? []}>{(c) => {
          const ok = () => mine() && !!v().playable?.includes(c)
          return <li><button class={`ds-card ${ok() ? 'ok' : ''}`} disabled={!ok()} onClick={() => play(c)}><CardSvg c={c} /></button></li>
        }}</For>
      </ul>
      <Show when={v().phase === 'play' && (v().hand?.length ?? 0) <= 2 && !me()?.called}>
        <button class="ds-ultima" onClick={() => p.link.act('ultima')}>Última!</button>
      </Show>
      <Show when={mine()}>
        <div class="g-two">
          <button disabled={v().drew && !v().pending} onClick={() => p.link.act('draw')}><Icon name="plus" /> {v().pending ? `Comprar ${v().pending}` : 'Comprar'}</button>
          <button disabled={!v().drew || !!v().pending} onClick={() => p.link.act('pass')}>Passar</button>
        </div>
      </Show>
      <Show when={p.room.control && !mine() && v().phase === 'play'}>
        <button class="g-skip" onClick={() => p.link.act('skip')}>Pular a vez de {nameOf(p, v().turn)}</button>
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  createEffect(() => v().top + v().round, (_, prev) => { if (prev !== undefined) sfx('pop') })
  return (
    <>
      <Show when={v().phase === 'reveal'} fallback={<Spot room={p.room} id={v().turn} caption={v().pending ? `compra ${v().pending}?` : 'está jogando'} />}>
        <Spot room={p.room} id={v().winner} caption="descartou tudo!" stamp={`+${v().gained}`} tone="green" />
      </Show>
      <div class="tv-center">
        <Show when={v().phase === 'reveal'}><Tarja emoji="🌈" text={`${nameOf(p, v().winner)} descartou tudo!`} testid="tv-ds-winner" /></Show>
        <div class="ds-mesa">
          <span class="ds-card huge" aria-label={`${v().stock} cartas no monte`}><CardSvg c="*W" back /></span>
          <Show when={v().top} keyed>{(c) => <span data-testid="tv-top"><Card c={c} huge fly /></span>}</Show>
          <span>
            <span class={`ds-dir ${v().dir < 0 ? 'rev' : ''}`} aria-label={v().dir < 0 ? 'sentido anti-horário' : 'sentido horário'}>{v().dir < 0 ? '↺' : '↻'}</span><br />
            vale <SuitTag suit={v().suit} />
          </span>
        </div>
        <Show when={v().pending}><strong class="ds-pending">+{v().pending} acumulado!</strong></Show>
        <p class="muted" data-testid="tv-last">{v().last || (v().target ? `Rodada ${v().round} · até ${v().target} pontos` : 'Rodada única')}</p>
        <ul class="ds-seats" data-testid="tv-seats">
          <For each={v().seats}>{(s) => (
            <li class={`${s.id === v().turn && v().phase === 'play' ? 'turn' : ''} ${s.cards === 1 ? 'one' : ''}`}>
              {nameOf(p, s.id)} <b>{s.cards}</b> 🂠{s.called ? ' · ÚLTIMA!' : ''}{v().target ? ` · ${s.total} pts` : ''}
            </li>
          )}</For>
        </ul>
      </div>
    </>
  )
}

export const descarta: GameUI = { Phone, Tv }
