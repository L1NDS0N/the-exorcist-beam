import { For, Match, Show, Switch, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { Stroke } from '../lib/sketch'
import type { GameUI } from '.'
import { Spot, Tarja, useAnswered } from '../components/games/Telao'
import { Board, SketchView } from '../components/games/Sketch'
import { AsyncButton } from '../components/AsyncButton'
import { drawCards, levelChoices } from '../lib/decks'

type View = {
  phase: 'draw' | 'reveal'
  lap: number
  laps: number
  drawer: string
  theme?: string
  /** "_ _ _ _": tamanho da palavra. */
  mask: string
  /** Só para quem desenha e quem já acertou; a todos ao revelar. */
  word?: string
  /** Só no telão e em quem desenha (quem chuta olha o telão). */
  strokes?: Stroke[]
  guesses?: { player: string; text: string }[]
  right: string[]
  worth: number
  skips: number
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

const SAVED = 'hy300.rabisco'
const defaults = { laps: 1, seconds: 80, level: 'facil' }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    // Só baralhos bons de desenhar (tag rabisco no índice).
    p.start({ ...o(), cards: await drawCards('rabisco', [], o().level) })
  }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Voltas
          <select value={String(saved.laps)} onChange={(e) => setO((x) => ({ ...x, laps: Number(e.currentTarget.value) }))}>
            <For each={[1, 2, 3]}>{(n) => <option value={String(n)}>{n === 1 ? '1 volta' : `${n} voltas`}</option>}</For>
          </select>
        </label>
        <label class="field">Tempo para desenhar
          <select value={String(saved.seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
            <For each={[[60, '60 s'], [80, '80 s'], [100, '100 s'], [120, '2 min']]}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
          </select>
        </label>
        <label class="field">Palavras
          <select value={saved.level} onChange={(e) => setO((x) => ({ ...x, level: e.currentTarget.value }))}>
            <For each={levelChoices}>{(x) => <option value={x[0]}>{x[1]}</option>}</For>
          </select>
        </label>
      </div>
      <p class="hint" style={{ margin: 0 }}>Na sua vez, desenhe a palavra no celular: o rabisco aparece ao vivo no telão. Os outros chutam digitando; quanto mais cedo, mais pontos. Quem desenha ganha 1 ponto por acerto.</p>
      <AsyncButton class="primary" run={go}>Começar</AsyncButton>
    </div>
  )
}

function Guesses(p: P) {
  return (
    <ul class="g-guesses" aria-label="Palpites errados" data-testid="guesses">
      <For each={view(p).guesses ?? []} keyed={false}>{(g) => <li><s>{g().text}</s> {nameOf(p, g().player)}</li>}</For>
    </ul>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const drawer = () => v().drawer === p.room.you
  const right = () => v().right.includes(p.room.you ?? '')
  let box: HTMLInputElement | undefined
  const guess = (e: Event) => { e.preventDefault(); if (box!.value.trim()) { p.link.act('guess', box!.value); box!.value = '' } }
  const live = {
    line: (s: Stroke & { new: boolean }) => p.link.act('line', s),
    undo: () => p.link.act('undo'),
    clear: () => p.link.act('clear'),
  }
  return (
    <Switch>
      <Match when={v().phase === 'reveal'}>
        <div class="g-big">
          <p class="muted">A palavra era</p>
          <strong class="g-word" data-testid="word">{v().word}</strong>
          <p>{v().right.length ? `${v().right.length} ${v().right.length === 1 ? 'pessoa acertou' : 'pessoas acertaram'}` : 'Ninguém acertou'}</p>
          <Show when={v().gained?.[p.room.you ?? '']}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
          <Show when={p.room.control}><button class="g-skip" onClick={() => p.link.act('skip')}>Próxima vez</button></Show>
        </div>
      </Match>
      <Match when={drawer()}>
        <section class="card rb-me">
          <span class="hint">Desenhe sem letras nem números{v().theme ? ` · ${v().theme}` : ''}</span>
          <strong class="g-word" data-testid="word">{v().word}</strong>
        </section>
        <For each={[`${v().lap}:${v().word}`]}>{() => <Board live={live} initial={v().strokes ?? []} />}</For>
        <p class="hint" style={{ margin: 0 }}>{v().right.length} já acertaram · vale {v().worth} para quem acertar agora</p>
        <button class="g-skip" onClick={() => p.link.act('skip')}>{v().skips && !v().strokes?.length && !v().right.length ? `Trocar a palavra (${v().skips})` : 'Desistir desta palavra'}</button>
      </Match>
      <Match when={true}>
        <p class="muted" style={{ margin: 0 }}>{nameOf(p, v().drawer)} está desenhando: olhe o telão!{v().theme ? ` · ${v().theme}` : ''}</p>
        <strong class="rb-mask" aria-label={`${v().mask.replace(/[^_]/g, '').length} letras`}>{right() ? v().word : v().mask}</strong>
        <Show when={!right()} fallback={<p class="g-big" style={{ 'min-height': 'auto' }}><strong class="g-plus">Acertou!</strong></p>}>
          <form class="g-say" onSubmit={guess}>
            <input ref={(el) => { box = el }} aria-label="Seu palpite" placeholder="O que é o desenho?" maxlength={30} autocomplete="off" enterkeyhint="send" />
            <button class="primary" type="submit">Chutar</button>
          </form>
          <p class="hint" style={{ margin: 0 }}>Vale {v().worth} pontos agora.</p>
        </Show>
        <Guesses {...p} />
        <Show when={p.room.control && !p.room.players.find((x) => x.id === v().drawer)?.online}>
          <button class="g-skip" onClick={() => p.link.act('skip')}>{nameOf(p, v().drawer)} caiu: pular a vez</button>
        </Show>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => v().right)
  const best = () => v().right[0]
  return (
    <Show when={v().phase === 'draw'} fallback={
      <>
        <Show when={best()}><Spot room={p.room} id={best()} stamp={`+${v().gained?.[best()!] ?? ''}`} tone="green" caption="acertou primeiro" /></Show>
        <div class="tv-center tv-reveal rb-tv">
          <Tarja emoji="✏️" text={v().right.length ? 'Acertaram!' : 'Ninguém acertou. Era…'} />
          <strong class="tv-word" data-testid="tv-word">{v().word}</strong>
          <SketchView strokes={v().strokes} label={`Desenho de ${nameOf(p, v().drawer)}`} class="rb-small" />
        </div>
      </>
    }>
      <Spot room={p.room} id={v().drawer} caption="está desenhando" />
      <div class="tv-center rb-tv">
        <Tarja emoji="✏️" text="Chute no celular!" testid="tv-rb-title" />
        <SketchView strokes={v().strokes} label={`Desenho de ${nameOf(p, v().drawer)} ao vivo`} class="rb-live" />
        <strong class="rb-mask">{v().mask}</strong>
        <Guesses {...p} />
        <p class="tv-worth">Valendo <b>{v().worth}</b> · {v().right.length} acertaram · volta {v().lap} de {v().laps}</p>
      </div>
    </Show>
  )
}

export const rabisco: GameUI = { Phone, Tv, Options }
