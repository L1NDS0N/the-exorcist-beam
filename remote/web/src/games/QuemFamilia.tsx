import { For, Match, Show, Switch, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Face, Spot, Stamp, Tarja, useAnswered } from '../components/games/Telao'
import { aiList, repertorio } from '../lib/repertorio'
import { shuffle } from '../lib/util'
import { loadConfig } from '../lib/assistant'
import { Spinner } from '../components/AsyncButton'

type Tally = { id: string; votes: number; voters: string[] }
type View = {
  phase: 'vote' | 'reveal'
  round: number
  rounds: number
  prompt: string
  /** Quem está sem celular; o alvo é "x:índice". */
  extra: string[]
  noSelf?: boolean
  done: string[]
  vote?: string
  tally?: Tally[]
  top?: string[]
  gained?: Record<string, number>
}
type Rep = { versao: string; perguntas: { q: string; f: boolean }[] }
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const who = (p: P, id: string) => {
  if (id.startsWith('x:')) return { name: view(p).extra[Number(id.slice(2))] ?? '?', picture: '' }
  const x = p.room.players.find((y) => y.id === id)
  return { name: x?.name ?? '?', picture: x?.picture ?? '' }
}
const STAMPS = ['CULPADO!', 'É ELE!', 'NA CARA!', 'CLÁSSICO!', 'SEM DÚVIDA!']

const SAVED = 'hy300.quemfamilia'
const defaults = { rounds: 8, seconds: 30, family: true, noSelf: false, extra: '', custom: '' }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* padrão */ }
  const [o, setO] = createSignal(saved)
  const [busy, setBusy] = createSignal('')
  const [msg, setMsg] = createSignal('')
  const gen = async () => {
    setBusy('ai'); setMsg('')
    try {
      const l = await aiList('Perguntas no estilo "Quem da família mais provavelmente...?" ou "Quem ... mais?", leves e engraçadas.')
      setO((x) => ({ ...x, custom: [x.custom.trim(), ...l].filter(Boolean).join('\n') }))
    } catch (e) { setMsg((e as Error).message) } finally { setBusy('') }
  }
  const go = async () => {
    setBusy('go')
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const custom = o().custom.split('\n').map((s) => s.trim()).filter(Boolean)
    let bank: string[] = []
    try {
      const r = await repertorio<Rep>('quemdafamilia')
      bank = shuffle(r.perguntas.filter((x) => x.f || !o().family)).map((x) => x.q)
    } catch { /* o projetor tem uma reserva */ }
    setBusy('')
    p.start({ rounds: o().rounds, seconds: o().seconds, noSelf: o().noSelf, extra: o().extra.split(/[\n,]/).map((s) => s.trim()).filter(Boolean), prompts: [...shuffle(custom), ...bank].slice(0, 300) })
  }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Perguntas
          <select value={String(saved.rounds)} onChange={(e) => setO((x) => ({ ...x, rounds: Number(e.currentTarget.value) }))}>
            <For each={[5, 8, 12, 20]}>{(n) => <option value={String(n)}>{n} perguntas</option>}</For>
          </select>
        </label>
        <label class="field">Tempo para votar
          <select value={String(saved.seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
            <For each={[[20, '20 s'], [30, '30 s'], [45, '45 s'], [60, '60 s']]}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
          </select>
        </label>
      </div>
      <label class="check"><input type="checkbox" checked={o().family} onChange={(e) => setO((x) => ({ ...x, family: e.currentTarget.checked }))} /> Só perguntas para toda a família (com crianças)</label>
      <label class="check"><input type="checkbox" checked={o().noSelf} onChange={(e) => setO((x) => ({ ...x, noSelf: e.currentTarget.checked }))} /> Não vale votar em si mesmo</label>
      <label class="field">Quem está sem celular (um nome por linha; o anfitrião vota por eles)
        <textarea rows={2} value={o().extra} onInput={(e) => setO((x) => ({ ...x, extra: e.currentTarget.value }))} placeholder="Vovó&#10;Tio Zé" />
      </label>
      <label class="field">Suas perguntas (uma por linha, entram primeiro)
        <textarea rows={3} value={o().custom} onInput={(e) => setO((x) => ({ ...x, custom: e.currentTarget.value }))} placeholder="Quem mais provavelmente..." />
      </label>
      <Show when={loadConfig()}>
        <button disabled={!!busy()} onClick={gen}><Show when={busy() === 'ai'}><Spinner /></Show> Criar perguntas com a IA</button>
      </Show>
      <Show when={msg()}><p class="hint">{msg()}</p></Show>
      <p class="hint">Cada pergunta: todo mundo vota em alguém da sala. O telão revela o mais votado. Quem votou junto com a maioria ganha 1 ponto.</p>
      <button class="primary" disabled={!!busy()} onClick={go}><Show when={busy() === 'go'}><Spinner /></Show> Começar</button>
    </div>
  )
}

