import { For, Show, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, Tarja } from '../components/games/Telao'
import { levels, themes } from './Infiltrado'
import { AsyncButton } from '../components/AsyncButton'
import { withDeck } from '../lib/decks'

type View = {
  phase: 'hint' | 'guess' | 'reveal'
  lap: number
  laps: number
  teams: string[][]
  team: number
  giver: string
  theme?: string
  /** Só para quem dá as dicas, até revelar. */
  word?: string
  /** "" = tempo da dica acabou. */
  hints: string[]
  /** Chutes errados; "" = tempo do chute acabou. */
  misses: string[]
  max: number
  /** Quanto cada um da dupla ganha se acertar agora. */
  worth: number
  won?: boolean
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const teamName = (p: P, i: number) => (view(p).teams[i] ?? []).map((id) => nameOf(p, id)).join(' + ')

const SAVED = 'hy300.duplas'
const defaults = { theme: '', level: '', laps: 2, seconds: 40, hints: 5 }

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
  const go = async () => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(await withDeck('duplas', o())) }
  return (
    <div class="g-options">
      <div class="g-two">
        {pick('Tema', 'theme', themes)}
        {pick('Dificuldade', 'level', levels)}
        {pick('Voltas', 'laps', [1, 2, 3, 4, 5].map((n) => [n, n === 1 ? '1 volta' : `${n} voltas`]))}
        {pick('Dicas por palavra', 'hints', [3, 5, 7].map((n) => [n, `${n} dicas`]))}
        {pick('Tempo por dica e chute', 'seconds', [[0, 'Sem tempo'], [20, '20 s'], [40, '40 s'], [60, '60 s']])}
      </div>
      <p class="hint" style={{ margin: 0 }}>As duplas são sorteadas; com número ímpar, uma vira trio. Em cada volta, todos dão dicas uma vez.</p>
      <AsyncButton class="primary" run={go}>Começar</AsyncButton>
    </div>
  )
}

/** Dicas e chutes intercalados: dica 1, chute 1, dica 2… */
function Board(p: P) {
  const v = () => view(p)
  return (
    <ol class="g-hints" data-testid="hints">
      <For each={v().hints} keyed={false} fallback={<li class="none">Nenhuma dica ainda</li>}>
        {(h, i) => (
          <li class={h() ? '' : 'none'}>
            <small>{i + 1}ª dica</small> {h() || 'tempo esgotado'}
            <Show when={v().misses[i] !== undefined}> <s class="muted">{v().misses[i] || 'sem chute'}</s></Show>
          </li>
        )}
      </For>
    </ol>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => p.room.you ?? ''
  const giver = () => v().giver === me()
  const mate = () => !giver() && (v().teams[v().team] ?? []).includes(me())
  let box: HTMLInputElement | undefined
  createEffect(() => v().hints.length + v().misses.length, () => { if (box) box.value = '' })
  const send = (kind: string) => (e: Event) => { e.preventDefault(); if (box!.value.trim()) p.link.act(kind, box!.value) }
  const myTeam = () => v().teams.findIndex((t) => t.includes(me()))
  return (
    <Show when={v().phase !== 'reveal'} fallback={
      <div class="g-big">
        <p class="muted">A palavra era</p>
        <strong class="g-word">{v().word}</strong>
        <p>{v().won ? `${teamName(p, v().team)} acertaram!` : 'Não acertaram'}</p>
        <Show when={v().gained?.[me()]}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
      </div>
    }>
      <p class="muted" style={{ margin: 0 }}>Vez de <b>{teamName(p, v().team)}</b>{v().theme ? ` · ${v().theme}` : ''}{myTeam() >= 0 && myTeam() !== v().team ? ' · torça em silêncio 🤫' : ''}</p>
      <Show when={giver()}>
        <section class="card">
          <span class="hint">Só você vê</span>
          <strong class="g-word" data-testid="word">{v().word}</strong>
          <span class="hint">Se acertarem agora, cada um ganha {v().worth}.</span>
        </section>
        <form class="g-say" onSubmit={send('hint')}>
          <input ref={(el) => { box = el }} aria-label="Sua dica" placeholder={v().phase === 'hint' ? 'Dica de uma palavra' : 'Esperando o chute…'} maxlength={30} autocomplete="off" enterkeyhint="send" disabled={v().phase !== 'hint'} />
          <button class="primary" type="submit" disabled={v().phase !== 'hint'}>Dar dica</button>
        </form>
      </Show>
      <Show when={mate()}>
        <form class="g-say" onSubmit={send('guess')}>
          <input ref={(el) => { box = el }} aria-label="Seu chute" placeholder={v().phase === 'guess' ? 'Seu chute' : 'Esperando a dica…'} maxlength={30} autocomplete="off" enterkeyhint="send" disabled={v().phase !== 'guess'} />
          <button class="primary" type="submit" disabled={v().phase !== 'guess'}>Chutar</button>
        </form>
        <p class="hint" style={{ margin: 0 }}>Um chute por dica. Vale {v().worth} para cada um.</p>
      </Show>
      <Board {...p} />
      <Show when={giver() || (p.room.control && !p.room.players.find((x) => x.id === v().giver)?.online)}>
        <button class="g-skip" onClick={() => p.link.act('skip')}>Desistir desta palavra</button>
      </Show>
    </Show>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  return (
    <div class="tv-center">
      <div class="tv-ms-head">
        <p>Vez de <b>{teamName(p, v().team)}</b></p>
        <p class="muted">Volta {v().lap} de {v().laps}{v().theme ? ` · ${v().theme}` : ''}</p>
      </div>
      <Show when={v().phase !== 'reveal'} fallback={
        <>
          <Tarja emoji={v().won ? '🎉' : '😬'} text={v().won ? `${teamName(p, v().team)} acertaram! +${v().worth} cada` : 'Não deu! A palavra era…'} />
          <strong class="tv-word" data-testid="tv-word">{v().word}</strong>
        </>
      }>
        <Spot room={p.room} id={v().giver} caption={v().phase === 'hint' ? 'pensa na dica' : 'espera o chute do parceiro'} />
      </Show>
      <Board {...p} />
      <p class="tv-worth">Valendo <b>{v().worth}</b> para cada um da dupla</p>
    </div>
  )
}

export const duplas: GameUI = { Phone, Tv, Options }
