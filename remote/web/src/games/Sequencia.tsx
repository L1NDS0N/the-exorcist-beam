import { For, Show, createEffect, createSignal, onCleanup } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { note, sfx, unlockSound } from '../lib/sound'
import type { GameUI } from '.'
import { Spot, Tarja } from '../components/games/Telao'

type View = {
  mode: 'all' | 'turn'
  phase: 'show' | 'input' | 'result'
  seq?: number[]
  len: number
  step: number
  show: number
  progress: Record<string, number>
  status: Record<string, 'play' | 'done' | 'out'>
  lives?: Record<string, number>
  max?: number
  turn?: string
  failed?: string
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

/** Os quatro botões: cor, forma e nota própria (semitons a partir do dó). */
export const PADS = [
  { name: 'Estrela', shape: '★', color: '#ff4d6d', semi: 4 },
  { name: 'Lua', shape: '☾', color: '#4dabf7', semi: 9 },
  { name: 'Raio', shape: 'ϟ', color: '#ffd43b', semi: 13 },
  { name: 'Folha', shape: '❦', color: '#51cf66', semi: 16 },
]
const play = (i: number, ms: number) => note(PADS[i].semi, Math.min(0.5, ms / 1000 * 0.8), 'triangle')

const SAVED = 'hy300.sequencia'
const defaults = { mode: 'all', lives: 2, start: 3 }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const set = (v: Partial<typeof defaults>) => setO((x) => ({ ...x, ...v }))
  const go = () => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }
  return (
    <div class="g-options">
      <div class="seg" role="group" aria-label="Modo">
        <button type="button" aria-pressed={String(o().mode === 'all') as 'true' | 'false'} data-tip="Todos repetem juntos, cada um no seu celular; errou, está fora" onClick={() => set({ mode: 'all' })}>Todos juntos</button>
        <button type="button" aria-pressed={String(o().mode === 'turn') as 'true' | 'false'} data-tip="Um de cada vez; dá para revezar um celular só" onClick={() => set({ mode: 'turn' })}>Um de cada vez</button>
      </div>
      <div class="g-two">
        <label class="field">Começa com
          <select value={String(saved.start)} onChange={(e) => set({ start: Number(e.currentTarget.value) })}>
            <For each={[1, 3, 5]}>{(n) => <option value={String(n)}>{n === 1 ? '1 cor' : `${n} cores`}</option>}</For>
          </select>
        </label>
        <Show when={o().mode === 'turn'}>
          <label class="field">Vidas
            <select value={String(saved.lives)} onChange={(e) => set({ lives: Number(e.currentTarget.value) })}>
              <For each={[1, 2, 3]}>{(n) => <option value={String(n)}>{n === 1 ? '1 vida' : `${n} vidas`}</option>}</For>
            </select>
          </label>
        </Show>
      </div>
      <p class="hint" style={{ margin: 0 }}>Olhe e escute o telão: os botões acendem numa sequência que cresce e acelera a cada rodada. Depois, repita no celular. {o().mode === 'all' ? 'Errou ou demorou, está fora; o último de pé ganha.' : 'Acertou, a sequência cresce para o próximo; errou, perde uma vida.'}</p>
      <button class="primary" onClick={go}>Começar</button>
    </div>
  )
}

/** Toca a exibição quando ela começa: devolve o botão aceso agora (ou -1). */
function useShow(p: P, sound: boolean) {
  const [lit, setLit] = createSignal(-1)
  let timers: number[] = []
  const clear = () => { timers.forEach(clearTimeout); timers = []; setLit(-1) }
  onCleanup(clear)
  createEffect(() => `${view(p).phase}:${view(p).show}`, () => {
    clear()
    const v = view(p)
    if (v.phase !== 'show' || !v.seq) return
    v.seq.forEach((n, i) => {
      timers.push(window.setTimeout(() => { setLit(n); if (sound) play(n, v.step) }, 600 + i * v.step))
      timers.push(window.setTimeout(() => setLit(-1), 600 + i * v.step + v.step * 0.7))
    })
  })
  return lit
}