function Targets(p: P & { pick: (id: string) => void; chosen?: string; self?: string }) {
  const v = () => view(p)
  const ids = () => [...p.room.players.map((x) => x.id), ...v().extra.map((_, i) => `x:${i}`)]
  return (
    <div class="qf-grid" role="group" aria-label="Escolha alguém">
      <For each={ids()}>{(id) => (
        <button aria-pressed={String(p.chosen === id) as 'true' | 'false'} disabled={v().noSelf && id === p.self} onClick={() => p.pick(id)}>
          <Face player={who(p, id)} /> <span>{who(p, id).name}</span>
        </button>
      )}</For>
    </div>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const [as, setAs] = createSignal('')
  return (
    <Switch>
      <Match when={v().phase === 'vote'}>
        <section class="card">
          <span class="hint">Pergunta {v().round} de {v().rounds}</span>
          <p class="qf-q">{v().prompt}</p>
          <Targets {...p} chosen={v().vote} self={p.room.you} pick={(id) => p.link.act('vote', id)} />
        </section>
        <Show when={p.room.control && v().extra.length}>
          <section class="card">
            <span class="hint">Votar por quem está sem celular</span>
            <div class="g-two">
              <For each={v().extra}>{(n, i) => (
                <button aria-pressed={String(as() === `x:${i()}`) as 'true' | 'false'} onClick={() => setAs(`x:${i()}`)}>{n}{v().done.includes(`x:${i()}`) ? ' ✓' : ''}</button>
              )}</For>
            </div>
            <Show when={as()}><Targets {...p} self={as()} pick={(t) => { p.link.act('voteFor', { as: as(), t }); setAs('') }} /></Show>
          </section>
        </Show>
        <Show when={p.room.control}><button class="g-skip" onClick={() => p.link.act('skip')}>Revelar agora</button></Show>
      </Match>
      <Match when={true}>
        <div class="g-big">
          <Show when={v().top?.length} fallback={<p>Ninguém votou.</p>}>
            <p>Mais votado: <b>{v().top!.map((id) => who(p, id).name).join(', ')}</b></p>
          </Show>
          <Show when={v().gained?.[p.room.you ?? '']}><strong class="g-plus">+1</strong></Show>
        </div>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => v().done)
  const total = () => p.room.players.length + v().extra.length
  const stamp = () => STAMPS[v().round % STAMPS.length]
  return (
    <div class="tv-center qf-tv">
      <Tarja emoji="👪" text={v().phase === 'vote' ? 'Vote no celular!' : 'E o mais votado é...'} testid="tv-qf-title" />
      <p class="mt-big"><b>{v().prompt}</b></p>
      <Show when={v().phase === 'reveal'} fallback={<p class="muted">Pergunta {v().round} de {v().rounds} · {v().done.length} de {total()} já votaram</p>}>
        <Show when={v().top?.length === 1 && !v().top![0].startsWith('x:')} fallback={
          <Show when={v().top?.length}>
            <div class="qf-top"><For each={v().top}>{(id) => <figure><Face player={who(p, id)} class="big" /><figcaption class="tv-tag">{who(p, id).name}</figcaption></figure>}</For><Stamp text={v().top!.length > 1 ? 'EMPATE!' : stamp()} tone="yellow" /></div>
          </Show>
        }>
          <Spot room={p.room} id={v().top![0]} stamp={stamp()} tone="red" caption="a família decidiu" />
        </Show>
        <ul class="qf-tally" data-testid="tv-tally">
          <For each={v().tally ?? []}>{(t) => (
            <li><Face player={who(p, t.id)} /> <b>{who(p, t.id).name}</b> <span class="qf-bar" style={{ width: `${(t.votes / Math.max(1, total())) * 100}%` }} /> <span>{t.votes}</span>
              <small class="muted">{t.voters.map((x) => who(p, x).name).join(', ')}</small></li>
          )}</For>
        </ul>
      </Show>
    </div>
  )
}

export const quemfamilia: GameUI = { Phone, Tv, Options }
