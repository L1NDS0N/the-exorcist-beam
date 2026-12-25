import { For, Match, Show, Switch } from 'solid-js'
import { nameOf, names, type RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot } from '../components/games/Telao'
import { withDeck } from '../lib/decks'
import { useLeft } from './Mimica'

/** Sem `word`: ainda secreta para quem está vendo. */
type Trap = { word?: string; by?: string; fell?: boolean }
type View = {
  phase: 'arm' | 'talk' | 'end'
  giver: string
  trappers: string[]
  ready: string[]
  theme: string
  /** Quem explica e quem arma; no fim, todos. */
  word?: string
  traps: Trap[]
  perHead: number
  swaps: number
  winner?: string
  lap: number
  laps: number
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const armers = (p: P) => names(view(p).trappers.map((id) => nameOf(p, id)))
const guessers = (p: P) => p.room.players.filter((x) => x.id !== view(p).giver && !x.ai && !view(p).trappers.includes(x.id))

function Traps(p: P) {
  return (
    <ul class="mm-words" aria-label="Armadilhas" data-testid="traps">
      <For each={view(p).traps} keyed={false}>{(t) => (
        <li class={t().fell ? 'fell' : ''}>{t().fell ? '💥' : '🔒'} {t().word ?? '???'}<Show when={t().word && t().by}> <small>{nameOf(p, t().by)}</small></Show></li>
      )}</For>
    </ul>
  )
}

function Arm(p: P) {
  const v = () => view(p)
  const mine = () => v().traps.filter((t) => t.by === p.room.you).length
  let box!: HTMLInputElement
  const add = (e: Event) => {
    e.preventDefault()
    const w = box.value.trim()
    if (w) p.link.act('trap', w)
    box.value = ''
  }
  return (
    <section class="card mm-card">
      <span class="hint">O que {nameOf(p, v().giver)} vai dizer para explicar?</span>
      <strong class="g-word mm-word" data-testid="word">{v().word}</strong>
      <Traps {...p} />
      <Show when={mine() < v().perHead && !v().ready.includes(p.room.you ?? '')} fallback={<p class="muted">Armadilhas prontas. Esperando os outros…</p>}>
        <form class="link-row" onSubmit={add}>
          <input ref={box} aria-label="Palavra proibida" placeholder="Uma palavra" maxlength={24} autocomplete="off" autofocus />
          <button class="primary" type="submit">Armar</button>
        </form>
        <Show when={mine()} fallback={<span class="hint">{v().perHead === 1 ? 'Você tem 1 armadilha.' : `Você tem ${v().perHead} armadilhas.`}</span>}>
          <button class="g-skip" onClick={() => p.link.act('ready')}>Pronto, chega de armadilha</button>
        </Show>
      </Show>
    </section>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const giver = () => v().giver === p.room.you
  const arms = () => v().trappers.includes(p.room.you ?? '')
  const left = useLeft(p)
  /** Quem explica diz quem acertou; o anfitrião também pode, por exemplo se o celular dele travar. */
  const Hit = () => (
    <>
      <p class="muted">Quem acertou?</p>
      <div class="mm-who"><For each={guessers(p)}>{(x) => <button class="primary" onClick={() => p.link.act('hit', x.id)}>{x.name}</button>}</For></div>
    </>
  )
  return (
    <>
      <Switch>
        <Match when={v().phase === 'end'}>
          <div class="g-big">
            <p>{v().winner ? <><b>{nameOf(p, v().winner)}</b> acertou!</> : 'Ninguém acertou. Era…'}</p>
            <strong class="g-word">{v().word}</strong>
            <Traps {...p} />
            <Show when={v().gained?.[p.room.you ?? '']}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
          </div>
        </Match>
        <Match when={v().phase === 'arm' && arms()}><Arm {...p} /></Match>
        <Match when={v().phase === 'arm' && giver()}>
          <section class="card mm-card">
            <span class="hint">{v().theme} · você vai explicar</span>
            <strong class="g-word mm-word" data-testid="word">{v().word}</strong>
            <p class="muted">{v().trappers.length ? `Quem arma as proibidas: ${armers(p)}. Pense em um jeito diferente de explicar!` : 'Prepare-se…'}</p>
            <Show when={v().swaps > 0}><button class="g-skip" onClick={() => p.link.act('swap')}>Trocar a palavra ({v().swaps})</button></Show>
          </section>
        </Match>
        <Match when={v().phase === 'arm'}>
          <div class="g-big"><p><b>{nameOf(p, v().giver)}</b> vai explicar uma palavra</p><p class="muted">Você adivinha em voz alta. Não olhe o celular de ninguém!</p><strong class="mm-clock">{left()}</strong></div>
        </Match>
        <Match when={giver()}>
          <section class="card mm-card">
            <span class="hint">Explique em voz alta · {left()} s</span>
            <strong class="g-word mm-word" data-testid="word">{v().word}</strong>
            <Traps {...p} />
          </section>
          <Hit />
        </Match>
        <Match when={arms()}>
          <section class="card mm-card">
            <span class="hint">{v().word} · {left()} s</span>
            <p>Escute. Se {nameOf(p, v().giver)} disser a sua palavra, toque nela!</p>
            <div class="mm-who">
              <For each={v().traps} keyed={false}>{(t, i) => (
                <Show when={t().by === p.room.you || t().fell || p.room.control}>
                  <button class={t().fell ? 'danger' : 'primary'} disabled={t().fell && !p.room.control} onClick={() => p.link.act('fell', i)}>{t().fell ? '💥' : '🔒'} {t().word}</button>
                </Show>
              )}</For>
            </div>
            <Show when={p.room.control}><span class="hint">Anfitrião: tocar de novo desfaz.</span></Show>
          </section>
        </Match>
        <Match when={true}>
          <div class="g-big"><p>Adivinhe em voz alta!</p><strong class="mm-clock">{left()}</strong><p class="muted">{v().theme}</p><Traps {...p} /></div>
        </Match>
      </Switch>
      <Show when={p.room.control && v().phase !== 'end'}>
        <Show when={v().phase === 'talk' && !giver()}><Hit /></Show>
        <button class="g-skip" onClick={() => p.link.act('pass')}>Pular a vez</button>
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  const left = useLeft(p)
  return (
    <>
      <Show when={v().phase !== 'end'}><Spot room={p.room} id={v().giver} caption={v().phase === 'talk' ? 'está explicando' : 'vai explicar'} /></Show>
      <div class="tv-ms-head">
        <p><b>{nameOf(p, v().giver)}</b></p>
        <p class="muted">Volta {v().lap} de {v().laps}</p>
      </div>
      <div class="tv-center">
        <Switch>
          <Match when={v().phase === 'arm'}>
            <p>{v().trappers.length ? `Quem arma as proibidas: ${armers(p)}` : 'Preparar…'}</p>
            <strong class="mm-big">{left()}</strong>
            <Traps {...p} />
          </Match>
          <Match when={v().phase === 'talk'}>
            <p class="tv-theme">{v().theme}</p>
            <strong class={`mm-big ${left() <= 10 ? 'hurry' : ''}`}>{left()}</strong>
            <Traps {...p} />
          </Match>
          <Match when={v().phase === 'end'}>
            <p>{v().winner ? `${nameOf(p, v().winner)} acertou!` : 'Ninguém acertou. Era…'}</p>
            <strong class="tv-word cs-word" data-testid="tv-word">{v().word}</strong>
            <Traps {...p} />
          </Match>
        </Switch>
      </div>
    </>
  )
}

/** Monte do repertório estático; sem rede, o agente usa o embutido. */
const prepare = (o: Record<string, unknown>) => withDeck('megasenha', o)

export const proibida: GameUI = { Phone, Tv, prepare }
