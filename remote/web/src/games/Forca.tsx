import { For, Show, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, Tarja, useAnswered } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { categories, fetchWords } from '../lib/wordsource'

type View = {
  mode: 'coop' | 'comp'
  phase: 'play' | 'reveal'
  round: number
  rounds: number
  theme?: string
  /** Uma casa por caractere: letra aberta, "_" ou separador. */
  mask: string[]
  used: string[]
  wrong: string[]
  misses: number
  lives: number
  turn?: string
  voted?: string[]
  mine?: string
  word?: string
  solver?: string
  won?: boolean
  gained?: Record<string, number>
  event?: string
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
export const ABC = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('')

const themes: [string, string][] = [['', 'Todos'], ['animais', 'Animais'], ['comida', 'Comida e bebida'], ['casa', 'Casa'], ['lugares', 'Lugares'], ['profissoes', 'Profissões'],
  ['coisas', 'Coisas'], ['natureza', 'Natureza e corpo'], ['festa', 'Festa e sentimentos'], ['web', 'Da internet (escolher categorias)'], ['meu', 'Minhas palavras']]

const SAVED = 'hy300.forca'
const defaults = { mode: 'coop', theme: '', level: '', rounds: 5, seconds: 25, words: '', cats: ['animais', 'objetos', 'frutas'] as string[] }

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
    // Mesmo caminho da Megasenha: o navegador busca e manda o baralho; só o agente guarda.
    const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
    p.start({ ...rest, theme: '', cards })
  }
  const toggle = (id: string, on: boolean) => set({ cats: on ? [...o().cats, id] : o().cats.filter((x) => x !== id) })
  const seg = (v: string, label: string, tip: string) => (
    <button type="button" aria-pressed={String(o().mode === v) as 'true' | 'false'} data-tip={tip} onClick={() => set({ mode: v })}>{label}</button>
  )
  return (
    <div class="g-options">
      <div class="seg" role="group" aria-label="Modo">
        {seg('coop', 'Cooperativo', 'Todos contra o fantasma: a letra mais votada vale')}
        {seg('comp', 'Competitivo', 'Cada um na sua vez; acertou, joga de novo')}
      </div>
      <div class="g-two">
        {pick('Tema', 'theme', themes)}
        <Show when={o().theme !== 'meu'}>{pick('Dificuldade', 'level', [['', 'Misto'], ['facil', 'Fácil'], ['medio', 'Médio'], ['dificil', 'Difícil']])}</Show>
        {pick('Palavras', 'rounds', [3, 5, 8, 10].map((n) => [n, `${n} palavras`]))}
        {pick(o().mode === 'coop' ? 'Tempo por votação' : 'Tempo por vez', 'seconds', [[0, 'Sem tempo'], [15, '15 s'], [25, '25 s'], [40, '40 s'], [60, '60 s']])}
      </div>
      <Show when={o().theme === 'meu'}>
        <label class="field">Palavras (uma por linha, só letras)
          <textarea rows="5" maxlength={1500} value={saved.words} onInput={(e) => set({ words: e.currentTarget.value })} placeholder={'Jabuticaba\nPraia Grande\nLasanha'} />
        </label>
      </Show>
      <Show when={o().theme === 'web'}>
        <fieldset class="field g-cats"><legend>Categorias (sem internet, usa o baralho do projetor)</legend>
          <For each={categories}>{(c) => (
            <label><input type="checkbox" checked={saved.cats.includes(c.id)} onChange={(e) => toggle(c.id, e.currentTarget.checked)} /> {c.name}</label>
          )}</For>
        </fieldset>
      </Show>
      <p class="hint" style={{ margin: 0 }}>
        {o().mode === 'coop' ? 'Todos votam uma letra no celular; a mais votada é jogada. Sete erros e o fantasma escapa!'
          : 'Letra certa vale 1 ponto por casa e você joga de novo; adivinhar a palavra dá bônus. Errou, passa a vez.'}
      </p>
      <AsyncButton class="primary" run={go} disabled={o().theme === 'web' && !o().cats.length}>Começar</AsyncButton>
    </div>
  )
}

/** Casa assombrada: cada erro acende uma parte do fantasma (nada de forca de verdade). */
export function Ghost(p: { misses: number; lives: number; escaped?: boolean }) {
  const on = (n: number) => p.misses >= Math.ceil((n * p.lives) / 7)
  return (
    <svg class={`fc-ghost ${p.escaped ? 'escaped' : ''}`} viewBox="0 0 200 200" role="img" aria-label={`Fantasma: ${p.misses} de ${p.lives} erros`} data-testid="fc-ghost" data-misses={p.misses}>
      <path class="fc-house" d="M30 190V95L100 40l70 55v95z" />
      <rect class="fc-door" x="85" y="140" width="30" height="50" rx="15" />
      <Show when={on(1)}><path class="fc-part" d="M70 150c0-45 12-75 30-75s30 30 30 75l-10-8-10 8-10-8-10 8-10-8z" /></Show>
      <Show when={on(2)}><circle class="fc-eye" cx="90" cy="105" r="6" /></Show>
      <Show when={on(3)}><circle class="fc-eye" cx="110" cy="105" r="6" /></Show>
      <Show when={on(4)}><ellipse class="fc-mouth" cx="100" cy="125" rx="7" ry="9" /></Show>
      <Show when={on(5)}><path class="fc-part" d="M70 120c-15-5-22-15-25-25M130 120c15-5 22-15 25-25" /></Show>
      <Show when={on(6)}><path class="fc-chain" d="M60 70q40 30 80 0" /></Show>
      <Show when={on(7)}><text class="fc-boo" x="100" y="30" text-anchor="middle">BUUU!</text></Show>
    </svg>
  )
}

