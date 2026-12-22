import { For, Show, createEffect, createSignal, onCleanup } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { Spot, Tarja } from '../components/games/Telao'
import { isWord, knownWords } from '../lib/letra'
const ABC = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('')

type View = {
  phase: 'play' | 'challenge' | 'judge' | 'lost'
  frag: string
  turn: string
  lastBy?: string
  lives: Record<string, number>
  max: number
  min: number
  who?: string
  by?: string
  word?: string
  loser?: string
  reason?: string
  history?: string[]
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const hearts = (n: number, max: number) => '❤️'.repeat(Math.max(0, n)) + '🖤'.repeat(Math.max(0, max - n))

const SAVED = 'hy300.letra'
const defaults = { seconds: 20, lives: 2 }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  void knownWords() // já vai baixando a lista para conferir as palavras
  const go = () => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Tempo por vez
          <select value={String(saved.seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
            <For each={[[12, '12 s'], [20, '20 s'], [30, '30 s'], [45, '45 s']]}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
          </select>
        </label>
        <label class="field">Vidas
          <select value={String(saved.lives)} onChange={(e) => setO((x) => ({ ...x, lives: Number(e.currentTarget.value) }))}>
            <For each={[1, 2, 3]}>{(n) => <option value={String(n)}>{n === 1 ? '1 vida' : `${n} vidas`}</option>}</For>
          </select>
        </label>
      </div>
      <p class="hint" style={{ margin: 0 }}>Na sua vez, ponha uma letra no fim. Quem fechar uma palavra de 4 letras ou mais, ou travar, perde uma vida. Acha que o anterior está blefando? Desafie: ele tem de mostrar a palavra. O celular do anfitrião confere no dicionário e o anfitrião tem a palavra final.</p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

function Lives(p: P) {
  const v = () => view(p)
  return (
    <ul class="bb-lives">
      <For each={p.room.players}>{(x) => (
        <li class={`${v().turn === x.id && v().phase === 'play' ? 'turn' : ''} ${(v().lives[x.id] ?? 0) <= 0 ? 'out' : ''}`}>
          <span>{x.name}</span> <span aria-label={`${v().lives[x.id] ?? 0} vidas`}>{hearts(v().lives[x.id] ?? 0, v().max)}</span>
        </li>
      )}</For>
    </ul>
  )
}

function Frag(p: { text: string; big?: boolean }) {
  return (
    <p class={`lt-frag ${p.big ? 'big' : ''}`} data-testid="lt-frag" aria-label={p.text || 'vazio'}>
      <For each={p.text.split('')} fallback={<span class="blank" />}>{(c) => <span>{c}</span>}</For>
      <span class="lt-cursor" aria-hidden="true">?</span>
    </p>
  )
}

/** Juiz automático no celular do anfitrião: fecha palavra e confere desafio. */
function useJudge(p: P) {
  const [check, setCheck] = createSignal('')
  let t: number | undefined
  onCleanup(() => clearTimeout(t))
  createEffect(() => `${view(p).phase}:${view(p).frag}:${view(p).word ?? ''}:${p.room.control}`, () => { void run() })
  async function run() {
    clearTimeout(t)
    setCheck('')
    const v = view(p)
    if (!p.room.control) return
    if (v.phase === 'play' && v.frag.length >= v.min && v.lastBy) {
      const frag = v.frag
      if ((await knownWords()).has(frag) && view(p).frag === frag && view(p).phase === 'play') p.link.act('complete', frag)
      return
    }
    if (v.phase === 'judge' && v.word) {
      const word = v.word
      setCheck('Conferindo no dicionário…')
      const ok = await isWord(word)
      if (view(p).phase !== 'judge' || view(p).word !== word) return
      if (ok === true) { p.link.act('judge', { ok: true, word }); return }
      if (ok === null) { setCheck('Não deu para conferir (sem internet?). Decida você.'); return }
      setCheck(`“${word}” não está no dicionário. Em 8 s conta como blefe, a menos que você decida.`)
      t = window.setTimeout(() => { if (view(p).phase === 'judge' && view(p).word === word) p.link.act('judge', { ok: false, word }) }, 8000)
    }
  }
  return check
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => p.room.you ?? ''
  const mine = () => v().phase === 'play' && v().turn === me()
  const check = useJudge(p)
  let box: HTMLInputElement | undefined
  const word = (e: Event) => { e.preventDefault(); if (box?.value.trim()) p.link.act('word', box.value) }
  const judge = (ok: boolean) => p.link.act('judge', { ok, word: v().word })
  return (
    <div class="lt">
      <Frag text={v().frag} />
      <Show when={v().phase === 'play'}>
        <Show when={mine()} fallback={<p class="g-big muted">Vez de {nameOf(p, v().turn)}</p>}>
          <p class="hint" style={{ margin: 0 }}>Sua vez: escolha uma letra (sem fechar palavra!)</p>
          <div class="fc-keys" role="group" aria-label="Letras">
            <For each={ABC}>{(l) => <button class="fc-key" data-testid={`key-${l}`} onClick={() => p.link.act('letter', l)}>{l}</button>}</For>
          </div>
          <div class="g-two">
            <Show when={v().lastBy && v().lastBy !== me()}>
              <button onClick={() => p.link.act('challenge')}>🤨 {nameOf(p, v().lastBy)}, tem palavra em mente?</button>
            </Show>
            <button class="g-skip" onClick={() => p.link.act('giveup')}>Não consigo continuar</button>
          </div>
        </Show>
        <Show when={p.room.control && v().frag.length >= v().min && v().lastBy}>
          <button class="g-skip" onClick={() => p.link.act('complete', v().frag)}>“{v().frag}” já é palavra ({nameOf(p, v().lastBy)} perde)</button>
        </Show>
      </Show>
      <Show when={v().phase === 'challenge'}>
        <Show when={v().who === me()} fallback={<p class="g-big muted">{nameOf(p, v().by)} desafiou {nameOf(p, v().who)}: qual é a palavra?</p>}>
          <p class="hint" style={{ margin: 0 }}>{nameOf(p, v().by)} acha que você está blefando. Qual palavra você tinha em mente?</p>
          <form class="g-write" onSubmit={word}>
            <input ref={box} maxlength={30} aria-label="Sua palavra" placeholder={`Começa com ${v().frag}`} autocomplete="off" autocapitalize="off" autofocus />
            <button class="primary" type="submit">Mostrar</button>
          </form>
        </Show>
      </Show>
      <Show when={v().phase === 'judge'}>
        <p class="g-big">{nameOf(p, v().who)} tinha em mente: <b>{v().word}</b></p>
        <Show when={p.room.control}>
          <Show when={check()}><p class="hint" style={{ margin: 0 }}>{check()}</p></Show>
          <div class="g-two">
            <button class="primary" onClick={() => judge(true)}>Vale ({nameOf(p, v().by)} perde)</button>
            <button onClick={() => judge(false)}>Não vale ({nameOf(p, v().who)} perde)</button>
          </div>
        </Show>
      </Show>
      <Show when={v().phase === 'lost'}>
        <p class="g-big">{v().loser === me() ? 'Você' : nameOf(p, v().loser)} perdeu uma vida: {v().reason}</p>
      </Show>
      <Lives {...p} />
    </div>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  createEffect(() => v().frag.length, (n, prev) => { if (prev !== undefined && n > prev) sfx('pop') })
  createEffect(() => v().phase, (ph, prev) => { if (prev && ph === 'lost') sfx('wrong'); if (prev && ph === 'challenge') sfx('stamp') })
  const title = () => ({ play: 'Uma Letra Por Vez', challenge: 'DESAFIO!', judge: `Palavra: ${v().word ?? ''}`, lost: `Perdeu: ${v().reason ?? ''}` })[v().phase]
  return (
    <>
      <Show when={v().phase === 'lost'} fallback={<Spot room={p.room} id={v().phase === 'play' ? v().turn : v().who} caption={v().phase === 'play' ? 'escolhendo a letra' : 'foi desafiado'} />}>
        <Spot room={p.room} id={v().loser} stamp="-❤️" burnt />
      </Show>
      <div class="tv-center lt tv-lt">
        <Tarja emoji="🔡" text={title()} testid="tv-lt-title" />
        <Frag big text={v().phase === 'judge' && v().word ? v().word!.toUpperCase() : v().frag} />
        <p class="tv-worth">Quem fechar palavra de {v().min}+ letras perde uma vida</p>
        <Lives {...p} />
        <Show when={v().history?.length}>
          <ul class="bb-words"><For each={v().history}>{(w) => <li><b>{w}</b></li>}</For></ul>
        </Show>
      </div>
    </>
  )
}

export const letra: GameUI = { Phone, Tv, Options }
