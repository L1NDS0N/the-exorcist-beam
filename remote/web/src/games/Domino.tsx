import { For, Show, createEffect } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { Spot } from '../components/games/Telao'
import { isKnown } from '../lib/wordcheck'
import { useLeft } from './Mimica'

type Word = { who?: string; word: string; known: boolean; no?: boolean }
type View = {
  phase: 'turn' | 'out'
  turn: string
  need: string
  loose?: string
  alive: Record<string, boolean>
  chain: Word[]
  total: number
  gone?: string
  why?: string
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const DECKS = ['bomba', 'animais', 'comida', 'frutas', 'coisas', 'casa', 'lugares', 'profissoes']


function Chain(p: P) {
  return (
    <ol class="dm-chain">
      <For each={view(p).chain}>{(w) => <li class={w.no ? 'no' : ''}><b>{w.word}</b><Show when={w.who}> <small>{nameOf(p, w.who)}{w.known ? '' : ' ?'}</small></Show></li>}</For>
    </ol>
  )
}

const needText = (v: View) => v.loose ? `${v.need} (ou ${v.loose})` : v.need

function Phone(p: P) {
  const v = () => view(p)
  const left = useLeft(p)
  const mine = () => v().turn === p.room.you && v().phase === 'turn'
  const proxy = () => !mine() && p.room.control && v().phase === 'turn'
  let box: HTMLInputElement | undefined
  createEffect(() => `${v().turn}:${v().total}`, () => { if (box) { box.value = ''; if (mine()) box.focus() } })
  const send = async (e: Event) => {
    e.preventDefault()
    const word = box?.value.trim()
    if (word) p.link.act('word', { word, known: await isKnown(word, DECKS) })
  }
  const last = () => v().chain[v().chain.length - 1]
  return (
    <>
      <section class={`card bb-card ${mine() ? 'mine' : ''}`}>
        <span class="hint">{v().phase === 'out' ? `🚪 ${nameOf(p, v().gone)} saiu: ${v().why}` : mine() ? `Sua vez! ${left()} s` : `Vez de ${nameOf(p, v().turn)} · ${left()} s`}</span>
        <span class="muted">Depois de <b>{last()?.word}</b>, comece com</span>
        <strong class="g-word bb-syl">{needText(v())}</strong>
        <Show when={mine() || proxy()}>
          <form class="g-write" onSubmit={send}>
            <input ref={box} aria-label="Sua palavra" placeholder={proxy() ? `Palavra de ${nameOf(p, v().turn)}` : `${v().need}…`} autocomplete="off" autocapitalize="off" enterkeyhint="send" />
            <button class="primary" type="submit">Encaixar</button>
          </form>
        </Show>
        <Show when={proxy()}><button class="g-skip" onClick={() => p.link.act('stuck')}>{nameOf(p, v().turn)} travou</button></Show>
      </section>
      <Show when={p.room.control && v().phase === 'turn' && last()?.who}>
        <button class="g-skip" onClick={() => p.link.act('veto')}>Não vale “{last()!.word}”</button>
      </Show>
      <Chain {...p} />
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  const left = useLeft(p)
  createEffect(() => v().total, (n, prev) => { if (prev !== undefined && n > prev) sfx('pop') })
  createEffect(() => v().phase, (ph, prev) => { if (ph === 'out' && prev) sfx('wrong') })
  return (
    <div class="tv-center bb-tv">
      <Show when={v().phase === 'out'} fallback={<Spot room={p.room} id={v().turn} caption="é a vez" />}>
        <Spot room={p.room} id={v().gone} stamp="FORA!" burnt caption={v().why} />
      </Show>
      <p class="tv-theme">Comece com</p>
      <strong class="tv-word bb-syl">{needText(v())}</strong>
      <Show when={v().phase === 'turn'}><strong class={`mm-big ${left() <= 5 ? 'hurry' : ''}`}>{left()}</strong></Show>
      <Chain {...p} />
      <ul class="bb-lives">
        <For each={p.room.players}>{(x) => <li class={`${v().turn === x.id ? 'turn' : ''} ${v().alive[x.id] ? '' : 'out'}`}><span>{x.name}</span></li>}</For>
      </ul>
    </div>
  )
}

export const domino: GameUI = { Phone, Tv }
