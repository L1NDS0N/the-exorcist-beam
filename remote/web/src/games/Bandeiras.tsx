import { For, Match, Show, Switch, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { Spot, useAnswered } from '../components/games/Telao'
import { useFeeder } from '../components/games/Feeder'
import { allCountries, flagFeed, flagPool, pickFresh, type FlagOpt } from '../lib/quizdata'

type Hit = { who: string; points: number; pick: number; ok: boolean }
type Q = { id: string; q: string; img?: string; credit?: string; opts?: string[] }
type View = {
  phase: 'load' | 'ask' | 'reveal'
  n: number
  total: number
  opt: FlagOpt & { questions: number; seconds: number }
  q?: Q
  answer?: string
  right: number
  hits: Hit[]
  mine?: Hit
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
export const LETTERS = ['A', 'B', 'C', 'D']

export const CONTINENTS: [string, string][] = [['ams', 'América do Sul'], ['amn', 'América do Norte e Central'], ['eu', 'Europa'], ['af', 'África'], ['as', 'Ásia'], ['oc', 'Oceania']]

/** Escolhe o próximo país com os filtros da partida e manda ao projetor. */
function useFlagFeeder(p: P) {
  useFeeder(p, () => (view(p).phase === 'load' ? view(p).n : null), async (n, skip) => {
    const o = view(p).opt
    const all = await allCountries()
    const pool = flagPool(all, o)
    const pre = o.kind === 'capital' ? 'cap:' : 'flag:'
    const c = pickFresh(pool.length ? pool : all, (x) => pre + x.c, skip)
    return c && flagFeed(n, c, all, o)
  })
}

function Hits(p: P) {
  const ok = () => view(p).hits.filter((h) => h.ok)
  return (
    <ol class="qz-hits" data-testid="hits">
      <For each={ok()}>{(h, i) => <li>{['🥇', '🥈', '🥉'][i()] ?? '✅'} {nameOf(p, h.who)} <b>+{h.points}</b></li>}</For>
    </ol>
  )
}

export function QImage(p: { q?: Q; tv?: boolean }) {
  return (
    <Show when={p.q?.img}>
      <figure class={`qz-img ${p.tv ? 'tv' : ''}`}>
        <img src={p.q!.img} alt="" referrerpolicy="no-referrer" />
        <Show when={p.q!.credit}><figcaption>{p.q!.credit}</figcaption></Show>
      </figure>
    </Show>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  useFlagFeeder(p)
  let box: HTMLInputElement | undefined
  createEffect(() => v().n, () => { if (box) box.value = '' })
  const send = (e: Event) => { e.preventDefault(); if (box?.value.trim()) p.link.act('guess', box.value) }
  return (
    <Switch>
      <Match when={v().phase === 'load'}>
        <div class="g-big"><p class="muted">Pergunta {v().n} de {v().total}</p><strong class="g-word">Sorteando… 🎲</strong></div>
      </Match>
      <Match when={v().phase === 'reveal'}>
        <div class="g-big">
          <p class="muted">Era…</p>
          <strong class="g-word" data-testid="answer">{v().answer}</strong>
          <Show when={v().mine} fallback={<p class="muted">Você não respondeu.</p>}>
            {(m) => <p class={m().ok ? 'qz-ok' : 'qz-bad'}>{m().ok ? `✅ Acertou! +${m().points}` : '❌ Errou'}</p>}
          </Show>
          <Show when={v().hits.find((h) => h.ok)}>{(h) => <Spot room={p.room} id={h().who} stamp={`+${h().points}`} tone="yellow" caption="acertou primeiro!" />}</Show>
        </div>
      </Match>
      <Match when={true}>
        <section class="card">
          <span class="hint">Pergunta {v().n} de {v().total}</span>
          <strong class="qz-q">{v().q?.q}</strong>
          <QImage q={v().q} />
          <Show when={v().opt.mode === 'escolha'} fallback={
            <Show when={!v().mine?.ok} fallback={<p class="qz-ok">✅ Acertou! Espere os outros.</p>}>
              <form class="g-write" onSubmit={send}>
                <input ref={box} aria-label="Sua resposta" placeholder={v().opt.kind === 'capital' ? 'Qual capital?' : 'Qual país?'} autocomplete="off" enterkeyhint="send" autofocus />
                <button class="primary" type="submit">Responder</button>
              </form>
            </Show>
          }>
            <Show when={!v().mine} fallback={<p class="qz-ok">Resposta enviada: {LETTERS[v().mine!.pick]}. Espere os outros.</p>}>
              <div class="qz-opts">
                <For each={v().q?.opts ?? []}>{(o, i) => <button class="qz-opt" onClick={() => p.link.act('pick', i())}><b>{LETTERS[i()]}</b> {o}</button>}</For>
              </div>
            </Show>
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
      <Match when={v().phase === 'load'}>
        <div class="tv-center"><p class="muted">Pergunta {v().n} de {v().total}</p><h1 class="qz-ready">Prontos? 🌎</h1></div>
      </Match>
      <Match when={true}>
        <div class="tv-center">
          <p class="muted">Pergunta {v().n} de {v().total}</p>
          <strong class="qz-q tv">{v().q?.q}</strong>
          <QImage q={v().q} tv />
          <Show when={v().opt.mode === 'escolha'}>
            <ol class="qz-opts tv">
              <For each={v().q?.opts ?? []}>{(o, i) => <li class={v().right === i() ? 'right' : v().right >= 0 ? 'dim' : ''}><b>{LETTERS[i()]}</b> {o}</li>}</For>
            </ol>
          </Show>
          <Show when={v().phase === 'reveal'} fallback={<p>{v().hits.length ? `${v().hits.length} já responderam` : 'Quem sabe? 🤔'}</p>}>
            <strong class="tv-word" data-testid="tv-answer">{v().answer}</strong>
          </Show>
          <Hits {...p} />
        </div>
      </Match>
    </Switch>
  )
}

export const bandeiras: GameUI = { Phone, Tv }
