import { For, Match, Show, Switch, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { Icon } from '../components/Icon'
import type { GameUI } from '.'
import { Spot } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { drawCards, levelChoices } from '../lib/decks'

type Answer = 'sim' | 'nao' | 'talvez'
type View = {
  phase: 'ready' | 'guess' | 'reveal'
  lap: number
  laps: number
  guesser: string
  theme?: string
  /** Nunca chega ao celular de quem adivinha. */
  word?: string
  answers: Record<Answer, number>
  mine?: Answer
  hits: number
  count: number
  done?: { word: string; hit: boolean }[]
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const answers: [Answer, string][] = [['sim', 'Sim'], ['nao', 'Não'], ['talvez', 'Talvez']]

const decks: [string, string][] = [['', 'Todos'], ['famosos', 'Famosos'], ['personagens', 'Personagens'], ['filmes', 'Filmes e séries'], ['animais', 'Animais'], ['objetos', 'Objetos'], ['profissoes', 'Profissões']]
const SAVED = 'hy300.quemsou'
const defaults = { deck: '', level: '', seconds: 60, laps: 1 }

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
    const deck = o().deck === 'objetos' ? 'coisas' : o().deck
    // 'filmes' nao existe no baralho embutido do agente: sem rede, cai em todos.
    p.start({ ...o(), deck: deck === 'filmes' ? '' : o().deck, cards: await drawCards('quemsou', deck ? [deck] : [], o().level) })
  }
  return (
    <div class="g-options">
      <div class="g-two">
        {pick('Categoria', 'deck', decks)}
        {pick('Dificuldade', 'level', levelChoices)}
        {pick('Tempo por vez', 'seconds', [[30, '30 s'], [60, '60 s'], [90, '90 s'], [120, '2 min']])}
        {pick('Voltas', 'laps', [1, 2, 3].map((n) => [n, n === 1 ? '1 volta' : `${n} voltas`]))}
      </div>
      <p class="hint" style={{ margin: 0 }}>Na sua vez, fique de costas para o telão e faça perguntas de sim ou não. Acertou ou passou, vem o próximo até o tempo acabar.</p>
      <AsyncButton class="primary" run={go}>Começar</AsyncButton>
    </div>
  )
}

function Tally(p: P) {
  return (
    <ul class="qs-tally" data-testid="tally">
      <For each={answers}>{([k, label]) => <li class={`qs-${k}`}><b>{view(p).answers[k]}</b> {label}</li>}</For>
    </ul>
  )
}

function Done(p: P) {
  return (
    <ul class="qs-done" data-testid="done">
      <For each={view(p).done ?? []} keyed={false}>{(c) => <li class={c().hit ? 'hit' : ''}><Icon name={c().hit ? 'check' : 'close'} /> {c().word}</li>}</For>
    </ul>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => v().guesser === p.room.you
  return (
    <Switch>
      <Match when={v().phase === 'ready'}>
        <div class="g-big">
          <Show when={me()} fallback={<p>Vez de <b>{nameOf(p, v().guesser)}</b>. Não conte nada!</p>}>
            <strong class="g-word">Vire de costas para o telão!</strong>
          </Show>
        </div>
      </Match>
      <Match when={v().phase === 'reveal'}>
        <div class="g-big">
          <p class="muted">{me() ? 'Sua vez acabou' : `A vez de ${nameOf(p, v().guesser)} acabou`}</p>
          <strong class="g-plus">{v().hits} {v().hits === 1 ? 'acerto' : 'acertos'}</strong>
          <Done {...p} />
        </div>
      </Match>
      <Match when={me()}>
        <section class="card qs-me">
          <span class="hint">Você está adivinhando. Pergunte à sala!</span>
          <strong class="g-word" data-testid="hits">{v().hits} {v().hits === 1 ? 'acerto' : 'acertos'}</strong>
          <Tally {...p} />
        </section>
        <button class="qs-hit" data-tip="Marca o ponto e vem o próximo" onClick={() => p.link.act('hit')}><Icon name="check" /> Acertei!</button>
        <button class="g-skip" data-tip="Pula para o próximo, sem ponto" onClick={() => p.link.act('pass')}>Passo</button>
      </Match>
      <Match when={!me()}>
        <section class="card">
          <span class="hint">{nameOf(p, v().guesser)} é…{v().theme ? ` · ${v().theme}` : ''}</span>
          <strong class="g-word" data-testid="word">{v().word}</strong>
        </section>
        <div class="qs-answers" role="group" aria-label="Sua resposta">
          <For each={answers}>{([k, label]) => (
            <button class={`qs-${k}`} aria-pressed={String(v().mine === k) as 'true' | 'false'} onClick={() => p.link.act('answer', k)}>{label}</button>
          )}</For>
        </div>
        <Tally {...p} />
        <Show when={p.room.control}>
          <button class="g-skip" onClick={() => p.link.act('pass')}>Pular esta carta</button>
        </Show>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  return (
    <>
    <Spot room={p.room} id={v().guesser} caption={v().phase === 'reveal' ? `acertou ${v().hits}` : 'está adivinhando'} stamp={v().phase === 'reveal' && v().hits ? `+${v().hits}` : undefined} tone="green" />
    <Switch>
      <Match when={v().phase === 'ready'}>
        <div class="tv-center">
          <h1 data-testid="tv-turn">{nameOf(p, v().guesser)}, vire de costas!</h1>
          <p class="muted">Volta {v().lap} de {v().laps}</p>
        </div>
      </Match>
      <Match when={v().phase === 'reveal'}>
        <div class="tv-center">
          <p>{nameOf(p, v().guesser)} acertou <b>{v().hits}</b></p>
          <Done {...p} />
        </div>
      </Match>
      <Match when={true}>
        <div class="tv-center qs-tv">
          <p class="muted">{nameOf(p, v().guesser)} é…{v().theme ? ` · ${v().theme}` : ''}</p>
          <strong class="tv-word" data-testid="tv-word">{v().word}</strong>
          <Tally {...p} />
          <p class="muted">{v().hits} {v().hits === 1 ? 'acerto' : 'acertos'} nesta vez</p>
        </div>
      </Match>
    </Switch>
    </>
  )
}

export const quemsou: GameUI = { Phone, Tv, Options }
