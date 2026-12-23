import { For, Match, Show, Switch, createEffect, createSignal, onCleanup } from 'solid-js'
import { names, type RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { notify } from '../lib/store'
import type { GameUI } from '.'
import { Spot, useAnswered } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { RetryImg, prefetchImg } from '../components/games/RetryImg'
import { stopImages } from '../lib/wordcheck'

type Group = { key: string; text: string; players: string[]; no: number; judge: number; rejected: boolean; mine?: boolean; voted?: boolean }
type Img = { url: string; title: string; author?: string; license?: string }
type View = {
  phase: 'show' | 'write' | 'stop' | 'vote' | 'result'
  round: number
  rounds: number
  image: Img
  next?: string
  letters: string[]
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
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

const SAVED = 'hy300.stopimg'
const defaults = { letters: 4, rounds: 3, seconds: 90 }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const pick = (label: string, key: keyof typeof defaults, list: number[], fmt: (n: number) => string) => (
    <label class="field">{label}
      <select value={String(saved[key])} onChange={(e) => setO((x) => ({ ...x, [key]: Number(e.currentTarget.value) }))}>
        <For each={list}>{(n) => <option value={String(n)}>{fmt(n)}</option>}</For>
      </select>
    </label>
  )
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const images = (await stopImages(o().rounds)).map(({ url, title, author, license }) => ({ url, title, author, license }))
    if (!images.length) return notify('Sem internet para buscar as fotos')
    p.start({ ...o(), images })
  }
  return (
    <div class="g-options">
      <div class="g-two">
        {pick('Letras por foto', 'letters', [3, 4, 5, 6], (n) => `${n} letras`)}
        {pick('Rodadas', 'rounds', [1, 2, 3, 5, 8], (n) => `${n}`)}
        {pick('Tempo', 'seconds', [60, 90, 120, 180], (n) => `${n} s`)}
      </div>
      <p class="hint" style={{ margin: 0 }}>O telão mostra uma foto e algumas letras. Escreva, para cada letra, algo que aparece na foto. Resposta única vale 10, repetida 5. Na conferência a sala vota e o anfitrião dá a palavra final ("a minha devia valer!").</p>
      <AsyncButton class="primary" run={go}>Começar</AsyncButton>
    </div>
  )
}

function Photo(p: { img: Img; small?: boolean }) {
  return (
    <figure class={`si-photo ${p.small ? 'small' : ''}`}>
      {/* uma instância por foto: cada rodada recomeça as tentativas */}
      <For each={[p.img.url]}>{(u) => <RetryImg src={u} alt={p.img.title} />}</For>
      <figcaption>{p.img.title}<Show when={p.img.author}> · foto: {p.img.author} ({p.img.license}, Wikimedia Commons)</Show></figcaption>
    </figure>
  )
}

