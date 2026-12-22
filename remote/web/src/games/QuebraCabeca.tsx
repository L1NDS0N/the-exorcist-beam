import { For, Show, createSignal, onSettled } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, Tarja } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { QC_BUILTIN, dataFile, qcRounds, type QcIndex } from '../lib/imagesets'

type Guess = { who: string; text: string; open: number; close: boolean }
type Off = { id: string; name: string; score: number }
type View = {
  phase: 'play' | 'reveal'
  mode: 'celular' | 'dealer'
  round: number
  total: number
  cols: number
  rows: number
  open: number[]
  img?: string
  cat: string
  name?: string
  credit?: string
  worth: number
  winner?: string
  points: number
  guesses: Guess[]
  offline: Off[]
  dealer: boolean
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? view(p).offline.find((x) => x.id === id)?.name ?? ''

// ---------- capa de peças (SVG) ----------

/** Sinal de cada encaixe, fixo por rodada (mesmo desenho no telão e no celular do dealer). */
function signs(seed: number, n: number): number[] {
  let x = (seed * 2654435761) >>> 0 || 1
  return Array.from({ length: n }, () => { x ^= x << 13; x ^= x >>> 17; x ^= x << 5; x >>>= 0; return x & 1 ? 1 : -1 })
}

/**
 * Contorno da peça (r, c) numa grade de células de 100. Cada borda interna tem um
 * encaixe que sai para um lado do mundo (sinal da borda), então as vizinhas casam.
 */
export function piecePath(r: number, c: number, cols: number, rows: number, seed: number): string {
  const h = signs(seed, (rows + 1) * cols) // bordas horizontais: linha y, coluna c
  const v = signs(seed + 7919, rows * (cols + 1)) // verticais: linha r, coluna x
  const S = 100
  const edge = (x0: number, y0: number, x1: number, y1: number, nx: number, ny: number, s: number) => {
    if (!s) return `L${x1} ${y1}`
    const at = (t: number, o: number) => `${(x0 + (x1 - x0) * t + nx * o * S * s).toFixed(1)} ${(y0 + (y1 - y0) * t + ny * o * S * s).toFixed(1)}`
    return `L${at(0.38, 0)} C${at(0.18, 0.32)} ${at(0.82, 0.32)} ${at(0.62, 0)} L${x1} ${y1}`
  }
  const x = c * S, y = r * S
  const top = r === 0 ? 0 : h[r * cols + c]
  const bottom = r === rows - 1 ? 0 : h[(r + 1) * cols + c]
  const left = c === 0 ? 0 : v[r * (cols + 1) + c]
  const right = c === cols - 1 ? 0 : v[r * (cols + 1) + c + 1]
  return `M${x} ${y}` + edge(x, y, x + S, y, 0, -1, top) + edge(x + S, y, x + S, y + S, -1, 0, right) +
    edge(x + S, y + S, x, y + S, 0, -1, bottom) + edge(x, y + S, x, y, -1, 0, left) + 'Z'
}

function Puzzle(p: { v: View; full?: boolean; tv?: boolean }) {
  const W = () => p.v.cols * 100, H = () => p.v.rows * 100
  const cells = () => Array.from({ length: p.v.cols * p.v.rows }, (_, i) => i)
  const isOpen = (i: number) => p.full || p.v.phase === 'reveal' || p.v.open.includes(i)
  return (
    <svg class={`qc-puzzle ${p.tv ? 'tv' : ''}`} viewBox={`-20 -20 ${W() + 40} ${H() + 40}`} role="img"
      aria-label={`Imagem escondida: ${p.v.open.length} de ${p.v.cols * p.v.rows} peças abertas`} data-testid="qc-puzzle" data-open={p.v.open.length}>
      <defs>
        <clipPath id="qc-clip"><rect x="0" y="0" width={W()} height={H()} rx="12" /></clipPath>
      </defs>
      <g clip-path="url(#qc-clip)">
        <rect x="0" y="0" width={W()} height={H()} fill="#111" />
        <Show when={p.v.img}><image href={p.v.img} x="0" y="0" width={W()} height={H()} preserveAspectRatio="xMidYMid meet" /></Show>
        <For each={cells()}>{(i) => {
          const r = Math.floor(i / p.v.cols), c = i % p.v.cols
          return (
            <path class={`qc-piece ${isOpen(i) ? 'gone' : ''}`} d={piecePath(r, c, p.v.cols, p.v.rows, p.v.round)}
              style={{ '--qc-l': `${34 + ((r * 7 + c * 13) % 5) * 3}%` }} />
          )
        }}</For>
      </g>
    </svg>
  )
}

// ---------- opções ----------

const SAVED = 'hy300.quebracabeca'
type Opt = { mode: string; seconds: number; pieces: string; rounds: number; level: number; cats: string[]; offline: string }
const defaults: Opt = { mode: 'celular', seconds: 60, pieces: '6x4', rounds: 8, level: 2, cats: [], offline: '' }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const [cats, setCats] = createSignal<[string, string][]>(Object.entries(QC_BUILTIN))
  const [err, setErr] = createSignal('')
  onSettled(() => {
    void dataFile<QcIndex>('quebracabeca/index.json').then((idx) => setCats([...Object.entries(idx.categorias ?? {}), ...Object.entries(QC_BUILTIN)])).catch(() => {})
  })
  const toggle = (id: string) => setO((x) => ({ ...x, cats: x.cats.includes(id) ? x.cats.filter((c) => c !== id) : [...x.cats, id] }))
  const go = async () => {
    setErr('')
    const items = await qcRounds(o().cats, o().level, o().rounds)
    if (!items.length) { setErr('Não consegui baixar imagens. Confira a internet ou escolha outra categoria.'); return }
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const offline = o().mode === 'dealer' ? o().offline.split(/[\n,;]+/).map((s) => s.trim()).filter(Boolean) : []
    p.start({ mode: o().mode, seconds: o().seconds, pieces: o().pieces, offline, items })
  }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Modo
          <select value={o().mode} onChange={(e) => setO((x) => ({ ...x, mode: e.currentTarget.value }))}>
            <option value="celular">Todos digitam no celular</option>
            <option value="dealer">Anfitrião é o dealer (sem celular)</option>
          </select>
        </label>
        <label class="field">Rodadas
          <select value={String(o().rounds)} onChange={(e) => setO((x) => ({ ...x, rounds: Number(e.currentTarget.value) }))}>
            <For each={[5, 8, 10, 15, 20]}>{(n) => <option value={String(n)}>{n}</option>}</For>
          </select>
        </label>
        <label class="field">Peças
          <select value={o().pieces} onChange={(e) => setO((x) => ({ ...x, pieces: e.currentTarget.value }))}>
            <option value="4x3">12 (grandes)</option>
            <option value="6x4">24</option>
            <option value="8x6">48 (pequenas)</option>
          </select>
        </label>
        <label class="field">Tempo para abrir tudo
          <select value={String(o().seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
            <For each={[30, 45, 60, 90, 120]}>{(n) => <option value={String(n)}>{n} s</option>}</For>
          </select>
        </label>
        <label class="field">Dificuldade
          <select value={String(o().level)} onChange={(e) => setO((x) => ({ ...x, level: Number(e.currentTarget.value) }))}>
            <option value="1">Fácil</option>
            <option value="2">Médio</option>
            <option value="3">Difícil (tudo)</option>
          </select>
        </label>
      </div>
      <fieldset class="qz-chips">
        <legend>Categorias (nenhuma = todas)</legend>
        <For each={cats()}>{([id, name]) => (
          <label class="chip"><input type="checkbox" checked={o().cats.includes(id)} onChange={() => toggle(id)} /> {name}</label>
        )}</For>
      </fieldset>
      <Show when={o().mode === 'dealer'}>
        <label class="field">Quem joga sem celular (um nome por linha)
          <textarea rows={3} maxlength={300} value={o().offline} onInput={(e) => setO((x) => ({ ...x, offline: e.currentTarget.value }))} placeholder={'Vovó\nTio Zé'} />
        </label>
      </Show>
      <p class="hint" style={{ margin: 0 }}>
        {o().mode === 'dealer'
          ? 'Você vê a imagem inteira e o nome no seu celular. A turma fala em voz alta e você marca quem acertou primeiro.'
          : 'As peças somem aos poucos no telão. Digite o que acha que é: o primeiro a acertar leva os pontos (mais com menos peças abertas). Você, anfitrião, pode aceitar um palpite que a checagem recusou.'}
      </p>
      <Show when={err()}><p class="error" role="alert">{err()}</p></Show>
      <AsyncButton class="primary" run={go} testid="qc-start">Começar</AsyncButton>
    </div>
  )
}

// ---------- celular ----------

function HostPanel(p: P) {
  const v = () => view(p)
  const people = () => [...p.room.players.map((x) => ({ id: x.id, name: x.name })), ...v().offline]
  return (
    <div class="qc-host">
      <Show when={!v().winner}>
        <Show when={v().mode === 'dealer' || v().phase === 'reveal'}>
          <p class="muted" style={{ margin: 0 }}>{v().phase === 'reveal' ? 'Ninguém acertou. Quem chegou mais perto? (metade dos pontos)' : `Quem acertou? (+${v().worth})`}</p>
          <div class="qc-people">
            <For each={people()}>{(x) => <button type="button" onClick={() => p.link.act('mark', x.id)}>{x.name}</button>}</For>
          </div>
        </Show>
        <Show when={v().mode === 'celular' && v().guesses.some((g) => g.who !== p.room.you)}>
          <p class="muted" style={{ margin: 0 }}>Palpites (toque para aceitar):</p>
          <ul class="qc-guesses">
            <For each={v().guesses.map((g, i) => ({ g, i })).filter((x) => x.g.who !== p.room.you).reverse()}>{({ g, i }) => (
              <li><button type="button" class={g.close ? 'close' : ''} onClick={() => p.link.act('accept', i)}>
                <b>{nameOf(p, g.who)}</b> {g.text}{g.close ? ' · quase' : ''}
              </button></li>
            )}</For>
          </ul>
        </Show>
      </Show>
      <button type="button" class="ghost" onClick={() => p.link.act('skip')}>{v().phase === 'play' ? 'Abrir tudo' : 'Próxima imagem'}</button>
    </div>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  let box: HTMLInputElement | undefined
  const send = (e: Event) => { e.preventDefault(); const s = box!.value.trim(); if (s) { p.link.act('guess', s); box!.value = '' } }
  const mine = () => v().guesses.filter((g) => g.who === p.room.you)
  return (
    <div class="qc">
      <p class="muted" style={{ margin: 0 }}>{v().cat} · imagem {v().round} de {v().total} · vale {v().worth}</p>
      <Show when={v().dealer && v().mode === 'dealer' || v().phase === 'reveal'}>
        <Show when={v().name}><strong class="g-word">{v().name}</strong></Show>
        <Show when={v().img}><Puzzle v={v()} full /></Show>
      </Show>
      <Show when={v().phase === 'reveal' && v().winner}>
        <p class="qc-win">{v().winner === p.room.you ? 'Você acertou!' : `${nameOf(p, v().winner)} acertou`} <strong class="g-plus">+{v().points}</strong></p>
      </Show>
      <Show when={v().phase === 'play' && v().mode === 'celular'}>
        <form class="g-say" onSubmit={send}>
          <input ref={box} maxlength={60} placeholder="O que é a imagem?" aria-label="Palpite" autocomplete="off" />
          <button class="primary">Chutar</button>
        </form>
        <Show when={mine().length}><p class="hint" style={{ margin: 0 }}>Seus palpites: {mine().map((g) => g.text).join(', ')}</p></Show>
      </Show>
      <Show when={v().phase === 'play' && v().mode === 'dealer' && !v().dealer}>
        <p class="g-big">Olhe o telão e fale seu palpite em voz alta!</p>
      </Show>
      <Show when={v().dealer}><HostPanel {...p} /></Show>
    </div>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  return (
    <>
      <Show when={v().phase === 'reveal' && v().winner && p.room.players.some((x) => x.id === v().winner)}>
        <Spot room={p.room} id={v().winner} stamp={`+${v().points}`} tone="green" caption="acertou" />
      </Show>
      <div class="tv-center qc tv-qc">
        <Tarja emoji="🧩" text={v().phase === 'reveal' ? (v().name ?? '') : `${v().cat} · o que é?`} testid="tv-qc-title" />
        <Puzzle v={v()} tv />
        <p class="tv-worth">
          <Show when={v().phase === 'play'} fallback={v().winner ? `${nameOf(p, v().winner)} acertou! +${v().points}` : 'Ninguém acertou'}>
            Imagem {v().round} de {v().total} · vale {v().worth} pontos
          </Show>
        </p>
        <Show when={v().offline.length}>
          <p class="jm-owners"><For each={v().offline}>{(x) => <span><i />{x.name} {x.score}</span>}</For></p>
        </Show>
        <Show when={v().phase === 'reveal' && v().credit}><p class="tv-credit">{v().credit}</p></Show>
      </div>
    </>
  )
}

export const quebracabeca: GameUI = { Phone, Tv, Options }
