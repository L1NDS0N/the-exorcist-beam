import { For, Show, createEffect, createSignal } from 'solid-js'
import type { JSX } from '@solidjs/web'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { cellQuad, cells, fits, occupied, pts, randomFleet, rotate, sectorPoint, type BoardView, type NavalView, type Ship } from '../lib/naval'
import { Icon } from '../components/Icon'
import type { GameUI } from '.'
import { Spot, useAnswered } from '../components/games/Telao'

type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as NavalView
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const fleetKey = (l: Ship[]) => l.map((s) => `${s.x},${s.y},${s.len},${s.v ? 1 : 0}`).join(';')
const res = { agua: 'Água', fogo: 'Fogo!', afundou: 'Afundou!' }

/** Botão de ação assíncrona: desabilita e gira até o projetor responder. */
export function Busy(p: { busy: boolean; disabled?: boolean; tip: string; class?: string; onClick: () => void; children: JSX.Element }) {
  return (
    <button class={`nv-btn ${p.class ?? ''}`} data-tip={p.tip} disabled={p.busy || p.disabled} aria-busy={String(p.busy) as 'true' | 'false'} onClick={() => p.onClick()}>
      <Show when={p.busy}><span class="nv-spin"><Icon name="loader" /></span></Show>{p.children}
    </button>
  )
}

/** busy() vira false quando done() muda ou depois de 5 s (erro chega como aviso). */
export function useBusy(done: () => unknown) {
  const [busy, setBusy] = createSignal(false)
  let t: number | undefined
  createEffect(done, () => { setBusy(false); clearTimeout(t) })
  return { busy, start: () => { setBusy(true); clearTimeout(t); t = window.setTimeout(() => setBusy(false), 5000) } }
}

// ---- grade retangular (celular e duelo no telão) ----

type GridProps = {
  w: number
  h: number
  /** Letra por casa; "s" = navio meu ainda inteiro. */
  grid: string
  label: string
  testid?: string
  aim?: { x: number; y: number }
  hot?: { x: number; y: number }[]
  ghost?: { cells: [number, number][]; ok: boolean }
  onCell?: (x: number, y: number) => void
  onDown?: (x: number, y: number, e: PointerEvent) => void
  onMove?: (x: number, y: number) => void
  onUp?: (x: number, y: number) => void
}

export function Grid(p: GridProps) {
  let svg!: SVGSVGElement
  const at = (e: PointerEvent): [number, number] => {
    const r = svg.getBoundingClientRect()
    return [Math.floor(((e.clientX - r.left) / r.width) * p.w), Math.floor(((e.clientY - r.top) / r.height) * p.h)]
  }
  const all = () => Array.from({ length: p.w * p.h }, (_, i) => i)
  return (
    <svg ref={svg} class={`nv-grid ${p.onCell || p.onDown ? 'live' : ''}`} viewBox={`0 0 ${p.w} ${p.h}`} role="grid" aria-label={p.label} data-testid={p.testid}
      onPointerDown={(e) => { if (p.onDown) { svg.setPointerCapture(e.pointerId); p.onDown(...at(e), e) } }}
      onPointerMove={(e) => p.onMove?.(...at(e))}
      onPointerUp={(e) => p.onUp?.(...at(e))}>
      <For each={all()}>{(i) => {
        const x = i % p.w, y = Math.floor(i / p.w)
        return (
          <rect x={x + 0.05} y={y + 0.05} width={0.9} height={0.9} rx={0.12} class={`nv-c nv-${p.grid[i] === '#' ? 'sunk' : p.grid[i] === '.' ? 'sea' : p.grid[i]}`}
            data-cell={`${x},${y}`} role="gridcell" aria-label={`${String.fromCharCode(65 + y)}${x + 1}`}
            onClick={() => { if (p.onCell && p.grid[i] === '.') p.onCell(x, y) }} />
        )
      }}</For>
      <For each={p.hot ?? []}>{(c) => <rect x={c.x + 0.05} y={c.y + 0.05} width={0.9} height={0.9} rx={0.12} class="nv-hot" />}</For>
      <Show when={p.aim}>{(a) => <circle cx={a().x + 0.5} cy={a().y + 0.5} r={0.32} class="nv-aim" />}</Show>
      <Show when={p.ghost}>{(g) => <For each={g().cells}>{(c) => <rect x={c[0] + 0.1} y={c[1] + 0.1} width={0.8} height={0.8} rx={0.12} class={`nv-ghost ${g().ok ? '' : 'bad'}`} />}</For>}</Show>
    </svg>
  )
}

