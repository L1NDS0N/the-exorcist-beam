import { For, Match, Show, Switch, createEffect, createSignal, onCleanup } from 'solid-js'
import { names, type RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { notify } from '../lib/store'
import type { GameUI } from '.'
import { Spot, useAnswered } from '../components/games/Telao'

type Group = { key: string; text: string; players: string[]; no: number; rejected: boolean; mine?: boolean; voted?: boolean }
type View = {
  phase: 'draw' | 'write' | 'stop' | 'vote' | 'result'
  round: number
  rounds: number
  letter: string
  categories: string[]
  stopper?: string
  filled?: Record<string, number>
  mine?: string[]
  cat: number
  groups?: Group[]
  ready?: string[]
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const who = (p: P, ids: string[]) => names(p.room.players.filter((x) => ids.includes(x.id)).map((x) => x.name))

const SAVED = 'hy300.adedanha'
const defaults = { categories: ['Nome', 'CEP', 'Animal', 'Comida', 'Objeto', 'Profissão'], rounds: 5, seconds: 90 }

/** Categorias editáveis; as últimas usadas ficam lembradas neste aparelho. */
function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [cats, setCats] = createSignal<string[]>(saved.categories)
  let add!: HTMLInputElement, rounds!: HTMLSelectElement, seconds!: HTMLSelectElement
  const push = () => {
    const v = add.value.trim()
    if (!v) return
    if (cats().length >= 10) return notify('No máximo 10 categorias')
    if (cats().some((c) => c.toLowerCase() === v.toLowerCase())) return notify('Essa categoria já está na lista')
    setCats((l) => [...l, v])
    add.value = ''
  }
  const go = () => {
    push() // o que ficou digitado também entra
    const o = { categories: cats(), rounds: Number(rounds.value), seconds: Number(seconds.value) }
    if (!o.categories.length) return notify('Escolha ao menos uma categoria')
    localStorage.setItem(SAVED, JSON.stringify(o))
    p.start(o)
  }
  return (
    <div class="g-options">
      <span class="hint">Categorias (toque para tirar)</span>
      <div class="g-chips">
        <For each={cats()}>{(c) => <button aria-label={`Tirar ${c}`} onClick={() => setCats((l) => l.filter((x) => x !== c))}>{c} ×</button>}</For>
      </div>
      <form style={{ display: 'flex', gap: '8px' }} onSubmit={(e) => { e.preventDefault(); push() }}>
        <input ref={add} placeholder="Nova categoria" aria-label="Nova categoria" maxlength={24} autocomplete="off" style={{ flex: 1, 'min-width': 0 }} />
        <button type="submit" style={{ padding: '0 14px' }}>Incluir</button>
      </form>
      <div class="g-two">
        <label class="field">Rodadas
          <select ref={rounds} value={String(saved.rounds)}><For each={[1, 3, 5, 7, 10]}>{(n) => <option value={String(n)}>{n}</option>}</For></select>
        </label>
        <label class="field">Tempo por rodada
          <select ref={seconds} value={String(saved.seconds)}><For each={[60, 90, 120, 180]}>{(n) => <option value={String(n)}>{n} s</option>}</For></select>
        </label>
      </div>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  return (
    <Switch>
      <Match when={v().phase === 'draw'}>
        <div class="g-big"><p class="muted">Rodada {v().round} de {v().rounds}</p><Letter letter={v().letter} spin /></div>
      </Match>
      <Match when={v().phase === 'write' || v().phase === 'stop'}><Write room={p.room} link={p.link} /></Match>
      <Match when={v().phase === 'vote'}><Vote room={p.room} link={p.link} /></Match>
      <Match when={v().phase === 'result'}>
        <div class="g-big"><p class="muted">Nesta rodada você fez</p><strong class="g-letter">{v().gained?.[p.room.you ?? ''] ?? 0}</strong><p class="muted">pontos</p></div>
      </Match>
    </Switch>
  )
}

function Write(p: P) {
  const v = () => view(p)
  const inputs: HTMLInputElement[] = []
  const first = v().mine ?? [] // recarregou a página: volta o que já tinha digitado
  let timer: number | undefined
  const values = () => inputs.map((i) => i.value)
  const flush = () => { clearTimeout(timer); timer = undefined; p.link.act('answers', values()) }
  const later = () => { clearTimeout(timer); timer = window.setTimeout(flush, 400) }
  // alguém gritou STOP: manda o que está na tela antes de travar
  createEffect(() => v().phase, (ph) => { if (ph === 'stop' && inputs.length) flush() })
  onCleanup(() => clearTimeout(timer))
  const stop = () => {
    clearTimeout(timer)
    if (values().some((x) => !x.trim())) { flush(); return notify('Preencha tudo antes de gritar STOP') }
    p.link.act('stop', values())
  }
  return (
    <form class="g-write" onSubmit={(e) => { e.preventDefault(); const i = inputs.findIndex((x) => !x.value.trim()); if (i >= 0) inputs[i].focus(); else stop() }}>
      <div class="g-letter-row"><strong data-testid="letter">{v().letter}</strong><span class="muted">Rodada {v().round} de {v().rounds}</span></div>
      <For each={v().categories}>{(c, i) => (
        <label class="field">{c}
          <input ref={(el) => { inputs[i()] = el; el.value = first[i()] ?? '' }} maxlength={40} autocomplete="off" autocapitalize="words" enterkeyhint="next"
            placeholder={`${v().letter}…`} disabled={v().phase === 'stop'} onInput={later} />
        </label>
      )}</For>
      <Show when={v().phase === 'write'} fallback={<p class="g-stop" role="status">{v().stopper ? `STOP! ${v().stopper} terminou` : 'Tempo esgotado!'}</p>}>
        <button data-tip="Parar a rodada para todos" type="button" class="g-stop" onClick={stop}>STOP!</button>
      </Show>
    </form>
  )
}

function Vote(p: P) {
  const v = () => view(p)
  const ready = () => v().ready?.includes(p.room.you ?? '')
  return (
    <section class="card">
      <h2 data-testid="vote-cat">{v().categories[v().cat]} com {v().letter}</h2>
      <p class="hint" style={{ margin: 0 }}>Toque nas respostas que não valem. Cai com mais da metade dos votos.</p>
      <For each={v().groups} keyed={(g) => g.key}>{(g) => (
        <button data-tip="Tocar para votar que esta resposta não vale" class={`g-answer ${g().voted ? 'no' : ''}`} disabled={g().mine} aria-pressed={String(!!g().voted) as 'true' | 'false'} data-testid="answer"
          onClick={() => p.link.act('reject', { key: g().key, on: !g().voted })}>
          <span><b>{g().text}</b><br /><span class="hint">{who(p, g().players)}{g().mine ? ' (sua resposta)' : ''}</span></span>
          <span>{g().no ? `👎 ${g().no}` : ''}</span>
        </button>
      )}</For>
      <button class="primary" data-tip="Avisar que você terminou de votar" disabled={ready()} onClick={() => p.link.act('ready')}>{ready() ? 'Esperando os outros…' : 'Pronto'}</button>
    </section>
  )
}

/** Letra da rodada; spin = roleta antes de parar. */
function Letter(p: { letter: string; spin?: boolean }) {
  const [shown, setShown] = createSignal('')
  const end = Date.now() + (p.spin && !matchMedia('(prefers-reduced-motion: reduce)').matches ? 2200 : 0)
  const t = setInterval(() => {
    if (Date.now() < end) return setShown('ABCDEFGHIJLMNOPQRSTUVXZ'[Math.floor(Math.random() * 23)])
    setShown('')
    clearInterval(t)
  }, 80)
  onCleanup(() => clearInterval(t))
  return <strong class={`g-letter ${shown() ? 'spin' : ''}`}>{shown() || p.letter}</strong>
}

function Tv(p: P) {
  const v = () => view(p)
  const stopperId = () => p.room.players.find((x) => x.name === v().stopper)?.id
  useAnswered(() => v().phase === 'vote' ? v().ready : p.room.players.filter((x) => (v().filled?.[x.id] ?? 0) >= v().categories.length).map((x) => x.id))
  return (
    <Switch>
      <Match when={v().phase === 'draw'}>
        <div class="tv-center"><p>Rodada {v().round} de {v().rounds}. A letra é…</p><Letter letter={v().letter} spin /></div>
      </Match>
      <Match when={v().phase === 'write' || v().phase === 'stop'}>
        <div class="tv-ad">
          <Letter letter={v().letter} />
          <Show when={v().phase === 'write'} fallback={
            <div class="tv-shout"><Show when={stopperId()} fallback={<strong>Acabou o tempo!</strong>}><Spot room={p.room} id={stopperId()} stamp="STOP!" caption="terminou primeiro" /></Show></div>
          }>
            <ul class="tv-cats"><For each={v().categories}>{(c) => <li>{c}</li>}</For></ul>
          </Show>
        </div>
        <ul class="tv-progress">
          <For each={p.room.players}>{(x) => <li>{x.name} <b>{v().filled?.[x.id] ?? 0}/{v().categories.length}</b></li>}</For>
        </ul>
      </Match>
      <Match when={v().phase === 'vote'}>
        <h1>{v().categories[v().cat]} com {v().letter}</h1>
        <ul class="tv-answers" data-testid="tv-answers">
          <For each={v().groups} keyed={(g) => g.key}>{(g) => (
            <li class={g().rejected ? 'no' : ''}><b>{g().text}</b><span>{who(p, g().players)}{g().no ? ` · 👎 ${g().no}` : ''}</span></li>
          )}</For>
        </ul>
        <p class="muted">Vote no celular · {v().ready?.length ?? 0} de {p.room.players.length} prontos</p>
      </Match>
      <Match when={v().phase === 'result'}>
        <h1>Pontos da rodada</h1>
        <ul class="tv-answers"><For each={p.room.players}>{(x) => <li><b>+{v().gained?.[x.id] ?? 0}</b><span>{x.name}</span></li>}</For></ul>
        <p class="muted">Só você respondeu: 15 · resposta única: 10 · repetida: 5</p>
      </Match>
    </Switch>
  )
}

export const adedanha: GameUI = { Phone, Tv, Options }
