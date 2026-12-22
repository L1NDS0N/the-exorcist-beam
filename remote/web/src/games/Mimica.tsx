import { For, Match, Show, Switch, createSignal, onCleanup } from 'solid-js'
import { secondsLeft, type RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { categories, fetchWords } from '../lib/wordsource'
import { levels, themes } from './Infiltrado'

export type MimicaView = {
  phase: 'ready' | 'hide' | 'act' | 'end'
  actor: string
  theme?: string
  /** Só no celular de quem faz a mímica, durante a vez. */
  word?: string
  lap: number
  laps: number
  mode: 'solo' | 'times'
  rapid: boolean
  seconds: number
  skips: number
  /** Palavras da vez; pulada aparece vazia para os outros até o fim. */
  words: { word: string; hit: boolean; by?: string }[]
  teams?: string[][]
  tscore: [number, number]
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as MimicaView
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
export const teamNames = ['Lilás', 'Dourado'] as const

/** Segundos que faltam, atualizado 4x por segundo. */
export function useLeft(p: P) {
  const [now, setNow] = createSignal(Date.now())
  const t = setInterval(() => setNow(Date.now()), 250)
  onCleanup(() => clearInterval(t))
  return () => secondsLeft(p.room.deadline, now(), p.link.skew())
}


function Words(p: P) {
  return (
    <ul class="mm-words" data-testid="mm-words">
      <For each={view(p).words} keyed={false}>{(w) => (
        <li class={w().hit ? 'hit' : 'miss'}>{w().hit ? '✔' : '✖'} {w().word || '???'}<Show when={w().by}> <small>{nameOf(p, w().by)}</small></Show></li>
      )}</For>
    </ul>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => v().actor === p.room.you
  const left = useLeft(p)
  const [who, setWho] = createSignal(false)
  const others = () => p.room.players.filter((x) => x.id !== v().actor && !(v().teams && v().teams!.some((t) => t.includes(x.id) && t.includes(v().actor))))
  const hit = (id?: string) => { setWho(false); p.link.act('hit', id) }
  return (
    <Switch>
      <Match when={v().phase === 'end'}>
        <div class="g-big"><p class="muted">Fim da vez de {nameOf(p, v().actor)}</p><Words {...p} />
          <Show when={v().gained?.[p.room.you ?? '']}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show></div>
      </Match>
      <Match when={!me()}>
        <div class="g-big">
          <p><b>{nameOf(p, v().actor)}</b> {v().phase === 'act' ? 'está fazendo a mímica!' : 'vai fazer a mímica'}</p>
          <Show when={v().phase === 'act'}><strong class="mm-clock">{left()}</strong><p class="muted">{v().theme}</p><Words {...p} /></Show>
          <Show when={v().phase === 'ready' && p.room.control && !p.room.players.find((x) => x.id === v().actor)?.online}>
            <button class="g-skip" onClick={() => p.link.act('pass')}>{nameOf(p, v().actor)} caiu: pular a vez</button>
          </Show>
        </div>
      </Match>
      <Match when={v().phase === 'ready'}>
        <div class="g-big">
          <p>Sua vez de fazer a mímica!</p>
          <p class="muted">Ninguém pode ver o seu celular.</p>
          <button class="primary mm-go" onClick={() => p.link.act('go')}>Estou pronto</button>
        </div>
      </Match>
      <Match when={v().phase === 'hide'}>
        <div class="g-big mm-hide"><p>Esconda a tela!</p><strong class="mm-clock">{left() || 1}</strong></div>
      </Match>
      <Match when={v().phase === 'act'}>
        <section class="card mm-card">
          <span class="hint">{v().theme} · {left()} s</span>
          <strong class="g-word mm-word" data-testid="word">{v().word}</strong>
        </section>
        <Show when={who()} fallback={
          <div class="mm-acts">
            <button class="primary" onClick={() => v().mode === 'times' ? hit() : setWho(true)}>Acertou!</button>
            <button class="g-skip" disabled={!v().skips} onClick={() => p.link.act('skip')}>Pular ({v().skips})</button>
          </div>
        }>
          <p class="muted" style={{ margin: 0 }}>Quem acertou?</p>
          <div class="mm-who">
            <For each={others()}>{(x) => <button onClick={() => hit(x.id)}>{x.name}</button>}</For>
            <button class="g-skip" onClick={() => setWho(false)}>Voltar</button>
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
  const team = () => v().teams?.findIndex((t) => t.includes(v().actor)) ?? -1
  return (
    <>
      <Show when={v().phase !== 'end'}><Spot room={p.room} id={v().actor} caption={v().phase === 'act' ? 'faz a mímica' : 'é a vez'} /></Show>
      <div class="tv-ms-head">
        <p><b>{nameOf(p, v().actor)}</b>{team() >= 0 ? ` · time ${teamNames[team()]}` : ''}</p>
        <p class="muted">Volta {v().lap} de {v().laps}{v().rapid ? ' · relâmpago' : ''}</p>
      </div>
      <Show when={v().mode === 'times'}>
        <div class="mm-teams"><span class="lilas">{teamNames[0]} {v().tscore[0]}</span><span class="dourado">{teamNames[1]} {v().tscore[1]}</span></div>
      </Show>
      <div class="tv-center">
        <Switch>
          <Match when={v().phase === 'ready'}><p>Pegue o celular, {nameOf(p, v().actor)}!</p><strong class="mm-big">{left()}</strong></Match>
          <Match when={v().phase === 'hide'}><p>Preparar…</p><strong class="mm-big">{left() || 1}</strong></Match>
          <Match when={v().phase === 'act'}>
            <p class="tv-theme">{v().theme}</p>
            <strong class={`mm-big ${left() <= 10 ? 'hurry' : ''}`} data-testid="mm-clock">{left()}</strong>
            <p>{v().words.filter((w) => w.hit).length} acerto(s)</p>
          </Match>
          <Match when={v().phase === 'end'}><p>Acabou o tempo!</p><Words {...p} /></Match>
        </Switch>
      </div>
    </>
  )
}

/** Palavras das fontes públicas (só o navegador busca); sem rede, o projetor usa o baralho dele. */
async function prepare(o: Record<string, unknown>) {
  const { cats, web, ...rest } = o as { cats: string[]; web: boolean; level: string }
  if (!web) return rest
  const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
  return { ...rest, cards }
}

export const mimica: GameUI = { Phone, Tv, prepare }