/** Minha grade: navios inteiros aparecem só aqui. */
const withShips = (b: BoardView, mine: Ship[], w: number) => {
  const g = b.grid.split('')
  for (const s of mine) for (const [x, y] of cells(s)) if (g[y * w + x] === '.') g[y * w + x] = 's'
  return g.join('')
}

// ---- mapa poligonal (todos contra todos) ----

function Polygon(p: P & { pick?: (id: string) => void; target?: string; big?: boolean }) {
  const v = () => view(p)
  return (
    <svg class={`nv-poly ${p.big ? 'big' : ''}`} viewBox="-1.25 -1.25 2.5 2.5" role="img" aria-label="Mapa de todos contra todos" data-testid="nv-poly">
      <For each={v().boards}>{(b) => (
        <Show when={b.corners}>{(c) => (
          <g class={`nv-sector ${b.out ? 'out' : ''} ${b.id === p.target ? 'sel' : ''} ${b.id === p.room.you ? 'me' : ''}`} onClick={() => p.pick?.(b.id)} data-sector={b.id}>
            <polygon points={pts(c())} class="nv-edge" />
            <For each={Array.from({ length: v().w * v().h }, (_, i) => i)}>{(i) => (
              <polygon points={pts(cellQuad(c(), v().w, v().h, i % v().w, Math.floor(i / v().w)))}
                class={`nv-c nv-${b.grid[i] === '#' ? 'sunk' : b.grid[i] === '.' ? 'sea' : b.grid[i]}`} />
            )}</For>
            {(() => { const at = sectorPoint(c(), 0.5, -0.16); return <text x={at[0]} y={at[1]} class="nv-name">{nameOf(p, b.id)}{b.out ? ' ☠' : ` · ${b.afloat}`}</text> })()}
          </g>
        )}</Show>
      )}</For>
    </svg>
  )
}

// ---- opções ----

