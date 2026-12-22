import { For, Match, Show, Switch, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { Stroke } from '../lib/sketch'
import type { GameUI } from '.'
import { Spot, Tarja, useAnswered } from '../components/games/Telao'
import { Board, SketchView } from '../components/games/Sketch'

type Item = { author: string; text?: string; strokes?: Stroke[]; draw?: boolean; stars?: number }
type View = {
  phase: 'play' | 'show'
  step: number
  steps: number
  /** Este passo é de desenhar. */
  draw: boolean
  done: string[]
  /** O que chegou do vizinho: frase para desenhar ou desenho para descrever. */
  prompt?: Item
  sent?: boolean
  mine?: Item
  /** Entrou depois do começo. */
  out?: boolean
  chain: number
  chains: number
  owner?: string
  items?: Item[]
  star?: number
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

const SAVED = 'hy300.cadeia'
const defaults = { write: 45, draw: 90 }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const go = () => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Tempo para escrever
          <select value={String(saved.write)} onChange={(e) => setO((x) => ({ ...x, write: Number(e.currentTarget.value) }))}>
            <For each={[[30, '30 s'], [45, '45 s'], [60, '60 s'], [90, '90 s']]}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
          </select>
        </label>
        <label class="field">Tempo para desenhar
          <select value={String(saved.draw)} onChange={(e) => setO((x) => ({ ...x, draw: Number(e.currentTarget.value) }))}>
            <For each={[[60, '60 s'], [90, '90 s'], [120, '2 min'], [180, '3 min']]}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
          </select>
        </label>
      </div>
      <p class="hint" style={{ margin: 0 }}>Cada um escreve uma frase; o vizinho desenha, o próximo descreve o desenho, e assim por diante. No fim, o telão revela cada corrente e cada um dá uma estrela ao melhor momento (1 ponto para o autor).</p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

function ItemView(p: { item: Item; who: string; label: string }) {
  return (
    <Show when={p.item.draw} fallback={<p class="cd-text">{p.item.text || '(ficou em branco)'}</p>}>
      <SketchView strokes={p.item.strokes} label={`${p.label} de ${p.who}`} class="cd-sketch" />
    </Show>
  )
}

function Write(p: P) {
  const v = () => view(p)
  let box: HTMLInputElement | undefined
  const send = (e: Event) => { e.preventDefault(); if (box!.value.trim()) p.link.act('text', box!.value) }
  return (
    <form class="g-write" onSubmit={send}>
      <input ref={(el) => { box = el }} aria-label={v().step ? 'Descrição do desenho' : 'Sua frase'} placeholder={v().step ? 'O que é este desenho?' : 'Ex.: um pinguim de férias na praia'} maxlength={80} autocomplete="off" enterkeyhint="send" value={v().mine?.text ?? ''} />
      <button class="primary" type="submit">{v().sent ? 'Trocar' : 'Enviar'}</button>
    </form>
  )
}

function Draw(p: P) {
  const v = () => view(p)
  const [list, setList] = createSignal<Stroke[]>(v().mine?.strokes ?? [])
  return (
    <>
      <Board initial={v().mine?.strokes} onChange={setList} />
      <button class="primary" disabled={!list().length} onClick={() => p.link.act('drawing', list())}>{v().sent ? 'Mandar de novo' : 'Pronto, mandar desenho'}</button>
    </>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const items = () => v().items ?? []
  return (
    <Switch>
      <Match when={v().out}><p class="g-big">A partida já começou. Você entra na próxima!</p></Match>
      <Match when={v().phase === 'play'}>
        <section class="card">
          <span class="hint">Passo {v().step + 1} de {v().steps} · {v().step === 0 ? 'escreva uma frase para desenharem' : v().draw ? 'desenhe esta frase' : 'descreva este desenho'}</span>
          <Show when={v().prompt}>{(it) => <ItemView item={it()} who={nameOf(p, it().author)} label="Desenho" />}</Show>
        </section>
        <For each={[v().step]}>{() => (v().draw ? <Draw {...p} /> : <Write {...p} />)}</For>
        <Show when={v().sent}><p class="hint" data-testid="sent">Enviado! Dá para trocar até o tempo acabar.</p></Show>
        <Show when={p.room.control}><button class="g-skip" onClick={() => p.link.act('next')}>Encerrar este passo</button></Show>
      </Match>
      <Match when={true}>
        <p class="hint">Corrente de {nameOf(p, v().owner)} ({v().chain + 1} de {v().chains}). Dê uma estrela ao melhor momento:</p>
        <div class="mm-vote" role="group" aria-label="Sua estrela">
          <For each={items()}>{(it, i) => (
            <button aria-pressed={String(v().star === i()) as 'true' | 'false'} disabled={it.author === p.room.you || !it.author} onClick={() => p.link.act('star', i())}>
              <b>{i() + 1}</b> <span>{it.draw ? `desenho de ${nameOf(p, it.author) || '?'}` : it.text || '(em branco)'}</span>
            </button>
          )}</For>
        </div>
        <Show when={p.room.control}><button class="g-skip" onClick={() => p.link.act('next')}>Avançar</button></Show>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => (v().phase === 'play' ? v().done : undefined))
  const last = () => (v().items ?? []).at(-1)
  let strip: HTMLOListElement | undefined
  createEffect(() => v().items?.length, () => { strip?.lastElementChild?.scrollIntoView?.({ behavior: 'smooth', inline: 'center', block: 'nearest' }) })
  return (
    <Show when={v().phase === 'show'} fallback={
      <div class="tv-center">
        <Tarja emoji="📞" text={v().step === 0 ? 'Escreva uma frase no celular!' : v().draw ? 'Hora de desenhar!' : 'Descreva o desenho!'} testid="tv-cd-title" />
        <p class="tv-worth">Passo <b>{v().step + 1}</b> de {v().steps}</p>
        <p class="muted">{v().done.length} de {p.room.players.length} já mandaram</p>
      </div>
    }>
      <Show when={last()?.author}><Spot room={p.room} id={last()!.author} caption={last()!.draw ? 'desenhou' : 'escreveu'} /></Show>
      <div class="tv-center cd-tv">
        <Tarja emoji="📞" text={`A corrente de ${nameOf(p, v().owner)}`} />
        <ol class="cd-chain" ref={(el) => { strip = el }} data-testid="tv-chain">
          <For each={v().items ?? []}>{(it, i) => (
            <li class={`cd-step ${i() === (v().items?.length ?? 0) - 1 ? 'now' : ''}`}>
              <small class="cd-who">{i() + 1}. {nameOf(p, it.author) || '?'}{it.stars ? ` · ${'⭐'.repeat(Math.min(it.stars, 5))}` : ''}</small>
              <ItemView item={it} who={nameOf(p, it.author)} label="Desenho" />
            </li>
          )}</For>
        </ol>
        <p class="muted">Corrente {v().chain + 1} de {v().chains} · dê sua estrela no celular</p>
      </div>
    </Show>
  )
}

export const cadeia: GameUI = { Phone, Tv, Options }
