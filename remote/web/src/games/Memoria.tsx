import { For, Show, createSignal, onSettled } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Face, Spot } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { builtinThemes, memPick, memThemes } from '../lib/imagesets'

type Card = { img?: string; label?: string; owner?: string; up?: boolean }
type View = {
  phase: 'play' | 'peek' | 'done'
  mode: 'turnos' | 'coop'
  cols: number
  rows: number
  theme: string
  credit?: string
  cards: Card[]
  turn?: string
  order: string[]
  moves: number
  pairs: number
  found: number
  streak: number
  won: boolean
  matched: boolean
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
/** Cor de quem achou o par (borda da carta). */
const HUES = [48, 200, 330, 120, 20, 270, 170, 90, 0, 230, 300, 60]
const hue = (p: P, id?: string) => HUES[Math.max(view(p).order.indexOf(id ?? ''), 0) % HUES.length]

const SAVED = 'hy300.memoria'
const GRIDS: [string, string, number][] = [['4x4', '4 × 4 (8 pares)', 8], ['6x4', '6 × 4 (12 pares)', 12], ['6x6', '6 × 6 (18 pares)', 18]]

function Options(p: { start: (o: unknown) => void }) {
  let saved = { grid: '4x4', mode: 'turnos', seconds: 180, theme: builtinThemes[0].id }
  try { saved = { ...saved, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const [themes, setThemes] = createSignal(builtinThemes)
  onSettled(() => { void memThemes().then(setThemes) })
  const [err, setErr] = createSignal('')
  const go = async () => {
    setErr('')
    try {
      const t = themes().find((x) => x.id === o().theme) ?? themes()[0]
      const n = GRIDS.find((g) => g[0] === o().grid)?.[2] ?? 8
      const images = await memPick(t, n)
      if (images.length < n) throw new Error(`O tema "${t.name}" tem só ${images.length} figuras; escolha uma grade menor`)
      localStorage.setItem(SAVED, JSON.stringify(o()))
      p.start({ ...o(), theme: t.name, credit: t.credit, images })
    } catch (e) { setErr(e instanceof Error ? e.message : String(e)) }
  }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Tema
          <select value={o().theme} onChange={(e) => setO((x) => ({ ...x, theme: e.currentTarget.value }))}>
            <For each={themes()}>{(t) => <option value={t.id} selected={t.id === o().theme}>{t.name}</option>}</For>
          </select>
        </label>
        <label class="field">Grade
          <select value={o().grid} onChange={(e) => setO((x) => ({ ...x, grid: e.currentTarget.value }))}>
            <For each={GRIDS}>{([id, label]) => <option value={id}>{label}</option>}</For>
          </select>
        </label>
        <label class="field">Modo
          <select value={o().mode} onChange={(e) => setO((x) => ({ ...x, mode: e.currentTarget.value }))}>
            <option value="turnos">Cada um na sua vez</option>
            <option value="coop">Equipe contra o relógio</option>
          </select>
        </label>
        <Show when={o().mode === 'coop'}>
          <label class="field">Tempo
            <select value={String(o().seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
              <For each={[60, 120, 180, 300, 600]}>{(n) => <option value={String(n)}>{n / 60} min</option>}</For>
            </select>
          </label>
        </Show>
      </div>
      <p class="hint" style={{ margin: 0 }}>
        {o().mode === 'coop'
          ? 'Todos viram cartas juntos e tentam achar todos os pares antes do tempo acabar.'
          : 'Na sua vez, vire duas cartas pelo celular. Achou o par: ponto e joga de novo. Quem está sem celular joga pelo celular do anfitrião, que pode virar as cartas na vez de qualquer um.'}
      </p>
      <Show when={err()}><p class="error" role="alert">{err()}</p></Show>
      <AsyncButton class="primary" run={go} testid="jm-start">Começar</AsyncButton>
    </div>
  )
}

function Board(p: P & { flip?: (i: number) => void; can?: boolean; big?: boolean }) {
  const v = () => view(p)
  return (
    <div class={`jm-fit ${p.big ? 'big' : ''}`}>
    <div class={`jm-board ${p.big ? 'big' : ''}`} style={{ 'grid-template-columns': `repeat(${v().cols}, 1fr)`, '--jm-cols': v().cols, '--jm-rows': v().rows }} data-testid="jm-board">
      <For each={v().cards}>{(c, i) => {
        const shown = () => !!c.img
        const cls = () => `jm-card ${shown() ? 'up' : ''} ${c.owner ? 'done' : ''} ${c.up && v().phase === 'peek' ? 'miss' : ''}`
        const face = () => (
          <span class="jm-inner">
            <span class="jm-back" aria-hidden="true">?</span>
            <span class="jm-face">
              {shown() ? <img src={c.img} alt={c.label ?? ''} loading="lazy" draggable={false} /> : null}
              <Show when={c.owner ? p.room.players.find((x) => x.id === c.owner) : undefined}>
                {(pl) => <span class="jm-who" data-testid={`jm-who-${i()}`}><Face player={pl()} /></span>}
              </Show>
            </span>
          </span>
        )
        return (
          <Show when={p.flip} fallback={<span class={cls()} style={c.owner ? { '--jm-hue': hue(p, c.owner) } : undefined} data-testid={`jm-${i()}`}>{face()}</span>}>
            <button class={cls()} style={c.owner ? { '--jm-hue': hue(p, c.owner) } : undefined} data-testid={`jm-${i()}`}
              disabled={!p.can || shown()} aria-label={shown() ? (c.label || `Carta ${i() + 1}`) : `Virar carta ${i() + 1}`}
              onClick={() => p.flip!(i())}>{face()}</button>
          </Show>
        )
      }}</For>
    </div>
    </div>
  )
}

function Status(p: P) {
  const v = () => view(p)
  const text = () => {
    if (v().mode === 'coop') return `Equipe: ${v().found} de ${v().pairs} pares · ${v().moves} jogadas`
    if (v().phase === 'peek') return 'Não é par…'
    if (v().turn === p.room.you) return v().streak > 0 ? 'Par! Jogue de novo' : 'Sua vez: vire duas cartas'
    return `Vez de ${nameOf(p, v().turn)}${v().streak > 0 ? ' (achou par, joga de novo)' : ''}`
  }
  return <p class="jm-status" data-testid="jm-status">{text()}</p>
}

function Phone(p: P) {
  const v = () => view(p)
  const mine = () => v().mode === 'coop' || v().turn === p.room.you
  const can = () => v().phase === 'play' && (mine() || p.room.control)
  return (
    <div class="jm">
      <p class="muted" style={{ margin: 0 }}>{v().theme} · {v().found} de {v().pairs} pares</p>
      <Status {...p} />
      <Show when={p.room.control && !mine() && v().mode === 'turnos'}>
        <p class="hint" style={{ margin: 0 }}>Você é o anfitrião: pode virar as cartas por {nameOf(p, v().turn)}.</p>
      </Show>
      <Board {...p} flip={(i) => p.link.act('flip', i)} can={can()} />
    </div>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  return (
    <>
      <Show when={v().mode === 'turnos' && v().phase !== 'done'}>
        <Spot room={p.room} id={v().turn} stamp={v().streak > 0 ? 'PAR!' : undefined} tone="green" caption={v().streak > 0 ? 'joga de novo' : 'escolhendo'} />
      </Show>
      <div class="tv-center jm tv-jm">
        {/* o nome do jogo já está no cabeçalho: o tema vai numa linha discreta e a grade ganha a altura */}
        <p class="jm-theme" data-testid="tv-jm-title">🎴 {v().theme || 'Jogo da Memória'}</p>
        <Board {...p} big />
        <Status {...p} />
        <Show when={v().mode === 'turnos'}>
          <p class="jm-owners">
            <For each={v().order}>{(id) => (
              <span style={{ '--jm-hue': hue(p, id) }}><i />{nameOf(p, id)} {v().cards.filter((c) => c.owner === id).length / 2}</span>
            )}</For>
          </p>
        </Show>
        <Show when={v().credit}><p class="tv-credit">{v().credit}</p></Show>
      </div>
    </>
  )
}

export const memoria: GameUI = { Phone, Tv, Options }
