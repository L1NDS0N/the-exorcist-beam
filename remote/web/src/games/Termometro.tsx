import { For, Show, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { sfx } from '../lib/sound'
import type { GameUI } from '.'
import { Spot, Tarja, useAnswered } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { aiAvailable, aiPairs, drawPairs, parsePairs } from '../lib/termometro'

type View = {
  phase: 'clue' | 'guess' | 'reveal'
  round: number
  rounds: number
  giver: string
  a: string
  b: string
  clue?: string
  team: boolean
  target?: number
  marks?: Record<string, number>
  mine?: number
  locked: Record<string, boolean>
  gained?: Record<string, number>
  swaps: number
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

const SAVED = 'hy300.termometro.opcoes'
const defaults = { laps: 1, seconds: 45, team: false, mine: '', aiTheme: '' }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* usa o padrão */ }
  const [o, setO] = createSignal(saved)
  const set = (v: Partial<typeof defaults>) => setO((x) => ({ ...x, ...v }))
  const [aiMsg, setAiMsg] = createSignal('')
  const gen = async () => {
    try {
      const list = await aiPairs(o().aiTheme)
      if (!list.length) return setAiMsg('A IA não mandou réguas válidas; tente de novo.')
      set({ mine: [o().mine.trim(), ...list.map((x) => `${x.a} | ${x.b}`)].filter(Boolean).join('\n') })
      setAiMsg(`${list.length} réguas novas entraram na lista abaixo.`)
    } catch (e) { setAiMsg((e as Error).message) }
  }
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const pairs = await drawPairs(parsePairs(o().mine))
    p.start({ laps: o().laps, seconds: o().seconds, team: o().team, pairs })
  }
  return (
    <div class="g-options">
      <div class="seg" role="group" aria-label="Como marcar">
        <button type="button" aria-pressed={String(!o().team) as 'true' | 'false'} data-tip="Cada um arrasta o seu marcador no próprio celular" onClick={() => set({ team: false })}>Cada um o seu</button>
        <button type="button" aria-pressed={String(o().team) as 'true' | 'false'} data-tip="Um marcador só para a sala: bom com um celular revezando" onClick={() => set({ team: true })}>Equipe (um marcador)</button>
      </div>
      <div class="g-two">
        <label class="field">Voltas
          <select value={String(saved.laps)} onChange={(e) => set({ laps: Number(e.currentTarget.value) })}>
            <For each={[1, 2, 3]}>{(n) => <option value={String(n)}>{n === 1 ? 'Cada um dá dica 1 vez' : `Cada um dá dica ${n} vezes`}</option>}</For>
          </select>
        </label>
        <label class="field">Tempo para marcar
          <select value={String(saved.seconds)} onChange={(e) => set({ seconds: Number(e.currentTarget.value) })}>
            <For each={[[30, '30 s'], [45, '45 s'], [60, '60 s'], [90, '90 s (com debate)']]}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
          </select>
        </label>
      </div>
      <Show when={aiAvailable()}>
        <div class="g-two">
          <label class="field">Tema para a IA (opcional)
            <input value={saved.aiTheme} maxlength={80} placeholder="ex.: comidas, escola, novela" onInput={(e) => set({ aiTheme: e.currentTarget.value })} />
          </label>
          <AsyncButton run={gen}>Gerar réguas com IA</AsyncButton>
        </div>
        <Show when={aiMsg()}><p class="hint" style={{ margin: 0 }}>{aiMsg()}</p></Show>
      </Show>
      <label class="field">Minhas réguas (opcional, uma por linha: “Frio | Quente”)
        <textarea rows="3" maxlength={1500} value={o().mine} onInput={(e) => set({ mine: e.currentTarget.value })} placeholder={'Nojento | Delicioso\nCoisa de criança | Coisa de idoso'} />
      </label>
      <p class="hint" style={{ margin: 0 }}>Na sua vez, só você vê o ponto secreto na régua: dê uma dica em palavras (sem números). Os outros posicionam o marcador. Bem perto vale 4, perto 3, mais ou menos 2; quem deu a dica leva a média da sala.</p>
      <AsyncButton class="primary" run={go}>Começar</AsyncButton>
    </div>
  )
}

/** Régua do telão/celular: gradiente frio→quente, alvo (na revelação) e marcadores. */
function Scale(p: { a: string; b: string; target?: number; marks?: { id: string; v: number; label: string; mine?: boolean }[]; big?: boolean }) {
  return (
    <div class={`tm-scale ${p.big ? 'big' : ''}`} data-testid="tm-scale">
      <div class="tm-ends"><b>{p.a}</b><b>{p.b}</b></div>
      <div class="tm-bar">
        <Show when={p.target !== undefined}>
          <span class="tm-zone z2" style={{ left: `${p.target! - 16}%`, width: '32%' }} />
          <span class="tm-zone z3" style={{ left: `${p.target! - 10}%`, width: '20%' }} />
          <span class="tm-zone z4" style={{ left: `${p.target! - 5}%`, width: '10%' }} />
          <span class="tm-target" style={{ left: `${p.target}%` }} data-testid="tm-target" />
        </Show>
        <For each={p.marks ?? []}>{(m) => (
          <span class={`tm-mark ${m.mine ? 'mine' : ''}`} style={{ left: `${m.v}%` }}><small>{m.label}</small></span>
        )}</For>
      </div>
    </div>
  )
}

function marksOf(p: P) {
  const v = view(p)
  return Object.entries(v.marks ?? {}).map(([id, n]) => ({ id, v: n, label: id === '' ? 'Sala' : nameOf(p, id), mine: id === p.room.you }))
}