const SAVED = 'hy300.naval'
const defaults = { mode: 'duelo', size: 'medio', seconds: 30 }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const go = () => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }
  return (
    <div class="g-options">
      <div class="seg" role="group" aria-label="Modo">
        <button aria-pressed={String(o().mode === 'duelo') as 'true' | 'false'} data-tip="Dois jogadores, tiros alternados" onClick={() => setO({ ...o(), mode: 'duelo' })}>Duelo 1x1</button>
        <button aria-pressed={String(o().mode === 'todos') as 'true' | 'false'} data-tip="De 3 a 8 jogadores num mapa em polígono" onClick={() => setO({ ...o(), mode: 'todos' })}>Todos contra todos</button>
      </div>
      <div class="g-two">
        <Show when={o().mode === 'duelo'}>
          <label class="field">Tamanho
            <select value={saved.size} onChange={(e) => setO({ ...o(), size: e.currentTarget.value })}>
              <option value="rapido">Rápido (6x6, 3 navios)</option>
              <option value="medio">Médio (8x8, 4 navios)</option>
              <option value="classico">Clássico (10x10, 5 navios)</option>
            </select>
          </label>
        </Show>
        <label class="field">{o().mode === 'duelo' ? 'Tempo por vez' : 'Tempo por rodada'}
          <select value={String(saved.seconds)} onChange={(e) => setO({ ...o(), seconds: Number(e.currentTarget.value) })}>
            <For each={[15, 30, 45, 60]}>{(n) => <option value={String(n)}>{n} s</option>}</For>
          </select>
        </label>
      </div>
      <p class="hint" style={{ margin: 0 }}>{o().mode === 'duelo' ? 'Os dois primeiros da sala jogam; os outros assistem.' : 'Cada um defende um setor do mapa; todos atiram ao mesmo tempo. Último de pé vence.'}</p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

// ---- celular ----

function Place(p: P) {
  const v = () => view(p)
  const me = () => v().boards.find((b) => b.id === p.room.you)!
  const [ships, setShips] = createSignal<Ship[]>(v().mine?.length ? v().mine! : randomFleet(v().fleet, v().w, v().h))
  const [drag, setDrag] = createSignal<{ i: number; dx: number; dy: number; at: [number, number]; moved: boolean } | null>(null)
  const send = useBusy(() => me().ready && fleetKey(v().mine ?? []))
  const ghost = () => {
    const d = drag()
    if (!d || !d.moved) return undefined
    const s = { ...ships()[d.i], x: d.at[0] - d.dx, y: d.at[1] - d.dy }
    return { cells: cells(s), ok: fits(s, v().w, v().h, occupied(ships(), d.i)), s }
  }
  const grid = () => withShips({ ...me(), grid: '.'.repeat(v().w * v().h) }, ships(), v().w)
  const changed = () => fleetKey(ships()) !== fleetKey(v().mine ?? [])
  return (
    <>
      <section class="card">
        <h2><Icon name="ship" /> Posicione sua frota</h2>
        <p class="hint" style={{ margin: 0 }}>Arraste um navio para mover; toque nele para girar. Só você vê este mapa.</p>
        <Grid w={v().w} h={v().h} grid={grid()} label="Sua frota" testid="nv-place" ghost={ghost()}
          onDown={(x, y) => {
            const i = ships().findIndex((s) => cells(s).some((c) => c[0] === x && c[1] === y))
            if (i >= 0) setDrag({ i, dx: x - ships()[i].x, dy: y - ships()[i].y, at: [x, y], moved: false })
          }}
          onMove={(x, y) => { const d = drag(); if (d && (x !== d.at[0] || y !== d.at[1])) setDrag({ ...d, at: [x, y], moved: true }) }}
          onUp={() => {
            const d = drag(), g = ghost()
            setDrag(null)
            if (!d) return
            if (!d.moved) { const r = rotate(ships(), d.i, v().w, v().h); if (r) setShips(ships().map((s, j) => (j === d.i ? r : s))) }
            else if (g?.ok) setShips(ships().map((s, j) => (j === d.i ? g.s : s)))
          }} />
        <div class="nv-row">
          <button class="nv-btn" data-tip="Sortear outra posição para todos os navios" onClick={() => setShips(randomFleet(v().fleet, v().w, v().h))}><Icon name="shuffle" /> Aleatório</button>
          <Busy busy={send.busy()} disabled={me().ready && !changed()} class="primary" tip="Travar a frota e esperar os outros"
            onClick={() => { send.start(); p.link.act('place', ships()) }}><Icon name="check" /> {me().ready && !changed() ? 'Pronto!' : 'Estou pronto'}</Busy>
        </div>
      </section>
      <Waiting {...p} />
    </>
  )
}

function Waiting(p: P) {
  return (
    <ul class="nv-ready" aria-label="Quem já posicionou">
      <For each={view(p).boards}>{(b) => <li class={b.ready ? 'ok' : ''}><Show when={b.ready} fallback="…"><Icon name="check" /></Show> {nameOf(p, b.id)}</li>}</For>
    </ul>
  )
}

function LastShots(p: P) {
  return (
    <ul class="nv-last" data-testid="nv-last" aria-live="polite">
      <For each={view(p).last ?? []}>{(s) => <li class={`nv-r-${s.res}`}><b>{nameOf(p, s.by)}</b> → {nameOf(p, s.t)} {String.fromCharCode(65 + s.y)}{s.x + 1}: <b>{res[s.res]}</b></li>}</For>
    </ul>
  )
}

function Battle(p: P) {
  const v = () => view(p)
  const me = () => v().boards.find((b) => b.id === p.room.you)
  const foes = () => v().boards.filter((b) => b.id !== p.room.you && !b.out)
  const [pick, setPick] = createSignal('')
  const target = () => foes().find((b) => b.id === pick()) ?? foes()[0]
  const mine = () => (me() ? withShips(me()!, v().mine ?? [], v().w) : '')
  const shot = useBusy(() => `${v().round}:${v().aim?.x}:${v().aim?.y}`)
  const duel = () => v().mode === 'duelo'
  const canShoot = () => !!me() && !me()!.out && (duel() ? v().turn === p.room.you : !v().aim)
  const fire = (x: number, y: number) => { if (!canShoot() || shot.busy()) return; shot.start(); p.link.act('shoot', { t: target()!.id, x, y }) }
  const hot = (id: string) => (v().last ?? []).filter((s) => s.t === id)
  return (
    <>
      <p class="nv-status" data-testid="nv-status">
        <Show when={me()} fallback="Você está assistindo">
          <Show when={!me()!.out} fallback="Sua frota afundou. Agora é torcer!">
            {duel() ? (v().turn === p.room.you ? 'Sua vez: atire!' : `Vez de ${nameOf(p, v().turn)}`) : v().aim ? 'Mira travada. Esperando os outros…' : `Rodada ${v().round}: escolha o alvo`}
          </Show>
        </Show>
      </p>
      <LastShots {...p} />
      <Show when={!duel()}>
        <Polygon {...p} target={target()?.id} pick={(id) => { if (foes().some((b) => b.id === id)) setPick(id) }} />
        <Show when={foes().length > 1}>
          <div class="seg nv-targets" role="group" aria-label="Alvo" style={{ 'grid-template-columns': `repeat(${foes().length}, 1fr)` }}>
            <For each={foes()}>{(b) => <button aria-pressed={String(b.id === target()?.id) as 'true' | 'false'} data-tip={`Mirar na frota de ${nameOf(p, b.id)}`} onClick={() => setPick(b.id)}>{nameOf(p, b.id)}</button>}</For>
          </div>
        </Show>
      </Show>
      <Show when={target()}>{(t) => (
        <section class="card">
          <h2><Icon name="target" /> Mar de {nameOf(p, t().id)} <small class="muted">· {t().afloat} navio(s)</small><Show when={shot.busy()}><span class="nv-spin"><Icon name="loader" /></span></Show></h2>
          <Grid w={v().w} h={v().h} grid={t().grid} label={`Mar de ${nameOf(p, t().id)}`} testid="nv-target" hot={hot(t().id)}
            aim={v().aim?.t === t().id ? v().aim : undefined} onCell={canShoot() ? fire : undefined} />
        </section>
      )}</Show>
      <Show when={me()}>
        <section class="card nv-mine">
          <h2><Icon name="ship" /> Sua frota <small class="muted">· {me()!.afloat} de pé</small></h2>
          <Grid w={v().w} h={v().h} grid={mine()} label="Sua frota" testid="nv-mine" hot={hot(me()!.id)} />
        </section>
      </Show>
    </>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const playing = () => v().boards.some((b) => b.id === p.room.you)
  return (
    <div class="nv">
      <Show when={v()} fallback={<div class="nv-skel" aria-busy="true" />}>
        <Show when={v().phase === 'place' && playing()} fallback={
          <Show when={v().phase === 'battle'} fallback={<><p class="nv-status">Esperando a frota de todos</p><Waiting {...p} /></>}><Battle {...p} /></Show>
        }><Place {...p} /></Show>
      </Show>
    </div>
  )
}

// ---- telão ----

function Tv(p: P) {
  const v = () => view(p)
  const hit = () => [...(v().last ?? [])].reverse().find((s) => s.res !== 'agua')
  useAnswered(() => v().mode === 'duelo' ? undefined : v().boards.filter((b) => b.aimed).map((b) => b.id))
  return (
    <div class="nv nv-tv">
      <Show when={v().phase === 'battle' && hit()}>{(s) => <Spot room={p.room} id={s().by} stamp={s().res === 'afundou' ? 'AFUNDOU!' : 'KABUM!'} caption={`acertou ${nameOf(p, s().t)}`} />}</Show>
      <Show when={v().phase === 'battle'} fallback={<div class="tv-center"><h1>Posicionem suas frotas!</h1><Waiting {...p} /></div>}>
        <p class="nv-status">{v().mode === 'duelo' ? `Vez de ${nameOf(p, v().turn)}` : `Rodada ${v().round} · miraram: ${v().boards.filter((b) => b.aimed).length} de ${v().boards.filter((b) => !b.out).length}`}</p>
        <Show when={v().mode === 'duelo'} fallback={<Polygon {...p} big />}>
          <div class="nv-duel">
            <For each={v().boards}>{(b) => (
              <figure class={b.id === v().turn ? 'turn' : ''}>
                <figcaption>Mar de <b>{nameOf(p, b.id)}</b> · {b.afloat} navio(s)</figcaption>
                <Grid w={v().w} h={v().h} grid={b.grid} label={`Mar de ${nameOf(p, b.id)}`} testid="nv-tv-grid" hot={(v().last ?? []).filter((s) => s.t === b.id)} />
              </figure>
            )}</For>
          </div>
        </Show>
        <LastShots {...p} />
      </Show>
    </div>
  )
}

export const naval: GameUI = { Phone, Tv, Options }