function Pads(p: { lit: number; onTap?: (i: number) => void; big?: boolean; disabled?: boolean }) {
  return (
    <div class={`sq-pads ${p.big ? 'big' : ''}`} role="group" aria-label="Botões">
      <For each={PADS}>{(pad, i) => (
        <button class={`sq-pad ${p.lit === i() ? 'lit' : ''}`} style={{ '--pad': pad.color }} aria-label={pad.name}
          disabled={p.disabled || !p.onTap} data-testid={`pad-${i()}`} onPointerDown={() => p.onTap?.(i())}>
          <span aria-hidden="true">{pad.shape}</span>
        </button>
      )}</For>
    </div>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const lit = useShow(p, true)
  const [flash, setFlash] = createSignal(-1)
  const me = () => p.room.you ?? ''
  const mine = () => v().phase === 'input' && v().status[me()] === 'play' && (v().mode === 'all' || v().turn === me())
  let t: number | undefined
  const tap = (i: number) => {
    if (!mine()) return
    unlockSound()
    play(i, 400)
    setFlash(i); clearTimeout(t); t = window.setTimeout(() => setFlash(-1), 180)
    p.link.act('tap', i)
  }
  const status = () => {
    const s = v().status[me()]
    if (s === 'out') return '❌ Você está fora. Torça pelos outros!'
    if (v().phase === 'show') return '👀 Olhe e escute…'
    if (v().phase === 'result') return v().mode === 'turn' ? (v().failed ? `${v().failed === me() ? 'Você errou' : `${nameOf(p, v().failed)} errou`}!` : 'Acertou! A sequência cresce…') : s === 'done' ? '✅ Passou!' : 'Fim da rodada'
    if (v().mode === 'turn' && v().turn !== me()) return `Vez de ${nameOf(p, v().turn)}`
    if (s === 'done') return '✅ Feito! Esperando os outros…'
    return `Sua vez! ${v().progress[me()] ?? 0} de ${v().len}`
  }
  return (
    <div class="sq">
      <p class="muted" style={{ margin: 0 }}>Sequência de {v().len}</p>
      <p class={`sq-status ${mine() ? 'go' : ''}`} data-testid="sq-status">{status()}</p>
      <Pads lit={v().phase === 'show' ? lit() : flash()} onTap={tap} disabled={!mine()} />
      <Show when={v().mode === 'turn'}><Lives {...p} /></Show>
      <Show when={p.room.control && v().phase === 'input'}><button class="g-skip" onClick={() => p.link.act('replay')}>Mostrar de novo</button></Show>
    </div>
  )
}

function Lives(p: P) {
  const v = () => view(p)
  return (
    <ul class="bb-lives">
      <For each={p.room.players}>{(x) => (
        <li class={`${v().turn === x.id ? 'turn' : ''} ${v().status[x.id] === 'out' ? 'out' : ''}`}>
          <span>{x.name}</span> <Show when={v().mode === 'turn'}>{'❤️'.repeat(Math.max(0, v().lives?.[x.id] ?? 0))}</Show>
          <Show when={v().mode === 'all' && v().status[x.id] === 'done'}> ✅</Show>
        </li>
      )}</For>
    </ul>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  const lit = useShow(p, true)
  createEffect(() => v().phase, (ph, prev) => { if (prev && ph === 'result') sfx(v().failed || Object.values(v().status).includes('out') ? 'wrong' : 'point') })
  return (
    <>
      <Show when={v().mode === 'turn'}><Spot room={p.room} id={v().turn} caption={v().phase === 'input' ? 'repetindo…' : 'é a vez'} /></Show>
      <div class="tv-center sq tv-sq">
        <Tarja emoji="🌀" text={v().phase === 'show' ? 'Olhe e escute!' : v().phase === 'input' ? 'Agora repita no celular!' : 'Sequência Maluca'} testid="tv-sq-title" />
        <Pads big lit={lit()} />
        <p class="tv-worth">Sequência de {v().len} · {v().mode === 'all' ? `${Object.values(v().status).filter((s) => s !== 'out').length} de pé` : `vez de ${nameOf(p, v().turn)}`}</p>
        <Lives {...p} />
      </div>
    </>
  )
}

export const sequencia: GameUI = { Phone, Tv, Options }
