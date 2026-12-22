import { For, Show, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { cells, type Ship } from '../lib/naval'
import type { GameUI } from '.'
import { Spot, Tarja, useAnswered } from '../components/games/Telao'
import { Grid, useBusy } from './Naval'

type Shot = { by: string; t?: string; x: number; y: number; res: 'agua' | 'fogo' | 'afundou' }
type Fleet = { id: string; afloat: number; out?: boolean; by?: string; aimed?: boolean; ready?: boolean }
type View = {
  phase: 'place' | 'battle' | 'end'
  n: number
  ring: number
  grid: string
  round: number
  next: number
  fleets: Fleet[]
  last?: Shot[]
  storm?: string[]
  winner?: string[]
  mine?: Ship[]
  aim?: [number, number]
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const res = { agua: 'Água', fogo: 'Fogo!', afundou: 'Afundou!' }
/** "~" (tempestade) vira "z" para caber num nome de classe. */
const tidyGrid = (g: string) => g.replaceAll('~', 'z')
const withMine = (v: View) => {
  const g = tidyGrid(v.grid).split('')
  for (const s of v.mine ?? []) for (const [x, y] of cells(s)) if (g[y * v.n + x] === '.') g[y * v.n + x] = 's'
  return g.join('')
}

function Fleets(p: P) {
  return (
    <ul class="ry-fleets" data-testid="ry-fleets">
      <For each={view(p).fleets}>{(f) => (
        <li class={`${f.out ? 'out' : ''} ${f.aimed || f.ready ? 'done' : ''}`}>
          {nameOf(p, f.id)} {f.out ? `☠${f.by ? ` por ${nameOf(p, f.by)}` : ' na tempestade'}` : '🚢'.repeat(f.afloat)}
        </li>
      )}</For>
    </ul>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => v().fleets.find((f) => f.id === p.room.you)
  const shuffle = useBusy(() => JSON.stringify(v().mine))
  const shoot = useBusy(() => `${v().round}:${v().aim}`)
  return (
    <div class="nv">
      <Show when={me()} fallback={<p class="nv-status">Você está assistindo. Olhe o telão!</p>}>
        <Show when={v().phase === 'place'}>
          <p class="nv-status">Sua frota (só você vê). Gostou?</p>
          <Grid w={v().n} h={v().n} grid={withMine(v())} label="Minha frota" testid="ry-mine" />
          <div class="g-two">
            <button disabled={shuffle.busy() || me()!.ready} aria-busy={shuffle.busy() ? 'true' : 'false'} onClick={() => { shuffle.start(); p.link.act('shuffle') }}>Sortear de novo</button>
            <button class="primary" disabled={me()!.ready} onClick={() => p.link.act('ready')}>{me()!.ready ? 'Pronto! Esperando…' : 'Pronto'}</button>
          </div>
        </Show>
        <Show when={v().phase === 'battle'}>
          <p class="nv-status">
            {me()!.out ? '☠ Sua frota afundou. Assista ao fim!' : v().aim ? 'Mira travada. Esperando os outros…' : `Rodada ${v().round}: toque onde atirar`}
          </p>
          <Grid w={v().n} h={v().n} grid={withMine(v())} label="Mar de todos" testid="ry-sea"
            aim={v().aim ? { x: v().aim![0], y: v().aim![1] } : undefined}
            hot={(v().last ?? []).filter((s) => s.res !== 'agua')}
            onCell={me()!.out || shoot.busy() ? undefined : (x, y) => { shoot.start(); p.link.act('shoot', { x, y }) }} />
          <p class="hint" style={{ 'text-align': 'center' }}>🌪️ Tempestade fecha na rodada {v().next}</p>
        </Show>
      </Show>
      <Fleets {...p} />
    </div>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  const sunk = () => [...(v().last ?? [])].reverse().find((s) => s.res === 'afundou') ?? [...(v().last ?? [])].reverse().find((s) => s.res === 'fogo')
  useAnswered(() => (v().phase === 'battle' ? v().fleets.filter((f) => f.aimed).map((f) => f.id) : v().fleets.filter((f) => f.ready).map((f) => f.id)))
  return (
    <div class="nv nv-tv ry-tv">
      <Show when={v().phase !== 'place'} fallback={<div class="tv-center"><Tarja emoji="🌊" text="Conferindo as frotas…" /><Fleets {...p} /></div>}>
        <Show when={v().storm?.length} fallback={<Show when={sunk()}>{(s) => <Spot room={p.room} id={s().by} stamp={s().res === 'afundou' ? 'AFUNDOU!' : 'FOGO!'} caption={`acertou ${nameOf(p, s().t)}`} />}</Show>}>
          <Spot room={p.room} id={v().storm![0]} stamp="TEMPESTADE!" burnt />
        </Show>
        <p class="nv-status">Rodada {v().round} · {v().fleets.filter((f) => !f.out).length} de pé · 🌪️ fecha na rodada {v().next}</p>
        <Grid w={v().n} h={v().n} grid={tidyGrid(v().grid)} label="Mar de todos" testid="ry-tv-sea" hot={(v().last ?? []).filter((s) => s.res !== 'agua')} />
        <ul class="bb-words">
          <For each={v().last ?? []}>{(s) => <li>{nameOf(p, s.by)}: <b>{String.fromCharCode(65 + s.y)}{s.x + 1}</b> {res[s.res]}{s.t ? ` (${nameOf(p, s.t)})` : ''}</li>}</For>
        </ul>
        <Fleets {...p} />
      </Show>
    </div>
  )
}

export const royale: GameUI = { Phone, Tv }
