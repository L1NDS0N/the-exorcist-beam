import { For, Show, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, Stamp, Tarja, useAnswered } from '../components/games/Telao'

type View = {
  phase: 'clue' | 'vote' | 'guess' | 'reveal'
  round: number
  rounds: number
  /** Tema: todos veem, até o infiltrado. */
  theme: string
  /** Só para quem não é o infiltrado (e para todos, no fim). */
  word?: string
  /** Você é o infiltrado. */
  spyYou?: boolean
  order: string[]
  turn?: string
  /** text "" = passou a vez. */
  clues: { player: string; text: string }[]
  voted?: string[]
  myVote?: string
  votes?: Record<string, string>
  spy?: string
  guess?: string
  spyWon?: boolean
  why?: string
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

export const themes: [string, string][] = [['', 'Todos'], ['animais', 'Animais'], ['comida', 'Comida e bebida'], ['casa', 'Casa'], ['lugares', 'Lugares'], ['profissoes', 'Profissões'],
  ['coisas', 'Coisas'], ['natureza', 'Natureza e corpo'], ['festa', 'Festa e sentimentos']]
export const levels: [string, string][] = [['', 'Misturada'], ['facil', 'Fácil'], ['medio', 'Média'], ['dificil', 'Difícil']]

const SAVED = 'hy300.infiltrado'
const defaults = { theme: '', level: 'facil', rounds: 3, seconds: 40 }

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
  const go = () => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }
  return (
    <div class="g-options">
      <div class="g-two">
        {pick('Tema', 'theme', themes)}
        {pick('Dificuldade', 'level', levels)}
        {pick('Rodadas', 'rounds', [1, 2, 3, 4, 5, 6].map((n) => [n, n === 1 ? '1 rodada' : `${n} rodadas`]))}
        {pick('Tempo por dica', 'seconds', [[20, '20 s'], [40, '40 s'], [60, '60 s'], [90, '90 s']])}
      </div>
      <p class="hint" style={{ margin: 0 }}>Precisa de 3 ou mais. Cada rodada sorteia um infiltrado novo.</p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

function Clues(p: P) {
  return (
    <ol class="g-hints" data-testid="clues">
      <For each={view(p).clues} keyed={false} fallback={<li class="none">Nenhuma dica ainda</li>}>
        {(c) => <li class={c().text ? '' : 'none'}><small>{nameOf(p, c().player)}</small> {c().text || 'passou'}</li>}
      </For>
    </ol>
  )
}

/** Cartão secreto: a palavra, ou o aviso de que você é o infiltrado. */
function Secret(p: P) {
  const v = () => view(p)
  return (
    <section class="card">
      <span class="hint">Tema: {v().theme}</span>
      <Show when={!v().spyYou} fallback={<><strong class="g-word" data-testid="word">🕵️ Você é o infiltrado</strong><span class="hint">Ninguém pode saber. Dê uma dica que combine com o tema.</span></>}>
        <strong class="g-word" data-testid="word">{v().word ?? 'Você entra na próxima rodada'}</strong>
        <span class="hint">Só você vê. Não entregue demais: o infiltrado está ouvindo.</span>
      </Show>
    </section>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => p.room.you ?? ''
  const mine = () => v().turn === me()
  let box: HTMLInputElement | undefined
  // dica aceita: limpa o campo (recusada, o texto fica para corrigir)
  createEffect(() => v().clues.length, () => { if (box) box.value = '' })
  const send = (kind: string) => (e: Event) => { e.preventDefault(); if (box!.value.trim()) p.link.act(kind, box!.value) }
  return (
    <>
      <Show when={v().phase !== 'reveal'}><Secret {...p} /></Show>
      <Show when={v().phase === 'clue'}>
        <Show when={mine()} fallback={<p class="muted" style={{ margin: 0 }}>Vez de {nameOf(p, v().turn)} dar a dica…</p>}>
          <form class="g-say" onSubmit={send('clue')}>
            <input ref={(el) => { box = el }} aria-label="Sua dica" placeholder="Dica de uma palavra" maxlength={30} autocomplete="off" enterkeyhint="send" />
            <button class="primary" type="submit">Dar dica</button>
          </form>
        </Show>
        <Clues {...p} />
      </Show>
      <Show when={v().phase === 'vote'}>
        <section class="card">
          <span class="hint">Quem é o infiltrado?</span>
          <div class="g-two">
            <For each={v().order.filter((id) => id !== me())}>{(id) => (
              <button class="opt" aria-pressed={v().myVote === id ? 'true' : 'false'} onClick={() => p.link.act('vote', id)}>{nameOf(p, id)}</button>
            )}</For>
          </div>
        </section>
        <Clues {...p} />
      </Show>
      <Show when={v().phase === 'guess'}>
        <Show when={v().spyYou} fallback={<p class="muted" style={{ margin: 0 }}>{nameOf(p, v().spy)} foi pego! Agora tenta adivinhar a palavra…</p>}>
          <p style={{ margin: 0 }}>Te pegaram! Última chance: qual é a palavra?</p>
          <form class="g-say" onSubmit={send('guess')}>
            <input ref={(el) => { box = el }} aria-label="Seu chute" placeholder="A palavra secreta" maxlength={30} autocomplete="off" enterkeyhint="send" />
            <button class="primary" type="submit">Chutar</button>
          </form>
        </Show>
        <Clues {...p} />
      </Show>
      <Show when={v().phase === 'reveal'}>
        <div class="g-big">
          <p class="muted">{v().spy ? `${v().spy === me() ? 'Você' : nameOf(p, v().spy)} era o infiltrado e ${v().why}` : 'Rodada encerrada'}</p>
          <strong class="g-word">{v().word}</strong>
          <p>{v().spyWon ? '🕵️ O infiltrado venceu' : '🔎 Pegaram o infiltrado'}</p>
          <Show when={v().gained?.[me()]}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
        </div>
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => (v().phase === 'vote' ? v().voted : undefined))
  return (
    <div class="tv-center">
      <div class="tv-ms-head">
        <p><b>Tema:</b> {v().theme}</p>
        <p class="muted">Rodada {v().round} de {v().rounds}</p>
      </div>
      <Show when={v().phase === 'clue'}><Spot room={p.room} id={v().turn} caption="dá a dica" /></Show>
      <Show when={v().phase === 'vote'}><Tarja emoji="🗳️" text="Quem é o infiltrado? Votem no celular!" /></Show>
      <Show when={v().phase === 'guess'}>
        <Spot room={p.room} id={v().spy} stamp="PEGO!" tone="red" caption="última chance: adivinhar a palavra" />
      </Show>
      <Show when={v().phase === 'reveal'}>
        <Tarja emoji={v().spyWon ? '🕵️' : '🔎'} text={v().spyWon ? 'O infiltrado venceu!' : 'Pegaram o infiltrado!'} />
        <Show when={v().spy}><Spot room={p.room} id={v().spy} caption={`era o infiltrado e ${v().why}`} /></Show>
        <p>A palavra era <strong class="tv-word" data-testid="tv-word">{v().word}</strong></p>
        <Show when={v().guess}><Stamp text={`chutou ${v().guess}`} tone={v().spyWon ? 'green' : 'red'} /></Show>
      </Show>
      <Clues {...p} />
      <Show when={v().votes}>
        <ul class="g-guesses" aria-label="Votos"><For each={Object.entries(v().votes ?? {})}>{([a, b]) => <li>{nameOf(p, a)} → <b>{nameOf(p, b)}</b></li>}</For></ul>
      </Show>
    </div>
  )
}

export const infiltrado: GameUI = { Phone, Tv, Options }