function Word(p: { mask: string[]; big?: boolean }) {
  return (
    <p class={`fc-word ${p.big ? 'big' : ''}`} data-testid="fc-word" aria-label={p.mask.join('')}>
      <For each={p.mask}>{(c) => <span class={c === '_' ? 'blank' : c === ' ' ? 'gap' : /[\p{L}]/u.test(c) ? 'open' : 'sep'}>{c === '_' ? '' : c}</span>}</For>
    </p>
  )
}

function Status(p: P) {
  const v = () => view(p)
  return (
    <p class="fc-status" data-testid="fc-status">
      <Show when={v().mode === 'comp'} fallback={<>Equipe contra o fantasma · {v().voted?.length ?? 0} de {p.room.players.filter((x) => x.online).length} votaram</>}>
        {v().turn === p.room.you ? 'Sua vez!' : `Vez de ${nameOf(p, v().turn)}`}
      </Show>
    </p>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const myTurn = () => v().mode === 'coop' || v().turn === p.room.you
  let box: HTMLInputElement | undefined
  const solve = (e: Event) => { e.preventDefault(); if (box!.value.trim()) { p.link.act('solve', box!.value); box!.value = '' } }
  return (
    <Show when={v().phase === 'play'} fallback={
      <div class="g-big">
        <p class="muted">{v().won ? (v().solver ? `${v().solver === p.room.you ? 'Você' : nameOf(p, v().solver)} adivinhou!` : 'Palavra completa!') : 'O fantasma escapou! Era'}</p>
        <strong class="g-word">{v().word}</strong>
        <Show when={v().gained?.[p.room.you ?? '']}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
      </div>
    }>
      <div class="fc">
        <p class="muted" style={{ margin: 0 }}>{v().theme || 'Palavra'} · {v().round} de {v().rounds} · erros {v().misses}/{v().lives}</p>
        <Word mask={v().mask} />
        <Status {...p} />
        <Show when={v().event}><p class="hint" style={{ margin: 0 }}>{v().event}</p></Show>
        <div class="fc-keys" role="group" aria-label="Letras">
          <For each={ABC}>{(l) => {
            const used = () => v().used.includes(l.toLowerCase())
            return (
              <button class={`fc-key ${v().wrong.includes(l) ? 'wrong' : used() ? 'right' : ''} ${v().mine === l.toLowerCase() ? 'mine' : ''}`}
                disabled={used() || !myTurn()} data-testid={`key-${l}`} onClick={() => p.link.act('letter', l)}>{l}</button>
            )
          }}</For>
        </div>
        <form class="g-say" onSubmit={solve}>
          <input ref={box} maxlength={40} placeholder="Chutar a palavra" aria-label="Chutar a palavra" disabled={!myTurn()} autocomplete="off" />
          <button class="primary" disabled={!myTurn()}>Chutar</button>
        </form>
        <p class="hint" style={{ margin: 0 }}>Chute errado conta como erro. Acentos não importam: A abre Á, Â e Ã.</p>
      </div>
    </Show>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => v().voted)
  return (
    <>
      <Show when={v().mode === 'comp' && v().phase === 'play'}><Spot room={p.room} id={v().turn} caption="escolhendo a letra" /></Show>
      <Show when={v().phase === 'reveal' && v().solver}><Spot room={p.room} id={v().solver} stamp={`+${v().gained?.[v().solver!] ?? ''}`} tone="green" caption="adivinhou" /></Show>
      <div class="tv-center fc tv-fc">
        <Tarja emoji="👻" text={v().phase === 'reveal' ? (v().won ? 'O fantasma foi preso!' : 'O fantasma escapou!') : (v().theme || 'Forca Assombrada')} testid="tv-fc-title" />
        <div class="fc-stage">
          <Ghost misses={v().misses} lives={v().lives} escaped={v().phase === 'reveal' && !v().won} />
          <div>
            <Word mask={v().mask} big />
            <p class="fc-wrong" data-testid="fc-wrong">Erradas: <For each={v().wrong} fallback={<span class="muted">nenhuma</span>}>{(l) => <b>{l}</b>}</For></p>
            <Show when={v().phase === 'play'}><Status {...p} /></Show>
            <Show when={v().event}><p class="tv-worth">{v().event}</p></Show>
          </div>
        </div>
        <p class="tv-worth">Palavra {v().round} de {v().rounds} · {v().lives - v().misses} chances</p>
      </div>
    </>
  )
}

export const forca: GameUI = { Phone, Tv, Options }
