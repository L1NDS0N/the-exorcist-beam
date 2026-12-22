import { For, Match, Show, Switch, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { MEMEGEN_CREDIT, memeUrl } from '../lib/memes'
import type { GameUI } from '.'
import { Spot, Tarja, useAnswered } from '../components/games/Telao'

type Caption = { top: string; bottom: string; mine?: boolean; votes?: number; author?: string }
type View = {
  phase: 'write' | 'vote' | 'reveal'
  round: number
  rounds: number
  /** Id do modelo no memegen.link. */
  template: string
  done: string[]
  mine?: Caption
  entries?: Caption[]
  vote?: number
  winners?: string[]
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

const SAVED = 'hy300.memes'
const defaults = { rounds: 5, seconds: 60 }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const go = () => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Rodadas
          <select value={String(saved.rounds)} onChange={(e) => setO((x) => ({ ...x, rounds: Number(e.currentTarget.value) }))}>
            <For each={[1, 3, 5, 8]}>{(n) => <option value={String(n)}>{n === 1 ? '1 rodada' : `${n} rodadas`}</option>}</For>
          </select>
        </label>
        <label class="field">Tempo para escrever
          <select value={String(saved.seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
            <For each={[[30, '30 s'], [60, '60 s'], [90, '90 s'], [120, '2 min']]}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
          </select>
        </label>
      </div>
      <p class="hint" style={{ margin: 0 }}>Todo mundo legenda o mesmo meme no celular. As legendas aparecem no telão sem o nome de quem escreveu; vote na melhor. A mais votada ganha o ponto.</p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

/** O meme com a legenda, renderizado pelo memegen.link (WebP). */
function Meme(p: { template: string; c?: Caption; width: number; label?: string }) {
  return <img class="mm-img" src={memeUrl(p.template, p.c?.top ?? '', p.c?.bottom ?? '', p.width)} alt={p.label ?? `${p.c?.top ?? ''} / ${p.c?.bottom ?? ''}`} loading="lazy" />
}

function Phone(p: P) {
  const v = () => view(p)
  const [top, setTop] = createSignal('')
  const [bottom, setBottom] = createSignal('')
  createEffect(() => `${v().round}`, () => { setTop(v().mine?.top ?? ''); setBottom(v().mine?.bottom ?? '') })
  const send = (e: Event) => { e.preventDefault(); p.link.act('caption', { top: top(), bottom: bottom() }) }
  return (
    <Switch>
      <Match when={v().phase === 'write'}>
        <section class="card">
          <span class="hint">Rodada {v().round} de {v().rounds} · escreva a legenda</span>
          <Meme template={v().template} c={{ top: top(), bottom: bottom() }} width={480} label="Prévia do seu meme" />
          <form class="g-write" onSubmit={send}>
            <input aria-label="Texto de cima" placeholder="Texto de cima" maxlength={60} value={top()} onInput={(e) => setTop(e.currentTarget.value)} autocomplete="off" />
            <input aria-label="Texto de baixo" placeholder="Texto de baixo" maxlength={60} value={bottom()} onInput={(e) => setBottom(e.currentTarget.value)} autocomplete="off" enterkeyhint="send" />
            <button class="primary" type="submit" disabled={!top().trim() && !bottom().trim()}>{v().mine ? 'Atualizar legenda' : 'Enviar legenda'}</button>
          </form>
          <Show when={v().mine}><p class="hint" data-testid="sent">Legenda enviada. Dá para trocar até o tempo acabar.</p></Show>
        </section>
        <p class="hint credit">{MEMEGEN_CREDIT}</p>
      </Match>
      <Match when={v().phase === 'vote'}>
        <p class="hint">Olhe o telão e vote no número da melhor legenda.</p>
        <div class="mm-vote" role="group" aria-label="Seu voto">
          <For each={v().entries ?? []}>{(c, i) => (
            <button aria-pressed={String(v().vote === i()) as 'true' | 'false'} disabled={c.mine} onClick={() => p.link.act('vote', i())}>
              <b>{i() + 1}</b> <span>{c.mine ? '(a sua)' : `${c.top} ${c.bottom}`.trim()}</span>
            </button>
          )}</For>
        </div>
        <Show when={p.room.control}><button class="g-skip" onClick={() => p.link.act('skip')}>Encerrar a votação</button></Show>
      </Match>
      <Match when={true}>
        <div class="g-big">
          <Show when={v().winners?.length} fallback={<p>Ninguém pontuou nesta rodada.</p>}>
            <p>Mais votado: <b data-testid="meme-winner">{v().winners!.map((id) => nameOf(p, id)).join(', ')}</b></p>
          </Show>
          <Show when={v().winners?.includes(p.room.you ?? '')}><strong class="g-plus">+1</strong></Show>
        </div>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => v().done)
  return (
    <Switch>
      <Match when={v().phase === 'write'}>
        <div class="tv-center mm-tv">
          <Tarja emoji="🖼️" text="Legende o meme no celular!" testid="tv-meme-title" />
          <Meme template={v().template} width={640} label="Meme da rodada" />
          <p class="muted">Rodada {v().round} de {v().rounds} · {v().done.length} de {p.room.players.length} já escreveram</p>
        </div>
      </Match>
      <Match when={true}>
        <Show when={v().phase === 'reveal' && v().winners?.length === 1}>
          <Spot room={p.room} id={v().winners![0]} caption="mais votado" stamp="+1" tone="green" />
        </Show>
        <div class="tv-center">
          <Tarja emoji={v().phase === 'vote' ? '🗳️' : '🏆'} text={v().phase === 'vote' ? 'Vote no celular!' : 'Resultado'} />
          <ul class="mm-grid" data-testid="tv-entries">
            <For each={v().entries ?? []}>{(c, i) => (
              <li class={v().phase === 'reveal' && v().winners?.includes(c.author ?? '') ? 'win' : ''}>
                <b class="mm-n">{i() + 1}</b>
                <Meme template={v().template} c={c} width={360} />
                <Show when={v().phase === 'reveal'}><span class="mm-who">{nameOf(p, c.author)} · {c.votes ?? 0} {c.votes === 1 ? 'voto' : 'votos'}</span></Show>
              </li>
            )}</For>
          </ul>
          <p class="hint credit">{MEMEGEN_CREDIT}</p>
        </div>
      </Match>
    </Switch>
  )
}

export const memes: GameUI = { Phone, Tv, Options }
