import { For, Match, Show, Switch, createEffect, createSignal, onSettled } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, useAnswered } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { categories, fetchWords } from '../lib/wordsource'
import { levelChoices, withDeck, wordThemes } from '../lib/decks'

type View = {
  phase: 'clue' | 'reveal'
  lap: number
  laps: number
  dealer: string
  theme?: string
  /** Só chega ao celular do dealer; aos outros, quando revela. */
  word?: string
  /** "" = o tempo da dica acabou sem dica. */
  hints: string[]
  max: number
  guesses?: { player: string; text: string }[]
  /** Quanto vale acertar agora: [quem acerta, dealer]. */
  worth: [number, number]
  skips: number
  winner?: string
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

const themes: [string, string][] = [...wordThemes, ['web', 'Da internet (Wikidata/IBGE)'], ['meu', 'Minhas palavras']]


function Hints(p: { list: string[] }) {
  return (
    <ol class="g-hints" data-testid="hints">
      <For each={p.list} keyed={false} fallback={<li class="none">Nenhuma dica ainda</li>}>
        {(h, i) => <li class={h() ? '' : 'none'}><small>{i + 1}ª dica</small> {h() || 'tempo esgotado'}</li>}
      </For>
    </ol>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const dealer = () => v().dealer === p.room.you
  let box: HTMLInputElement | undefined
  // dica aceita: limpa o campo (recusada, o texto fica para corrigir)
  createEffect(() => v().hints.length, () => { if (dealer() && box) box.value = '' })
  const hint = (e: Event) => { e.preventDefault(); if (box!.value.trim()) p.link.act('hint', box!.value) }
  const guess = (e: Event) => { e.preventDefault(); if (box!.value.trim()) { p.link.act('guess', box!.value); box!.value = '' } }
  return (
    <Show when={v().phase === 'clue'} fallback={
      <div class="g-big">
        <p class="muted">A palavra era</p>
        <strong class="g-word">{v().word}</strong>
        <p>{v().winner === p.room.you ? 'Você acertou!' : v().winner ? `${nameOf(p, v().winner)} acertou` : 'Ninguém acertou'}</p>
        <Show when={v().gained?.[p.room.you ?? '']}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
      </div>
    }>
      <Switch>
        <Match when={dealer()}>
          <section class="card">
            <span class="hint">Só você vê{v().theme ? ` · ${v().theme}` : ''}</span>
            <strong class="g-word" data-testid="word">{v().word}</strong>
            <span class="hint">Se acertarem agora, você ganha {v().worth[1]} e quem acertar, {v().worth[0]}.</span>
          </section>
          <form class="g-say" onSubmit={hint}>
            <input ref={(el) => { box = el }} aria-label="Sua dica" placeholder="Dica de uma palavra" maxlength={30} autocomplete="off" enterkeyhint="send" disabled={v().hints.length >= v().max} />
            <button class="primary" type="submit" disabled={v().hints.length >= v().max}>Dar dica</button>
          </form>
          <Hints list={v().hints} />
          <button class="g-skip" onClick={() => p.link.act('skip')}>{v().hints.some(Boolean) || !v().skips ? 'Desistir desta palavra' : `Trocar a palavra (${v().skips})`}</button>
        </Match>
        <Match when={!dealer()}>
          <p class="muted" style={{ margin: 0 }}>{nameOf(p, v().dealer)} está dando as dicas{v().theme ? ` · ${v().theme}` : ''}</p>
          <Hints list={v().hints} />
          <form class="g-say" onSubmit={guess}>
            <input ref={(el) => { box = el }} aria-label="Seu palpite" placeholder="Seu palpite" maxlength={30} autocomplete="off" enterkeyhint="send" />
            <button class="primary" type="submit" disabled={!v().hints.some(Boolean)}>Chutar</button>
          </form>
          <p class="hint" style={{ margin: 0 }}>Vale {v().worth[0]} pontos agora.</p>
          <Guesses {...p} />
          <Show when={p.room.control && !p.room.players.find((x) => x.id === v().dealer)?.online}>
            <button class="g-skip" onClick={() => p.link.act('skip')}>{nameOf(p, v().dealer)} caiu: pular a vez</button>
          </Show>
        </Match>
      </Switch>
    </Show>
  )
}

function Guesses(p: P) {
  return (
    <ul class="g-guesses" aria-label="Palpites errados" data-testid="guesses">
      <For each={view(p).guesses ?? []} keyed={false}>{(g) => <li><s>{g().text}</s> {nameOf(p, g().player)}</li>}</For>
    </ul>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => (v().guesses ?? []).map((g) => g.player))
  return (
    <Show when={v().phase === 'clue'} fallback={<><Show when={v().winner}><Spot room={p.room} id={v().winner} stamp={`+${v().gained?.[v().winner!] ?? ''}`} tone="green" caption={`acertou a dica de ${nameOf(p, v().dealer)}`} /></Show><Reveal {...p} /></>}>
      <Spot room={p.room} id={v().dealer} caption="dá as dicas" />
      <div class="tv-ms-head">
        <p><b>{nameOf(p, v().dealer)}</b> dá as dicas</p>
        <p class="muted">Volta {v().lap} de {v().laps}{v().theme ? ` · ${v().theme}` : ''}</p>
      </div>
      <Hints list={v().hints} />
      <Guesses {...p} />
      <p class="tv-worth">Valendo <b>{v().worth[0]}</b> para quem acertar e <b>{v().worth[1]}</b> para o dealer</p>
    </Show>
  )
}

/** Palavra em destaque; os pontos voam até a linha de cada um no placar. */
function Reveal(p: P) {
  const v = () => view(p)
  let root!: HTMLDivElement
  onSettled(() => {
    if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
    root.querySelectorAll<HTMLElement>('[data-to]').forEach((el) => {
      const row = document.querySelector(`[data-player="${el.dataset.to}"]`)
      if (!row) return
      const a = el.getBoundingClientRect(), b = row.getBoundingClientRect()
      const to = `translate(${b.right - a.right}px, ${b.top - a.top}px) scale(.5)`
      el.animate([{ transform: 'scale(0)' }, { transform: 'scale(1.3)', offset: .2 }, { transform: 'none', offset: .55 }, { transform: to, opacity: 1, offset: .95 }, { transform: to, opacity: 0 }], { duration: 2600, easing: 'ease-in-out', fill: 'forwards' })
    })
  })
  return (
    <div class="tv-center tv-reveal" ref={root}>
      <p>{v().winner ? `${nameOf(p, v().winner)} acertou!` : 'Ninguém acertou. Era…'}</p>
      <strong class="tv-word" data-testid="tv-word">{v().word}</strong>
      <div class="tv-gain">
        <For each={Object.entries(v().gained ?? {})}>{([id, n]) => <span data-to={id}>+{n} {nameOf(p, id)}</span>}</For>
      </div>
    </div>
  )
}

/** Minhas palavras vão como estão; internet: o navegador busca; senão, monte do repertório. */
async function prepare(o: Record<string, unknown>) {
  const { cats, ...rest } = o as { cats: string[]; theme: string; level: string }
  if (rest.theme === 'meu') return rest
  if (rest.theme !== 'web') return withDeck('megasenha', rest)
  const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
  return { ...rest, theme: '', cards }
}

export const megasenha: GameUI = { Phone, Tv, prepare }
