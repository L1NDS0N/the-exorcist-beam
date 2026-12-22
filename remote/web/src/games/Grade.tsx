import { For, Match, Show, Switch, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { AsyncButton } from '../components/AsyncButton'
import { categories, fetchWords } from '../lib/wordsource'
import { levels, themes } from './Infiltrado'
import { teamNames, useLeft } from './Mimica'
import { clueProblem, tally } from '../lib/grade'

export type GradeView = {
  phase: 'teams' | 'clue' | 'guess' | 'done'
  teams: [string[], string[]]
  masters: [string, string]
  turn: number
  /** kind: 0 lilás, 1 dourado, 2 neutra, 3 maldita; -1 = segredo (só mestres veem). */
  cells?: { word: string; kind: number; open: boolean }[]
  clue: { team: number; word: string; n: number }
  left: number
  votes?: Record<string, number>
  remaining: [number, number]
  winner: number
  why?: 'todas' | 'maldita' | 'saiu'
  log?: { team: number; word: string; n: number }[]
  master: boolean
  team: number
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as GradeView
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const tone = ['lilas', 'dourado', 'neutra', 'maldita']

const SAVED = 'hy300.grade'
const defaults = { theme: '', level: 'facil', clue: 0, vote: 60, aiMaster: false, web: false, cats: ['animais', 'objetos', 'comidas'] as string[] }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const set = (v: Partial<typeof defaults>) => setO((x) => ({ ...x, ...v }))
  const pick = (label: string, key: 'theme' | 'level' | 'clue' | 'vote', list: [string | number, string][]) => (
    <label class="field">{label}
      <select value={String(saved[key])} onChange={(e) => set({ [key]: typeof defaults[key] === 'number' ? Number(e.currentTarget.value) : e.currentTarget.value })}>
        <For each={list}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
      </select>
    </label>
  )
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const { cats, web, ...rest } = o()
    if (!web) return p.start(rest)
    const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
    p.start({ ...rest, cards })
  }
  const toggle = (id: string, on: boolean) => set({ cats: on ? [...o().cats, id] : o().cats.filter((x) => x !== id) })
  return (
    <div class="g-options">
      <div class="g-two">
        <Show when={!o().web}>{pick('Tema', 'theme', themes)}</Show>
        {pick('Dificuldade', 'level', levels)}
        {pick('Tempo do mestre', 'clue', [[0, 'Sem tempo'], [60, '60 s'], [120, '2 min']])}
        {pick('Tempo de votação', 'vote', [[0, 'Sem tempo'], [30, '30 s'], [60, '60 s'], [90, '90 s']])}
      </div>
      <label><input type="checkbox" checked={saved.aiMaster} onChange={(e) => set({ aiMaster: e.currentTarget.checked })} /> A IA pode ser mestre</label>
      <label><input type="checkbox" checked={saved.web} onChange={(e) => set({ web: e.currentTarget.checked })} /> Palavras da internet</label>
      <Show when={o().web}>
        <fieldset class="field g-cats"><legend>Categorias (sem internet, usa o baralho do projetor)</legend>
          <For each={categories}>{(c) => (
            <label><input type="checkbox" checked={saved.cats.includes(c.id)} onChange={(e) => toggle(c.id, e.currentTarget.checked)} /> {c.name}</label>
          )}</For>
        </fieldset>
      </Show>
      <p class="hint" style={{ margin: 0 }}>Pelo menos 4 pessoas. Os times e os mestres são sorteados; o anfitrião pode sortear de novo.</p>
      <AsyncButton class="primary" run={go} disabled={o().web && !o().cats.length}>Começar</AsyncButton>
    </div>
  )
}

function Teams(p: P) {
  return (
    <div class="gd-teams">
      <For each={[0, 1]}>{(t) => (
        <section class={`gd-team ${tone[t]}`}>
          <h3>{teamNames[t]} <small>{view(p).remaining[t]} restam</small></h3>
          <ul><For each={view(p).teams[t]}>{(id) => <li>{nameOf(p, id)}{id === view(p).masters[t] ? ' 🔮 mestre' : ''}</li>}</For></ul>
        </section>
      )}</For>
    </div>
  )
}

/** A grade. Com `vote`, cada palavra fechada vira botão de voto. */
function Board(p: P & { vote?: (i: number) => void; mine?: number }) {
  const counts = () => tally(view(p).votes)
  return (
    <div class="gd-grid" data-testid="gd-grid">
      <For each={view(p).cells ?? []}>{(c, i) => (
        <button type="button" class={`gd-cell ${c.kind >= 0 ? tone[c.kind] : ''} ${c.open ? 'open' : ''} ${p.mine === i() ? 'mine' : ''}`}
          disabled={!p.vote || c.open} onClick={() => p.vote?.(i())}>
          <span>{c.kind === 3 && (c.open || view(p).master || view(p).phase === 'done') ? '💀 ' : ''}{c.word}</span>
          <Show when={counts()[i()]}>{(n) => <b class="gd-votes">{n()}</b>}</Show>
        </button>
      )}</For>
    </div>
  )
}

