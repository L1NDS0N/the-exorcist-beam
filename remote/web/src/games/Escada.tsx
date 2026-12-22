import { For, Match, Show, Switch, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { useAnswered } from '../components/games/Telao'
import { useFeeder } from '../components/games/Feeder'
import { allQuestions, ladderPick, quizIndex, type Category } from '../lib/quizdata'
import { LETTERS, QImage } from './Bandeiras'

type Row = { id: string; playing: boolean; answered: boolean; out: boolean; prize: number; done: boolean; climbed: number; used: Record<string, boolean>; result?: string }
type View = {
  phase: 'load' | 'ask' | 'reveal'
  n: number
  step: number
  level: number
  prizes: number[]
  safe: number[]
  opt: { seconds: number; mode: 'todos' | 'vez'; categories: string[] }
  seat?: string
  q?: { id: string; q: string; img?: string; credit?: string; opts?: string[] }
  right: number
  answer?: string
  rows: Row[]
  votes?: number[]
  playing: boolean
  pick: number
  skip: boolean
  cut: number[]
  used: Record<string, boolean>
  vote: number
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

/** Prêmio em "mil ectoplasmas": 1000 vira "1 milhão". */
export const prize = (k: number) => (k >= 1000 ? `${k / 1000} milhão` : `${k} mil`)
const RESULT: Record<string, string> = { sobe: '⬆️ subiu', pulou: '⏭️ pulou', errou: '💀 caiu', tempo: '⏰ caiu (tempo)', parou: '🛑 parou', topo: '👑 chegou ao topo!' }
const LIVES: [string, string, string][] = [['pular', '⏭️', 'Pular'], ['eliminar', '✂️', 'Eliminar 2'], ['sala', '🗳️', 'Consultar a sala']]

const SAVED = 'hy300.escada'
const defaults = { seconds: 30, mode: 'todos', categories: [] as string[] }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const [cats, setCats] = createSignal<Category[] | null | 'erro'>(null)
  quizIndex().then((i) => setCats(i.perguntas), () => setCats('erro'))
  const go = () => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }
  const toggle = (id: string) => setO((x) => ({ ...x, categories: x.categories.includes(id) ? x.categories.filter((c) => c !== id) : [...x.categories, id] }))
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Modo
          <select value={saved.mode} onChange={(e) => setO((x) => ({ ...x, mode: e.currentTarget.value }))}>
            <option value="todos">Todos respondem juntos</option>
            <option value="vez">Um de cada vez na cadeira</option>
          </select>
        </label>
        <label class="field">Tempo por pergunta
          <select value={String(saved.seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
            <For each={[20, 30, 45, 60]}>{(n) => <option value={String(n)}>{n} s</option>}</For>
          </select>
        </label>
      </div>
      <fieldset class="qz-chips">
        <legend>Categorias (nenhuma = todas)</legend>
        <Show when={Array.isArray(cats())} fallback={<span class="hint">{cats() === 'erro' ? 'Sem conexão com o repertório agora.' : 'Carregando categorias…'}</span>}>
          <For each={cats() as Category[]}>{(c) => (
            <label class="chip"><input type="checkbox" checked={saved.categories.includes(c.id)} onChange={() => toggle(c.id)} /> {c.nome}</label>
          )}</For>
        </Show>
      </fieldset>
      <p class="hint" style={{ margin: 0 }}>12 degraus, do fácil ao cabeludo. Errou, caiu: fica com o último patamar seguro. Ajudas: pular, eliminar 2 e consultar a sala.</p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

function useLadderFeeder(p: P) {
  useFeeder(p, () => (view(p).phase === 'load' ? view(p).n : null), async (n, skip) => {
    const v = view(p)
    const q = ladderPick(await allQuestions(v.opt.categories), v.level, skip)
    return q && { n, id: q.id, q: q.q, a: q.a, img: q.img, credit: q.credit }
  })
}

function Ladder(p: P & { tv?: boolean }) {
  const v = () => view(p)
  return (
    <ol class={`esc-ladder ${p.tv ? 'tv' : ''}`} reversed>
      <For each={[...v().prizes].reverse()}>{(k, i) => {
        const step = () => v().prizes.length - i()
        return <li class={`${step() === v().step + 1 ? 'now' : ''} ${step() <= v().step ? 'done' : ''} ${v().safe.includes(step()) ? 'safe' : ''}`}>{prize(k)}</li>
      }}</For>
    </ol>
  )
}

function Votes(p: { votes?: number[]; right?: number }) {
  const total = () => (p.votes ?? []).reduce((a, b) => a + b, 0) || 1
  return (
    <Show when={p.votes}>
      <div class="esc-votes" data-testid="votes">
        <For each={p.votes}>{(n, i) => (
          <div class={p.right === i() ? 'right' : ''}><span style={{ height: `${(100 * n) / total()}%` }} /><b>{LETTERS[i()]}</b><small>{n}</small></div>
        )}</For>
      </div>
    </Show>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  useLadderFeeder(p)
  const me = () => v().rows.find((r) => r.id === p.room.you)
  return (
    <Switch>
      <Match when={v().phase === 'load'}>
        <div class="g-big"><p class="muted">Degrau {v().step + 1} · vale {prize(v().prizes[v().step] ?? 0)}</p><strong class="g-word">Subindo a escada… 👻</strong></div>
      </Match>
      <Match when={v().phase === 'reveal'}>
        <div class="g-big">
          <p class="muted">Resposta certa</p>
          <strong class="g-word" data-testid="answer">{LETTERS[v().right]}) {v().answer}</strong>
          <Show when={me()?.result}>{(r) => <p class={r() === 'errou' || r() === 'tempo' ? 'qz-bad' : 'qz-ok'}>{RESULT[r()]}</p>}</Show>
          <Show when={me()?.prize}><p>Você tem <b>{prize(me()!.prize)}</b></p></Show>
        </div>
      </Match>
      <Match when={true}>
        <section class="card">
          <span class="hint">Degrau {v().step + 1} de {v().prizes.length} · vale {prize(v().prizes[v().step])}<Show when={v().seat}> · na cadeira: {nameOf(p, v().seat)}</Show></span>
          <strong class="qz-q">{v().q?.q}</strong>
          <QImage q={v().q} />
          <Show when={v().playing} fallback={
            <>
              <p class="hint">{me()?.out ? 'Você caiu, mas pode palpitar para ajudar quem pedir a sala:' : 'Palpite (ajuda quem pedir a sala):'}</p>
              <div class="qz-opts">
                <For each={v().q?.opts ?? []}>{(o, i) => <button class={`qz-opt ${v().vote === i() ? 'on' : ''}`} onClick={() => p.link.act('vote', i())}><b>{LETTERS[i()]}</b> {o}</button>}</For>
              </div>
            </>
          }>
            <Show when={v().pick < 0 && !v().skip} fallback={<p class="qz-ok">{v().skip ? 'Pulou! ⏭️' : `Resposta: ${LETTERS[v().pick]}`}. Espere…</p>}>
              <div class="qz-opts">
                <For each={v().q?.opts ?? []}>{(o, i) => (
                  <button class="qz-opt" disabled={v().cut.includes(i())} onClick={() => p.link.act('pick', i())}><b>{LETTERS[i()]}</b> {v().cut.includes(i()) ? '—' : o}</button>
                )}</For>
              </div>
              <Votes votes={v().votes} />
              <div class="esc-lives">
                <For each={LIVES}>{([id, emoji, label]) => (
                  <button disabled={v().used[id]} onClick={() => p.link.act('life', id)}>{emoji} {label}</button>
                )}</For>
                <button class="danger" onClick={() => p.link.act('stop', null)}>🛑 Parar com {prize(v().step ? v().prizes[v().step - 1] : 0)}</button>
              </div>
            </Show>
          </Show>
        </section>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  createEffect(() => v().phase, (ph, prev) => { if (ph === 'ask' && prev) sfx('start') })
  useAnswered(() => v().rows.filter((r) => r.answered).map((r) => r.id))
  return (
    <div class="esc-tv">
      <div class="tv-center">
        <Switch>
          <Match when={v().phase === 'load'}>
            <p class="muted">Degrau {v().step + 1}<Show when={v().seat}> · na cadeira: {nameOf(p, v().seat)}</Show></p>
            <h1 class="qz-ready">Vale {prize(v().prizes[v().step] ?? 0)} 👻</h1>
          </Match>
          <Match when={true}>
            <p class="muted">Degrau {v().step + 1} · vale {prize(v().prizes[Math.min(v().step, v().prizes.length - 1)])}<Show when={v().seat}> · na cadeira: {nameOf(p, v().seat)}</Show></p>
            <strong class="qz-q tv">{v().q?.q}</strong>
            <QImage q={v().q} tv />
            <ol class="qz-opts tv">
              <For each={v().q?.opts ?? []}>{(o, i) => <li class={v().right === i() ? 'right' : v().right >= 0 ? 'dim' : ''}><b>{LETTERS[i()]}</b> {o}</li>}</For>
            </ol>
            <Show when={v().phase === 'reveal'}><Votes votes={v().votes} right={v().right} /></Show>
            <ul class="qz-hits">
              <For each={v().rows.filter((r) => r.playing || r.result)}>{(r) => (
                <li>{nameOf(p, r.id)} {r.result ? RESULT[r.result] : r.answered ? '✅' : '🤔'}</li>
              )}</For>
            </ul>
          </Match>
        </Switch>
      </div>
      <Ladder {...p} tv />
    </div>
  )
}

export const escada: GameUI = { Phone, Tv, Options }
