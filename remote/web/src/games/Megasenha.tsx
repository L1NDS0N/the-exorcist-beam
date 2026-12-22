import { For, Match, Show, Switch, createEffect, createSignal, onSettled } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, useAnswered } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { categories, fetchWords } from '../lib/wordsource'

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

const themes: [string, string][] = [['', 'Todos'], ['animais', 'Animais'], ['comida', 'Comida e bebida'], ['casa', 'Casa'], ['lugares', 'Lugares'], ['profissoes', 'Profissões'],
  ['coisas', 'Coisas'], ['natureza', 'Natureza e corpo'], ['festa', 'Festa e sentimentos'], ['web', 'Da internet (escolher categorias)'], ['meu', 'Minhas palavras']]

const SAVED = 'hy300.megasenha'
const defaults = { theme: '', level: '', laps: 2, seconds: 45, hints: 5, words: '', cats: ['animais', 'objetos', 'profissoes'] as string[] }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const set = (v: Partial<typeof defaults>) => setO((x) => ({ ...x, ...v }))
  const pick = (label: string, key: keyof typeof defaults, list: [string | number, string][]) => (
    <label class="field">{label}
      <select value={String(saved[key])} onChange={(e) => set({ [key]: typeof defaults[key] === 'number' ? Number(e.currentTarget.value) : e.currentTarget.value })}>
        <For each={list}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
      </select>
    </label>
  )
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const { cats, ...rest } = o()
    if (rest.theme !== 'web') return p.start(rest)
    // Palavras das APIs públicas (cache de dias); sem rede, o agente usa o baralho embutido.
    const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
    p.start({ ...rest, theme: '', cards })
  }
  const toggle = (id: string, on: boolean) => set({ cats: on ? [...o().cats, id] : o().cats.filter((x) => x !== id) })
  return (
    <div class="g-options">
      <div class="g-two">
        {pick('Tema', 'theme', themes)}
        <Show when={o().theme !== 'meu'}>{pick('Dificuldade', 'level', [['', 'Misturada'], ['facil', 'Fácil'], ['medio', 'Média'], ['dificil', 'Difícil']])}</Show>
        {pick('Voltas', 'laps', [1, 2, 3, 4, 5].map((n) => [n, n === 1 ? '1 volta' : `${n} voltas`]))}
        {pick('Dicas por palavra', 'hints', [3, 5, 7].map((n) => [n, `${n} dicas`]))}
        {pick('Tempo por dica', 'seconds', [[0, 'Sem tempo'], [30, '30 s'], [45, '45 s'], [60, '60 s'], [90, '90 s']])}
      </div>
      <Show when={o().theme === 'meu'}>
        <label class="field">Palavras (uma por linha, pelo menos 5)
          <textarea rows="5" maxlength={1500} value={saved.words} onInput={(e) => set({ words: e.currentTarget.value })} placeholder={'Vó Lourdes\nPraia Grande\nLasanha'} />
        </label>
      </Show>
      <Show when={o().theme === 'web'}>
        <fieldset class="field g-cats" data-testid="ms-cats"><legend>Categorias (Wikidata e IBGE; sem internet, usa o baralho do projetor)</legend>
          <For each={categories}>{(c) => (
            <label><input type="checkbox" checked={saved.cats.includes(c.id)} onChange={(e) => toggle(c.id, e.currentTarget.checked)} /> {c.name}</label>
          )}</For>
        </fieldset>
      </Show>
      <p class="hint" style={{ margin: 0 }}>Em cada volta, todos são dealer uma vez.</p>
      <AsyncButton class="primary" run={go} disabled={o().theme === 'web' && !o().cats.length}>Começar</AsyncButton>
    </div>
  )
}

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

export const megasenha: GameUI = { Phone, Tv, Options }