function Write(p: P) {
  const v = () => view(p)
  const inputs: HTMLInputElement[] = []
  const first = v().mine ?? []
  let timer: number | undefined
  const values = () => inputs.map((i) => i.value)
  const flush = () => { clearTimeout(timer); p.link.act('answers', values()) }
  const later = () => { clearTimeout(timer); timer = window.setTimeout(flush, 400) }
  createEffect(() => v().phase, (ph) => { if (ph === 'stop' && inputs.length) flush() })
  onCleanup(() => clearTimeout(timer))
  const stop = () => {
    clearTimeout(timer)
    if (values().some((x) => !x.trim())) { flush(); return notify('Preencha todas as letras antes do STOP') }
    p.link.act('stop', values())
  }
  return (
    <form class="g-write" onSubmit={(e) => { e.preventDefault(); const i = inputs.findIndex((x) => !x.value.trim()); if (i >= 0) inputs[i].focus(); else stop() }}>
      <Photo img={v().image} small />
      <For each={v().letters}>{(l, i) => (
        <label class="field">Algo na foto com {l}
          <input ref={(el) => { inputs[i()] = el; el.value = first[i()] ?? '' }} maxlength={40} autocomplete="off" enterkeyhint="next" placeholder={`${l}…`} disabled={v().phase === 'stop'} onInput={later} />
        </label>
      )}</For>
      <Show when={v().phase === 'write'} fallback={<p class="g-stop" role="status">{v().stopper ? `STOP! ${nameOf(p, v().stopper)} terminou` : 'Tempo esgotado!'}</p>}>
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
      <h2>Com {v().letters[v().cat]}</h2>
      <p class="hint" style={{ margin: 0 }}>Toque no que não aparece na foto. {p.room.control ? 'Você é o anfitrião: ✔ e ✖ decidem na hora.' : 'O anfitrião dá a palavra final.'}</p>
      <For each={v().groups} keyed={(g) => g.key}>{(g) => (
        <div class="si-row">
          <button class={`g-answer ${g().voted ? 'no' : ''} ${g().rejected ? 'out' : ''}`} disabled={g().mine} aria-pressed={String(!!g().voted) as 'true' | 'false'}
            onClick={() => p.link.act('reject', { key: g().key, on: !g().voted })}>
            <span><b>{g().text}</b><br /><span class="hint">{who(p, g().players)}{g().judge > 0 ? ' · ✔ anfitrião' : g().judge < 0 ? ' · ✖ anfitrião' : ''}</span></span>
            <span>{g().no ? `👎 ${g().no}` : ''}</span>
          </button>
          <Show when={p.room.control}>
            <button data-tip="Vale" aria-label="Vale" class={g().judge > 0 ? 'primary' : ''} onClick={() => p.link.act('judge', { key: g().key, ok: g().judge > 0 ? 0 : 1 })}>✔</button>
            <button data-tip="Não vale" aria-label="Não vale" class={g().judge < 0 ? 'primary' : ''} onClick={() => p.link.act('judge', { key: g().key, ok: g().judge < 0 ? 0 : -1 })}>✖</button>
          </Show>
        </div>
      )}</For>
      <Show when={p.room.control} fallback={<button class="primary" disabled={ready()} onClick={() => p.link.act('ready')}>{ready() ? 'Esperando os outros…' : 'Pronto'}</button>}>
        <button class="primary" onClick={() => p.link.act('ready', true)}>Fechar esta letra</button>
      </Show>
    </section>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  return (
    <Switch>
      <Match when={v().phase === 'show'}><div class="g-big"><p class="muted">Rodada {v().round} de {v().rounds}</p><p>Olhe a foto no telão!</p></div></Match>
      <Match when={v().phase === 'write' || v().phase === 'stop'}><Write {...p} /></Match>
      <Match when={v().phase === 'vote'}><Vote {...p} /></Match>
      <Match when={v().phase === 'result'}>
        <div class="g-big"><p class="muted">Nesta foto você fez</p><strong class="g-letter">{v().gained?.[p.room.you ?? ''] ?? 0}</strong><p class="muted">pontos</p></div>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  createEffect(() => v().next, (u) => prefetchImg(u))
  useAnswered(() => v().phase === 'vote' ? v().ready : p.room.players.filter((x) => (v().filled?.[x.id] ?? 0) >= v().letters.length).map((x) => x.id))
  return (
    <Switch>
      <Match when={v().phase === 'vote'}>
        <h1>Com {v().letters[v().cat]}</h1>
        <ul class="tv-answers">
          <For each={v().groups} keyed={(g) => g.key}>{(g) => (
            <li class={g().rejected ? 'no' : ''}><b>{g().text}</b><span>{who(p, g().players)}{g().no ? ` · 👎 ${g().no}` : ''}{g().judge ? (g().judge > 0 ? ' · ✔' : ' · ✖') : ''}</span></li>
          )}</For>
        </ul>
        <Photo img={v().image} small />
      </Match>
      <Match when={v().phase === 'result'}>
        <h1>Pontos da foto</h1>
        <ul class="tv-answers"><For each={p.room.players}>{(x) => <li><b>+{v().gained?.[x.id] ?? 0}</b><span>{x.name}</span></li>}</For></ul>
        <p class="muted">Resposta única: 10 · repetida: 5</p>
      </Match>
      <Match when={true}>
        <div class="si-tv">
          <Photo img={v().image} />
          <div class="si-side">
            <p class="muted">Rodada {v().round} de {v().rounds}</p>
            <ul class="si-letters"><For each={v().letters}>{(l) => <li>{l}</li>}</For></ul>
            <Show when={v().phase === 'stop' && v().stopper}><Spot room={p.room} id={v().stopper} stamp="STOP!" /></Show>
            <ul class="tv-progress"><For each={p.room.players}>{(x) => <li>{x.name} <b>{v().filled?.[x.id] ?? 0}/{v().letters.length}</b></li>}</For></ul>
          </div>
        </div>
      </Match>
    </Switch>
  )
}

export const stopimg: GameUI = { Phone, Tv, Options }
