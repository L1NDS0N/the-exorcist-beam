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

const SAVED = 'hy300.bingo'
const defaults = { mode: 'linha', theme: '', seconds: 8, mark: 'auto', words: '', cats: ['animais', 'frutas'] as string[] }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const set = (v: Partial<typeof defaults>) => setO((x) => ({ ...x, ...v }))
  const pick = (label: string, key: keyof typeof defaults, list: [string | number, string][]) => (
    <label class="field">{label}
      <select value={String(saved[key])} onChange={(e) => set({ [key]: typeof defaults[key] === 'number' ? Number(e.currentTarget.value) : e.currentTarget.value })}>
        <For each={list}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
      </select>
    </label>
  )
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const { cats, ...rest } = o()
    if (rest.theme !== 'web') return p.start(rest)
    const cards = (await fetchWords(cats, '')).map((w) => ({ word: w.word, theme: w.theme }))
    p.start({ ...rest, cards })
  }
  const toggle = (id: string, on: boolean) => set({ cats: on ? [...o().cats, id] : o().cats.filter((x) => x !== id) })
  return (
    <div class="g-options">
      <div class="g-two">
        {pick('Vale', 'mode', [['linha', 'Linha, coluna ou diagonal'], ['cheia', 'Cartela cheia']])}
        {pick('Bolas', 'theme', [['', 'Números (1 a 75)'], ['emoji', 'Emoji'], ['web', 'Palavras da internet'], ['meu', 'Minha lista']])}
        {pick('Sorteio', 'seconds', [[0, 'Manual (anfitrião)'], [5, 'A cada 5 s'], [8, 'A cada 8 s'], [12, 'A cada 12 s'], [20, 'A cada 20 s']])}
        {pick('Marcar', 'mark', [['auto', 'Automático'], ['manual', 'Na mão (mais emoção)']])}
      </div>
      <Show when={o().theme === 'meu'}>
        <label class="field">Itens (um por linha, pelo menos 30)
          <textarea rows="5" maxlength={3000} value={saved.words} onInput={(e) => set({ words: e.currentTarget.value })} />
        </label>
      </Show>
      <Show when={o().theme === 'web'}>
        <fieldset class="field g-cats"><legend>Categorias</legend>
          <For each={categories}>{(c) => (
            <label><input type="checkbox" checked={saved.cats.includes(c.id)} onChange={(e) => toggle(c.id, e.currentTarget.checked)} /> {c.name}</label>
          )}</For>
        </fieldset>
      </Show>
      <p class="hint" style={{ margin: 0 }}>Cada celular recebe uma cartela diferente. BINGO falso deixa a pessoa 3 bolas de castigo e tira 2 pontos.</p>
      <AsyncButton class="primary" run={go} disabled={o().theme === 'web' && !o().cats.length}>Começar</AsyncButton>
    </div>
  )
}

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

export const bingo: GameUI = { Phone, Tv, Options }
