import { For, Show, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, Tarja } from '../components/games/Telao'
import { levels, themes } from './Infiltrado'
import { AsyncButton } from '../components/AsyncButton'
import { withDeck } from '../lib/decks'

type View = {
  phase: 'hint' | 'guess' | 'reveal'
  lap: number
  laps: number
  teams: string[][]
  team: number
  giver: string
  theme?: string
  /** Só para quem dá as dicas, até revelar. */
  word?: string
  /** "" = tempo da dica acabou. */
  hints: string[]
  /** Chutes errados; "" = tempo do chute acabou. */
  misses: string[]
  max: number
  /** Quanto cada um da dupla ganha se acertar agora. */
  worth: number
  won?: boolean
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const teamName = (p: P, i: number) => (view(p).teams[i] ?? []).map((id) => nameOf(p, id)).join(' + ')


/** Dicas e chutes intercalados: dica 1, chute 1, dica 2… */
function Board(p: P) {
  const v = () => view(p)
  return (
    <ol class="g-hints" data-testid="hints">
      <For each={v().hints} keyed={false} fallback={<li class="none">Nenhuma dica ainda</li>}>
        {(h, i) => (
          <li class={h() ? '' : 'none'}>
            <small>{i + 1}ª dica</small> {h() || 'tempo esgotado'}
            <Show when={v().misses[i] !== undefined}> <s class="muted">{v().misses[i] || 'sem chute'}</s></Show>
          </li>
        )}
      </For>
    </ol>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => p.room.you ?? ''
  const giver = () => v().giver === me()
  const mate = () => !giver() && (v().teams[v().team] ?? []).includes(me())
  let box: HTMLInputElement | undefined
  createEffect(() => v().hints.length + v().misses.length, () => { if (box) box.value = '' })
  const send = (kind: string) => (e: Event) => { e.preventDefault(); if (box!.value.trim()) p.link.act(kind, box!.value) }
  const myTeam = () => v().teams.findIndex((t) => t.includes(me()))
  return (
    <Show when={v().phase !== 'reveal'} fallback={
      <div class="g-big">
        <p class="muted">A palavra era</p>
        <strong class="g-word">{v().word}</strong>
        <p>{v().won ? `${teamName(p, v().team)} acertaram!` : 'Não acertaram'}</p>
        <Show when={v().gained?.[me()]}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
      </div>
    }>
      <p class="muted" style={{ margin: 0 }}>Vez de <b>{teamName(p, v().team)}</b>{v().theme ? ` · ${v().theme}` : ''}{myTeam() >= 0 && myTeam() !== v().team ? ' · torça em silêncio 🤫' : ''}</p>
      <Show when={giver()}>
        <section class="card">
          <span class="hint">Só você vê</span>
          <strong class="g-word" data-testid="word">{v().word}</strong>
          <span class="hint">Se acertarem agora, cada um ganha {v().worth}.</span>
        </section>
        <form class="g-say" onSubmit={send('hint')}>
          <input ref={(el) => { box = el }} aria-label="Sua dica" placeholder={v().phase === 'hint' ? 'Dica de uma palavra' : 'Esperando o chute…'} maxlength={30} autocomplete="off" enterkeyhint="send" disabled={v().phase !== 'hint'} />
          <button class="primary" type="submit" disabled={v().phase !== 'hint'}>Dar dica</button>
        </form>
      </Show>
      <Show when={mate()}>
        <form class="g-say" onSubmit={send('guess')}>
          <input ref={(el) => { box = el }} aria-label="Seu chute" placeholder={v().phase === 'guess' ? 'Seu chute' : 'Esperando a dica…'} maxlength={30} autocomplete="off" enterkeyhint="send" disabled={v().phase !== 'guess'} />
          <button class="primary" type="submit" disabled={v().phase !== 'guess'}>Chutar</button>
        </form>
        <p class="hint" style={{ margin: 0 }}>Um chute por dica. Vale {v().worth} para cada um.</p>
      </Show>
      <Board {...p} />
      <Show when={giver() || (p.room.control && !p.room.players.find((x) => x.id === v().giver)?.online)}>
        <button class="g-skip" onClick={() => p.link.act('skip')}>Desistir desta palavra</button>
      </Show>
    </Show>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  return (
    <div class="tv-center">
      <div class="tv-ms-head">
        <p>Vez de <b>{teamName(p, v().team)}</b></p>
        <p class="muted">Volta {v().lap} de {v().laps}{v().theme ? ` · ${v().theme}` : ''}</p>
      </div>
      <Show when={v().phase !== 'reveal'} fallback={
        <>
          <Tarja emoji={v().won ? '🎉' : '😬'} text={v().won ? `${teamName(p, v().team)} acertaram! +${v().worth} cada` : 'Não deu! A palavra era…'} />
          <strong class="tv-word" data-testid="tv-word">{v().word}</strong>
        </>
      }>
        <Spot room={p.room} id={v().giver} caption={v().phase === 'hint' ? 'pensa na dica' : 'espera o chute do parceiro'} />
      </Show>
      <Board {...p} />
      <p class="tv-worth">Valendo <b>{v().worth}</b> para cada um da dupla</p>
    </div>
  )
}

const prepare = (o: Record<string, unknown>) => withDeck('duplas', o)

export const duplas: GameUI = { Phone, Tv, prepare }
