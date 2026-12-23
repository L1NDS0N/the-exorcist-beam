import { For, Show, createEffect } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { DictHint } from '../components/games/DictHint'
import { Spot } from '../components/games/Telao'

type Word = { who: string; word: string; ok: boolean }
type View = {
  phase: 'fuse' | 'boom'
  syllable: string
  turn: string
  lives: Record<string, number>
  max: number
  typing?: string
  last?: Word[]
  boomed?: string
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const hearts = (n: number, max: number) => '❤️'.repeat(Math.max(0, n)) + '🖤'.repeat(Math.max(0, max - n))


function Lives(p: P) {
  return (
    <ul class="bb-lives" data-testid="lives">
      <For each={p.room.players}>{(x) => (
        <li class={`${view(p).turn === x.id ? 'turn' : ''} ${(view(p).lives[x.id] ?? 0) <= 0 ? 'out' : ''}`}>
          <span>{x.name}</span> <span aria-label={`${view(p).lives[x.id] ?? 0} vidas`}>{hearts(view(p).lives[x.id] ?? 0, view(p).max)}</span>
        </li>
      )}</For>
    </ul>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const mine = () => v().turn === p.room.you && v().phase === 'fuse'
  let box: HTMLInputElement | undefined
  let typed: number | undefined
  createEffect(() => `${v().turn}:${v().syllable}:${v().last?.length ?? 0}`, () => { if (box) { box.value = ''; if (mine()) box.focus() } })
  const send = (e: Event) => {
    e.preventDefault()
    if (box?.value.trim()) p.link.act('word', box.value)
  }
  const onType = () => { clearTimeout(typed); typed = window.setTimeout(() => p.link.act('type', box?.value ?? ''), 150) }
  const last = () => v().last?.[v().last!.length - 1]
  return (
    <>
      <section class={`card bb-card ${mine() ? 'mine' : ''}`}>
        <span class="hint">{v().phase === 'boom' ? `💥 Estourou com ${nameOf(p, v().boomed)}!` : mine() ? '💣 A bomba está com você!' : `💣 Com ${nameOf(p, v().turn)}`}</span>
        <strong class="g-word bb-syl" data-testid="syllable">{v().syllable}</strong>
        <Show when={mine()}>
          <form class="g-write" onSubmit={send}>
            <input ref={box} aria-label="Sua palavra" placeholder={`Palavra com ${v().syllable}`} autocomplete="off" autocapitalize="off" enterkeyhint="send" onInput={onType} autofocus />
            <button class="primary" type="submit">Passar a bomba</button>
          </form>
        </Show>
      </section>
      <Lives {...p} />
      <Show when={p.room.control && last()?.ok}>
        <button class="g-skip" onClick={() => p.link.act('veto')}>Não vale “{last()!.word}”</button>
        <DictHint word={last()!.word} show="missing" />
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  createEffect(() => v().phase, (ph, prev) => { if (ph === 'boom' && prev) sfx('boom') })
  createEffect(() => v().last?.length ?? 0, (n, prev) => { if (prev !== undefined && n !== prev) sfx('pop') })
  return (
    <div class="tv-center bb-tv">
      <Show when={v().phase === 'boom'} fallback={<Spot room={p.room} id={v().turn} caption="está com a bomba!" />}>
        <Spot room={p.room} id={v().boomed} stamp="KABUM!" burnt />
      </Show>
      <div class={`bb-bomb ${v().phase}`} aria-hidden="true">{v().phase === 'boom' ? '💥' : '💣'}</div>
      <strong class="tv-word bb-syl" data-testid="tv-syllable">{v().syllable}</strong>
      <p>
        <Show when={v().phase === 'boom'} fallback={<>Vez de <b>{nameOf(p, v().turn)}</b> <span class="bb-typing">{v().typing ? `✍️ ${v().typing}` : ''}</span></>}>
          💥 Estourou na mão de <b>{nameOf(p, v().boomed)}</b>!
        </Show>
      </p>
      <Lives {...p} />
      <ul class="bb-words">
        <For each={v().last ?? []}>{(w) => <li class={w.ok ? '' : 'no'}>{nameOf(p, w.who)}: <b>{w.word}</b></li>}</For>
      </ul>
    </div>
  )
}

export const bomba: GameUI = { Phone, Tv }