function ClueForm(p: P) {
  const [word, setWord] = createSignal('')
  const [n, setN] = createSignal(1)
  const problem = () => clueProblem(word(), (view(p).cells ?? []).map((c) => c.word))
  const send = (e: Event) => { e.preventDefault(); if (!problem()) p.link.act('clue', { word: word().trim(), n: n() }) }
  return (
    <form class="g-say" onSubmit={send}>
      <input aria-label="Pista" placeholder="Pista de uma palavra" maxlength={30} autocomplete="off" value={word()} onInput={(e) => setWord(e.currentTarget.value)} />
      <select aria-label="Quantas palavras" value={String(n())} onChange={(e) => setN(Number(e.currentTarget.value))}>
        <For each={[1, 2, 3, 4, 5, 6, 7, 8, 9]}>{(x) => <option value={String(x)}>{x}</option>}</For>
      </select>
      <button class="primary" type="submit" disabled={!!problem()}>Dar pista</button>
      <Show when={word().trim() && problem()}><p class="hint" style={{ margin: 0 }}>{problem()}</p></Show>
    </form>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const mine = () => v().votes?.[p.room.you ?? '']
  const myTurn = () => v().team === v().turn
  const iAmMaster = () => v().masters[v().turn] === p.room.you
  const voter = () => myTurn() && v().phase === 'guess' && (!v().master || v().teams[v().turn].length === 1)
  return (
    <Switch>
      <Match when={v().phase === 'teams'}>
        <Teams {...p} />
        <Show when={p.room.control}>
          <div class="mm-acts">
            <button onClick={() => p.link.act('shuffle')}>Sortear de novo</button>
            <button class="primary" onClick={() => p.link.act('go')}>Começar</button>
          </div>
        </Show>
      </Match>
      <Match when={v().phase === 'done'}>
        <div class="g-big"><strong class="g-word">{v().winner === v().team ? 'Seu time venceu!' : `Time ${teamNames[v().winner]} venceu`}</strong>
          <p class="muted">{v().why === 'maldita' ? 'Alguém tocou na palavra maldita 💀' : v().why === 'saiu' ? 'O outro time ficou vazio' : 'Revelou todas as suas palavras'}</p></div>
        <Board {...p} />
      </Match>
      <Match when={true}>
        <p class={`gd-turn ${tone[v().turn]}`}>Vez do time {teamNames[v().turn]}{v().team >= 0 ? (myTurn() ? ' (o seu!)' : '') : ''}</p>
        <Show when={v().phase === 'guess'}><p class="gd-clue"><b>{v().clue.word}</b> {v().clue.n} <small>· ainda cabem {v().left}</small></p></Show>
        <Show when={v().master}><p class="hint" style={{ margin: 0 }}>Você é mestre: só você e o outro mestre veem as cores. Não entregue nada!</p></Show>
        <Show when={v().phase === 'clue' && iAmMaster()}><ClueForm {...p} /></Show>
        <Show when={v().phase === 'clue' && !iAmMaster()}><p class="muted">{nameOf(p, v().masters[v().turn])} está pensando na pista…</p></Show>
        <Board {...p} vote={voter() ? (i) => p.link.act('vote', i) : undefined} mine={mine()} />
        <Show when={voter()}>
          <button class="g-skip" disabled={v().left > v().clue.n} onClick={() => p.link.act('vote', -1)}>{mine() === -1 ? 'Votou para passar' : 'Votar para passar a vez'}</button>
        </Show>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  const left = useLeft(p)
  return (
    <div class="gd-tv">
      <Teams {...p} />
      <Switch>
        <Match when={v().phase === 'teams'}><p class="tv-center">Times sorteados! O anfitrião começa quando todos estiverem prontos.</p></Match>
        <Match when={true}>
          <p class={`gd-turn ${tone[v().turn]}`}>
            <Show when={v().phase === 'done'} fallback={<>Vez do time {teamNames[v().turn]}{v().phase === 'guess' ? <> · pista <b>{v().clue.word} {v().clue.n}</b></> : ' · o mestre pensa…'}<Show when={p.room.deadline}> · {left()} s</Show></>}>
              Time {teamNames[v().winner]} venceu{v().why === 'maldita' ? ' (palavra maldita 💀)' : ''}!
            </Show>
          </p>
          <Board {...p} />
        </Match>
      </Switch>
    </div>
  )
}

export const grade: GameUI = { Phone, Tv, Options }
