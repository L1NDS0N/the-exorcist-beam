import { For, Show, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot } from '../components/games/Telao'

type View = {
  mode: 'facil' | 'dificil'
  phase: 'play' | 'done'
  round: number
  rounds: number
  x: string
  o: string
  turn: 'X' | 'O'
  /** Um texto de 9 letras por tabuleiro: X, O ou "." (vazia). */
  cells: string[]
  /** Dono de cada tabuleiro pequeno: X, O, D (velha) ou ".". */
  small: string
  /** Tabuleiro onde se joga agora; -1 = qualquer. */
  next: number
  last: [number, number]
  winner?: 'X' | 'O' | 'D'
  line?: number[]
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const who = (p: P, m: string) => nameOf(p, m === 'X' ? view(p).x : view(p).o)
const N9 = [0, 1, 2, 3, 4, 5, 6, 7, 8]

const SAVED = 'hy300.velha'

function Options(p: { start: (o: unknown) => void }) {
  let saved = { mode: 'facil', rounds: 1 }
  try { saved = { ...saved, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [mode, setMode] = createSignal(saved.mode)
  const [rounds, setRounds] = createSignal(saved.rounds)
  const go = () => { const o = { mode: mode(), rounds: rounds() }; localStorage.setItem(SAVED, JSON.stringify(o)); p.start(o) }
  const seg = (v: string, label: string, tip: string) => (
    <button type="button" aria-pressed={String(mode() === v) as 'true' | 'false'} data-tip={tip} onClick={() => setMode(v)}>{label}</button>
  )
  return (
    <div class="g-options">
      <div class="seg" role="group" aria-label="Dificuldade">
        {seg('facil', 'Fácil', 'Jogo da velha clássico, 3 por 3')}
        {seg('dificil', 'Difícil', '9 tabuleiros num só: a casa jogada decide onde o outro joga')}
      </div>
      <label class="field">Partidas
        <select value={String(saved.rounds)} onChange={(e) => setRounds(Number(e.currentTarget.value))}>
          <For each={[1, 3, 5]}>{(n) => <option value={String(n)}>{n === 1 ? '1 partida' : `Melhor de ${n}`}</option>}</For>
        </select>
      </label>
      <p class="hint" style={{ margin: 0 }}>
        {mode() === 'dificil'
          ? 'A casa que você joga manda o adversário para o tabuleiro pequeno do mesmo lugar. Ganha quem fechar 3 tabuleiros em linha.'
          : 'Os dois primeiros da sala jogam; os outros assistem. Quem começa alterna a cada partida.'}
      </p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

/** Tabuleiro (grande, no difícil). Com `play`, as casas livres e permitidas viram botões. */
function Board(p: P & { play?: (b: number, c: number) => void; mine?: string }) {
  const v = () => view(p)
  const open = (b: number) => v().phase === 'play' && v().small[b] === '.' && (v().next < 0 || v().next === b)
  const small = (b: number) => (
    <div class={`vl-small ${open(b) && v().mode === 'dificil' ? 'next' : ''} ${v().small[b] !== '.' ? 'closed' : ''} ${v().line?.includes(b) && v().mode === 'dificil' ? 'win' : ''}`}
      data-testid={`board-${b}`} data-owner={v().small[b]}>
      <For each={N9}>{(c) => {
        const m = () => v().cells[b]?.[c] ?? '.'
        const can = () => !!p.play && p.mine === v().turn && m() === '.' && open(b)
        const cls = () => `vl-cell ${m() === 'X' ? 'x' : m() === 'O' ? 'o' : ''} ${v().last[0] === b && v().last[1] === c ? 'last' : ''} ${v().mode === 'facil' && v().line?.includes(c) ? 'win' : ''}`
        return (
          <Show when={p.play} fallback={<span class={cls()} data-testid={`cell-${b}-${c}`}>{m() === '.' ? '' : m()}</span>}>
            <button class={cls()} disabled={!can()} data-testid={`cell-${b}-${c}`} aria-label={`Casa ${c + 1}${v().mode === 'dificil' ? ` do tabuleiro ${b + 1}` : ''}`}
              onClick={() => p.play!(b, c)}>{m() === '.' ? '' : m()}</button>
          </Show>
        )
      }}</For>
      <Show when={v().mode === 'dificil' && v().small[b] !== '.'}><b class={`vl-owner ${v().small[b] === 'X' ? 'x' : v().small[b] === 'O' ? 'o' : ''}`}>{v().small[b] === 'D' ? '#' : v().small[b]}</b></Show>
    </div>
  )
  return (
    <Show when={v().mode === 'dificil'} fallback={<div class="vl-board easy">{small(0)}</div>}>
      <div class="vl-board ultimate"><For each={N9}>{(b) => small(b)}</For></div>
    </Show>
  )
}

function Status(p: P) {
  const v = () => view(p)
  const mine = () => (p.room.you === v().x ? 'X' : p.room.you === v().o ? 'O' : '')
  const text = () => {
    if (v().winner === 'D') return 'Deu velha!'
    if (v().winner) return v().winner === mine() ? 'Você venceu!' : `${who(p, v().winner!)} venceu!`
    if (mine() === v().turn) return v().next >= 0 && v().mode === 'dificil' ? `Sua vez, no tabuleiro ${v().next + 1}` : 'Sua vez'
    return `Vez de ${who(p, v().turn)} (${v().turn})`
  }
  return <p class="vl-status" data-testid="vl-status">{text()}</p>
}

function Players(p: P) {
  const v = () => view(p)
  return (
    <p class="vl-players">
      <span class="x"><b>X</b> {nameOf(p, v().x)}</span>
      <span class="muted">{v().rounds > 1 ? `Partida ${v().round} de ${v().rounds}` : 'contra'}</span>
      <span class="o"><b>O</b> {nameOf(p, v().o)}</span>
    </p>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const playing = () => p.room.you === v().x || p.room.you === v().o
  return (
    <div class="vl">
      <Players {...p} />
      <Status {...p} />
      <Board {...p} mine={p.room.you === v().x ? 'X' : 'O'} play={playing() ? (b, c) => p.link.act('play', { b, c }) : undefined} />
      <Show when={!playing()}><p class="hint" style={{ margin: 0, 'text-align': 'center' }}>Você está assistindo. Acompanhe no telão.</p></Show>
    </div>
  )
}

function Tv(p: P) {
  const winner = () => { const w = view(p).winner; return w === 'X' ? view(p).x : w === 'O' ? view(p).o : undefined }
  return (
    <div class="vl tv-vl">
      <Show when={winner()}><Spot room={p.room} id={winner()} stamp="VENCEDOR!" tone="yellow" /></Show>
      <Players {...p} />
      <Status {...p} />
      <Board {...p} />
    </div>
  )
}

export const velha: GameUI = { Phone, Tv, Options }
