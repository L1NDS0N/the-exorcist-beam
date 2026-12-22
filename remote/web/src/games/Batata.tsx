import { For, Show, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { Spot } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { batataCategories, batataDecks, isKnown } from '../lib/wordcheck'

type Answer = { who: string; word: string; known: boolean; no?: boolean }
type View = {
  phase: 'fuse' | 'boom'
  category: string
  deck?: string
  letter: string
  turn: string
  lives: Record<string, number>
  max: number
  round?: Answer[]
  boomed?: string
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const hearts = (n: number, max: number) => '❤️'.repeat(Math.max(0, n)) + '🖤'.repeat(Math.max(0, max - n))

const SAVED = 'hy300.batata'
const defaults = { lives: 2, fuse: 'normal', cats: ['animais', 'frutas', 'comida', 'casa', 'profissoes', 'lugares', 'paises'] as string[] }
const fuses: Record<string, [number, number, string]> = { curto: [8, 20, 'Curto (8 a 20 s)'], normal: [15, 40, 'Normal (15 a 40 s)'], longo: [25, 60, 'Longo (25 a 60 s)'] }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const toggle = (id: string, on: boolean) => setO((x) => ({ ...x, cats: on ? [...x.cats, id] : x.cats.filter((c) => c !== id) }))
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const [min, max] = fuses[o().fuse] ?? fuses.normal
    // Sem rede: o projetor usa categorias genéricas, sem conferência pela lista.
    p.start({ lives: o().lives, min, max, categories: await batataCategories(o().cats) })
  }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Pavio (secreto)
          <select value={saved.fuse} onChange={(e) => setO((x) => ({ ...x, fuse: e.currentTarget.value }))}>
            <For each={Object.entries(fuses)}>{([id, f]) => <option value={id}>{f[2]}</option>}</For>
          </select>
        </label>
        <label class="field">Vidas
          <select value={String(saved.lives)} onChange={(e) => setO((x) => ({ ...x, lives: Number(e.currentTarget.value) }))}>
            <For each={[1, 2, 3]}>{(n) => <option value={String(n)}>{n === 1 ? '1 vida' : `${n} vidas`}</option>}</For>
          </select>
        </label>
      </div>
      <fieldset class="field g-cats"><legend>Categorias</legend>
        <For each={batataDecks}>{([id, title]) => (
          <label><input type="checkbox" checked={saved.cats.includes(id)} onChange={(e) => toggle(id, e.currentTarget.checked)} /> {title}</label>
        )}</For>
      </fieldset>
      <p class="hint" style={{ margin: 0 }}>O telão sorteia categoria e letra ("Fruta com M"). Quem está com a batata responde no celular para passar adiante; ninguém sabe quando ela estoura. Resposta fora da lista passa com "?" e o anfitrião pode anular. Sem celular? O anfitrião toca em "Respondeu" pela pessoa da vez.</p>
      <AsyncButton class="primary" run={go} disabled={!o().cats.length}>Começar</AsyncButton>
    </div>
  )
}

function Lives(p: P) {
  return (
    <ul class="bb-lives">
      <For each={p.room.players}>{(x) => (
        <li class={`${view(p).turn === x.id ? 'turn' : ''} ${(view(p).lives[x.id] ?? 0) <= 0 ? 'out' : ''}`}>
          <span>{x.name}</span> <span aria-label={`${view(p).lives[x.id] ?? 0} vidas`}>{hearts(view(p).lives[x.id] ?? 0, view(p).max)}</span>
        </li>
      )}</For>
    </ul>
  )
}

function Answers(p: P) {
  return (
    <ul class="bb-words">
      <For each={view(p).round ?? []}>{(a) => <li class={a.no ? 'no' : ''}>{nameOf(p, a.who)}: <b>{a.word}</b> {a.no ? '✖' : a.known ? '✔' : '?'}</li>}</For>
    </ul>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const mine = () => v().turn === p.room.you && v().phase === 'fuse'
  const proxy = () => !mine() && p.room.control && v().phase === 'fuse'
  let box: HTMLInputElement | undefined
  createEffect(() => `${v().turn}:${v().letter}:${v().round?.length ?? 0}`, () => { if (box) { box.value = ''; if (mine()) box.focus() } })
  const send = async (e: Event) => {
    e.preventDefault()
    const word = box?.value.trim()
    if (!word) return
    p.link.act('answer', { word, known: v().deck ? await isKnown(word, [v().deck!]) : false })
  }
  const last = () => v().round?.[v().round!.length - 1]
  return (
    <>
      <section class={`card bb-card ${mine() ? 'mine' : ''}`}>
        <span class="hint">{v().phase === 'boom' ? `💥 Estourou com ${nameOf(p, v().boomed)}!` : mine() ? '🥔 A batata está com você!' : `🥔 Com ${nameOf(p, v().turn)}`}</span>
        <strong class="g-word">{v().category}</strong>
        <strong class="g-letter">{v().letter}</strong>
        <Show when={mine() || proxy()}>
          <form class="g-write" onSubmit={send}>
            <input ref={box} aria-label="Resposta" placeholder={proxy() ? `Resposta de ${nameOf(p, v().turn)}` : `${v().category} com ${v().letter}`} autocomplete="off" enterkeyhint="send" />
            <button class="primary" type="submit">Passar a batata</button>
          </form>
        </Show>
        <Show when={proxy()}><button class="g-skip" onClick={() => p.link.act('said')}>{nameOf(p, v().turn)} respondeu em voz alta</button></Show>
      </section>
      <Lives {...p} />
      <Answers {...p} />
      <Show when={p.room.control && v().phase === 'fuse' && last() && !last()!.no}>
        <button class="g-skip" onClick={() => p.link.act('veto')}>Não vale “{last()!.word}”</button>
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  createEffect(() => v().phase, (ph, prev) => { if (ph === 'boom' && prev) sfx('boom') })
  createEffect(() => v().round?.length ?? 0, (n, prev) => { if (prev !== undefined && n > prev) sfx('pop') })
  return (
    <div class="tv-center bb-tv">
      <Show when={v().phase === 'boom'} fallback={<Spot room={p.room} id={v().turn} caption="está com a batata!" />}>
        <Spot room={p.room} id={v().boomed} stamp="ESTOUROU!" burnt />
      </Show>
      <div class={`bb-bomb ${v().phase}`} aria-hidden="true">{v().phase === 'boom' ? '💥' : '🥔'}</div>
      <p class="tv-theme">{v().category} com</p>
      <strong class="tv-word bb-syl">{v().letter}</strong>
      <Lives {...p} />
      <Answers {...p} />
    </div>
  )
}

export const batata: GameUI = { Phone, Tv, Options }
