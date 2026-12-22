import { For, Match, Show, Switch, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { levelChoices, withDeck, wordThemes } from '../lib/decks'
import { teamNames, useLeft } from './Mimica'

type View = {
  phase: 'ready' | 'hide' | 'act' | 'end'
  guesser: string
  theme?: string
  /** Telão e sala; nunca no celular de quem está de costas. */
  word?: string
  lap: number
  laps: number
  mode: 'solo' | 'times'
  seconds: number
  skips: number
  words: { word: string; hit: boolean }[]
  teams?: string[][]
  tscore: [number, number]
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

const SAVED = 'hy300.costas'
const defaults = { theme: '', level: 'facil', seconds: 60, mode: 'solo', laps: 1, skips: 3 }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const pick = (label: string, key: keyof typeof defaults, list: [string | number, string][]) => (
    <label class="field">{label}
      <select value={String(saved[key])} onChange={(e) => setO((x) => ({ ...x, [key]: typeof defaults[key] === 'number' ? Number(e.currentTarget.value) : e.currentTarget.value }))}>
        <For each={list}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
      </select>
    </label>
  )
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    p.start(await withDeck('megasenha', o()))
  }
  return (
    <div class="g-options">
      <div class="g-two">
        {pick('Modo', 'mode', [['solo', 'Cada um por si'], ['times', 'Dois times']])}
        {pick('Tempo por vez', 'seconds', [[45, '45 s'], [60, '60 s'], [90, '90 s']])}
        {pick('Tema', 'theme', wordThemes)}
        {pick('Dificuldade', 'level', levelChoices)}
        {pick('Voltas', 'laps', [1, 2, 3, 4].map((n) => [n, n === 1 ? '1 volta' : `${n} voltas`]))}
        {pick('Pulos por vez', 'skips', [0, 1, 3, 5, 9].map((n) => [n, n ? `${n}` : 'Sem pulo']))}
      </div>
      <p class="hint" style={{ margin: 0 }}>Quem adivinha fica de costas para o telão. A sala vê a palavra e só pode fazer sons e gestos: nada de falar a palavra! Quem está de frente marca o acerto. Dá para jogar com um celular só (o do anfitrião).</p>
      <AsyncButton class="primary" run={go}>Começar</AsyncButton>
    </div>
  )
}

function Words(p: P) {
  return (
    <ul class="mm-words">
      <For each={view(p).words} keyed={false}>{(w) => <li class={w().hit ? 'hit' : 'miss'}>{w().hit ? '✔' : '✖'} {w().word || '???'}</li>}</For>
    </ul>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => v().guesser === p.room.you
  const left = useLeft(p)
  const helper = () => !me() && (!v().teams || p.room.control || v().teams!.some((t) => t.includes(v().guesser) && t.includes(p.room.you ?? '')))
  return (
    <Switch>
      <Match when={v().phase === 'end'}>
        <div class="g-big"><p class="muted">Fim da vez de {nameOf(p, v().guesser)}</p><Words {...p} />
          <Show when={v().gained?.[p.room.you ?? '']}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show></div>
      </Match>
      <Match when={v().phase === 'ready'}>
        <div class="g-big">
          <p>{me() ? 'Sua vez de adivinhar!' : <><b>{nameOf(p, v().guesser)}</b> vai adivinhar</>}</p>
          <p class="muted">Fique de costas para o telão.</p>
          <Show when={me() || p.room.control}><button class="primary mm-go" onClick={() => p.link.act('go')}>{me() ? 'Estou de costas' : `${nameOf(p, v().guesser)} está de costas`}</button></Show>
          <Show when={p.room.control && !me()}><button class="g-skip" onClick={() => p.link.act('pass')}>Pular a vez</button></Show>
        </div>
      </Match>
      <Match when={v().phase === 'hide'}>
        <div class="g-big mm-hide"><p>{me() ? 'Não olhe o telão!' : 'Preparar…'}</p><strong class="mm-clock">{left() || 1}</strong></div>
      </Match>
      <Match when={me()}>
        <div class="g-big"><p>Adivinhe em voz alta!</p><strong class="mm-clock">{left()}</strong><p class="muted">{v().theme}</p><p class="muted">A sala marca os acertos.</p></div>
      </Match>
      <Match when={v().phase === 'act'}>
        <section class="card mm-card">
          <span class="hint">{v().theme} · {left()} s</span>
          <strong class="g-word mm-word">{v().word}</strong>
        </section>
        <Show when={helper()} fallback={<p class="muted">Torça pelo outro time (sem soprar!)</p>}>
          <div class="mm-acts">
            <button class="primary" onClick={() => p.link.act('hit')}>Acertou!</button>
            <button class="g-skip" disabled={!v().skips} onClick={() => p.link.act('skip')}>Pular ({v().skips})</button>
          </div>
        </Show>
        <Words {...p} />
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  const left = useLeft(p)
  const team = () => v().teams?.findIndex((t) => t.includes(v().guesser)) ?? -1
  return (
    <>
      <Show when={v().phase !== 'end'}><Spot room={p.room} id={v().guesser} caption={v().phase === 'act' ? 'está de costas' : 'vai adivinhar'} /></Show>
      <div class="tv-ms-head">
        <p><b>{nameOf(p, v().guesser)}</b>{team() >= 0 ? ` · time ${teamNames[team()]}` : ''}</p>
        <p class="muted">Volta {v().lap} de {v().laps}</p>
      </div>
      <Show when={v().mode === 'times'}>
        <div class="mm-teams"><span class="lilas">{teamNames[0]} {v().tscore[0]}</span><span class="dourado">{teamNames[1]} {v().tscore[1]}</span></div>
      </Show>
      <div class="tv-center">
        <Switch>
          <Match when={v().phase === 'ready'}><p>{nameOf(p, v().guesser)}, fique de costas para o telão!</p><strong class="mm-big">{left()}</strong></Match>
          <Match when={v().phase === 'hide'}><p>Sem espiar…</p><strong class="mm-big">{left() || 1}</strong></Match>
          <Match when={v().phase === 'act'}>
            <p class="tv-theme">{v().theme} · só sons e gestos!</p>
            <strong class="tv-word cs-word">{v().word}</strong>
            <strong class={`mm-big ${left() <= 10 ? 'hurry' : ''}`}>{left()}</strong>
            <p>{v().words.filter((w) => w.hit).length} acerto(s)</p>
          </Match>
          <Match when={v().phase === 'end'}><p>Acabou o tempo!</p><Words {...p} /></Match>
        </Switch>
      </div>
    </>
  )
}

export const costas: GameUI = { Phone, Tv, Options }