function Phone(p: P) {
  const v = () => view(p)
  const giver = () => v().giver === p.room.you
  const key = () => (v().team ? '' : p.room.you ?? '')
  const locked = () => !!v().locked[key()]
  const [pos, setPos] = createSignal(50)
  createEffect(() => `${v().round}:${v().phase}`, () => { setPos(v().team ? (v().marks?.[''] ?? 50) : (v().mine ?? 50)) })
  createEffect(() => (v().team ? v().marks?.[''] : undefined), (n) => { if (n !== undefined) setPos(n) })
  let sent: number | undefined
  const move = (n: number) => { setPos(n); clearTimeout(sent); sent = window.setTimeout(() => p.link.act('mark', n), 120) }
  let box: HTMLInputElement | undefined
  const clue = (e: Event) => { e.preventDefault(); if (box?.value.trim()) p.link.act('clue', box.value) }
  return (
    <div class="tm">
      <p class="muted" style={{ margin: 0 }}>Régua {v().round} de {v().rounds} · dica de {giver() ? 'você' : nameOf(p, v().giver)}</p>
      <Show when={v().phase === 'clue'}>
        <Show when={giver()} fallback={<><Scale a={v().a} b={v().b} /><p class="g-big muted">{nameOf(p, v().giver)} está pensando na dica…</p></>}>
          <Scale a={v().a} b={v().b} target={v().target} />
          <p class="hint" style={{ margin: 0 }}>Só você vê o alvo. Diga ou escreva algo que fique nesse ponto entre <b>{v().a}</b> e <b>{v().b}</b>. Sem números!</p>
          <form class="g-write" onSubmit={clue}>
            <input ref={box} maxlength={60} aria-label="Sua dica" placeholder="Sua dica (ex.: café passado)" autocomplete="off" />
            <button class="primary" type="submit">Mandar dica</button>
          </form>
          <Show when={v().swaps < 2}><button class="g-skip" onClick={() => p.link.act('swap')}>Trocar régua</button></Show>
        </Show>
      </Show>
      <Show when={v().phase === 'guess'}>
        <p class="tm-clue" data-testid="tm-clue">“{v().clue}”</p>
        <Show when={!giver()} fallback={<><Scale a={v().a} b={v().b} target={v().target} marks={marksOf(p)} /><p class="hint">A sala está posicionando o marcador…</p></>}>
          <Scale a={v().a} b={v().b} marks={[{ id: 'eu', v: pos(), label: v().team ? 'Sala' : 'Você', mine: true }]} />
          <input class="tm-range" type="range" min="0" max="100" step="1" value={pos()} aria-label={`Marcador entre ${v().a} e ${v().b}`}
            disabled={locked() && !v().team} onInput={(e) => move(Number(e.currentTarget.value))} />
          <button class="primary" disabled={locked()} onClick={() => { p.link.act('mark', pos()); p.link.act('lock') }}>
            {locked() ? 'Travado ✔' : v().team ? 'Travar o marcador da sala' : 'Travar aqui'}
          </button>
        </Show>
      </Show>
      <Show when={v().phase === 'reveal'}>
        <p class="tm-clue">“{v().clue}”</p>
        <Scale a={v().a} b={v().b} target={v().target} marks={marksOf(p)} />
        <Show when={v().gained?.[p.room.you ?? '']} fallback={<p class="g-big muted">Dessa vez não deu</p>}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
      </Show>
      <Show when={p.room.control && v().phase !== 'clue'}><button class="g-skip" onClick={() => p.link.act('next')}>{v().phase === 'guess' ? 'Revelar agora' : 'Próxima régua'}</button></Show>
    </div>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => Object.keys(v().locked).filter((k) => v().locked[k]))
  createEffect(() => v().phase, (ph, prev) => { if (prev && ph === 'reveal') sfx('point'); if (prev && ph === 'guess') sfx('start') })
  const best = () => {
    const g = v().gained ?? {}
    return Object.keys(g).filter((id) => id !== v().giver).sort((a, b) => (g[b] ?? 0) - (g[a] ?? 0))[0]
  }
  return (
    <>
      <Show when={v().phase !== 'reveal'} fallback={<Show when={best() && v().gained?.[best()!]}><Spot room={p.room} id={best()} stamp={`+${v().gained![best()!]}`} tone="green" caption="chegou mais perto" /></Show>}>
        <Spot room={p.room} id={v().giver} caption={v().phase === 'clue' ? 'pensando na dica…' : 'deu a dica'} />
      </Show>
      <div class="tv-center tm tv-tm">
        <Tarja emoji="🌡️" text={v().phase === 'clue' ? 'Termômetro' : `“${v().clue}”`} testid="tv-tm-title" />
        <Scale big a={v().a} b={v().b} target={v().phase === 'reveal' ? v().target : undefined} marks={v().phase === 'reveal' || v().team ? marksOf(p) : []} />
        <Show when={v().phase === 'guess' && !v().team}>
          <p class="tv-worth">{Object.values(v().locked).filter(Boolean).length} de {p.room.players.length - 1} travaram</p>
        </Show>
        <Show when={v().phase === 'reveal'}>
          <p class="tv-worth">{nameOf(p, v().giver)} leva +{v().gained?.[v().giver] ?? 0} pela média da sala</p>
        </Show>
        <p class="tv-worth">Régua {v().round} de {v().rounds}</p>
      </div>
    </>
  )
}

export const termometro: GameUI = { Phone, Tv, Options }
