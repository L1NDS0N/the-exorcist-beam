import { For, Match, Show, Switch, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { Spot, useAnswered } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { drawCards } from '../lib/decks'

type Hit = { who: string; points: number }
type View = {
  phase: 'ready' | 'ask' | 'reveal'
  n: number
  total: number
  emoji?: string
  theme?: string
  /** Só na revelação. */
  answer?: string
  hits: Hit[]
  mine: boolean
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''


function Hits(p: P) {
  return (
    <ol class="qz-hits" data-testid="hits">
      <For each={view(p).hits}>{(h, i) => <li>{['🥇', '🥈', '🥉'][i()] ?? '✅'} {nameOf(p, h.who)} <b>+{h.points}</b></li>}</For>
    </ol>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  let box: HTMLInputElement | undefined
  createEffect(() => v().n, () => { if (box) box.value = '' })
  const send = (e: Event) => {
    e.preventDefault()
    if (box?.value.trim()) p.link.act('guess', box.value)
  }
  return (
    <Switch>
      <Match when={v().phase === 'ready'}>
        <div class="g-big"><p class="muted">Pergunta {v().n} de {v().total}</p><strong class="g-word">Olho no telão! 👀</strong></div>
      </Match>
      <Match when={v().phase === 'reveal'}>
        <div class="g-big">
          <p class="muted">Era…</p>
          <strong class="g-word" data-testid="answer">{v().answer}</strong>
          <Show when={v().hits[0]}>{(h) => <Spot room={p.room} id={h().who} stamp={`+${h().points}`} tone="yellow" caption="acertou primeiro!" />}</Show>
          <Hits {...p} />
        </div>
      </Match>
      <Match when={true}>
        <section class="card">
          <span class="hint">Pergunta {v().n} de {v().total}{v().theme ? ` · ${v().theme}` : ''}</span>
          <strong class="qz-emoji">{v().emoji}</strong>
          <Show when={!v().mine} fallback={<p class="qz-ok">✅ Acertou! Espere os outros.</p>}>
            <form class="g-write" onSubmit={send}>
              <input ref={box} aria-label="Sua resposta" placeholder="O que é?" autocomplete="off" enterkeyhint="send" autofocus />
              <button class="primary" type="submit">Responder</button>
            </form>
          </Show>
        </section>
        <Hits {...p} />
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  createEffect(() => v().phase, (ph, prev) => { if (ph === 'ask' && prev) sfx('start') })
  useAnswered(() => v().hits.map((h) => h.who))
  return (
    <Switch>
      <Match when={v().phase === 'ready'}>
        <div class="tv-center"><p class="muted">Pergunta {v().n} de {v().total}</p><h1 class="qz-ready">Prontos? ⚡</h1></div>
      </Match>
      <Match when={true}>
        <div class="tv-center">
          <p class="muted">Pergunta {v().n} de {v().total}{v().theme ? ` · ${v().theme}` : ''}</p>
          <strong class="qz-emoji tv" data-testid="tv-emoji">{v().emoji}</strong>
          <Show when={v().phase === 'reveal'} fallback={<p>{v().hits.length ? `${v().hits.length} já acertaram!` : 'Quem acerta primeiro? 🤔'}</p>}>
            <strong class="tv-word" data-testid="tv-answer">{v().answer}</strong>
          </Show>
          <Hits {...p} />
        </div>
      </Match>
    </Switch>
  )
}

/** Enigmas do repertório estático (300+); sem rede, o agente usa os embutidos. */
const prepare = async (o: Record<string, unknown>) => ({ ...o, cards: await drawCards('quiz', ['quiz'], '', { max: 200 }) })

export const quiz: GameUI = { Phone, Tv, prepare }
