import { For, Match, Show, Switch, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Spot, Stamp, Tarja, useAnswered } from '../components/games/Telao'
import { aiList, dicionarioAberto, repertorio, shuffled } from '../lib/repertorio'
import { loadConfig } from '../lib/assistant'

type Kind = 'palavra' | 'fato' | 'manchete' | 'engracada' | 'verdades'
type Card = { text: string; mine?: boolean; real?: boolean; votes?: number; authors?: string[] }
type View = {
  phase: 'write' | 'vote' | 'reveal'
  round: number
  rounds: number
  kind: Kind
  prompt: string
  answer?: string
  done: string[]
  mine?: string
  myFacts?: { facts: string[]; lie: number }
  subject?: string
  entries?: Card[]
  vote?: number
  gained?: Record<string, number>
  rejected?: number
}
type Item = { kind: Kind; q: string; a?: string }
type Rep = { versao: string; palavras: { q: string; a: string }[]; fatos: { q: string; a: string }[]; manchetes: string[]; engracadas: string[] }
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

export const kindInfo: Record<Kind, { label: string; emoji: string; ask: string; rule: string }> = {
  palavra: { label: 'Palavra rara', emoji: '📖', ask: 'Invente uma definição convincente para', rule: 'Ache a definição verdadeira (+2). Cada voto na sua mentira vale +1.' },
  fato: { label: 'Fato curioso falso', emoji: '🧐', ask: 'Invente um fato curioso (falso!) sobre', rule: 'Um dos fatos é verdadeiro: ache-o (+2). Cada voto no seu vale +1.' },
  manchete: { label: 'Complete a manchete', emoji: '📰', ask: 'Complete a manchete:', rule: 'Vote na manchete mais engraçada. +1 por voto recebido.' },
  engracada: { label: 'Resposta mais engraçada', emoji: '😂', ask: 'Responda:', rule: 'Vote na resposta mais engraçada. +1 por voto recebido.' },
  verdades: { label: '2 verdades e 1 mentira', emoji: '🤥', ask: 'Escreva 3 frases sobre você: 2 verdades e 1 mentira.', rule: 'Ache a mentira de cada um (+1). Quem engana ganha +1 por pessoa enganada.' },
}
const KINDS = Object.keys(kindInfo) as Kind[]

const SAVED = 'hy300.mentira'
const defaults = { rounds: 6, seconds: 75, kinds: ['palavra', 'fato', 'manchete', 'engracada'] as Kind[], custom: [] as Item[] }

function Options(p: { start: (o: unknown) => void }) {
  let saved = defaults
  try { saved = { ...defaults, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* padrão */ }
  const [o, setO] = createSignal(saved)
  const [word, setWord] = createSignal('')
  const [busy, setBusy] = createSignal('')
  const [msg, setMsg] = createSignal('')
  const toggle = (k: Kind) => setO((x) => ({ ...x, kinds: x.kinds.includes(k) ? x.kinds.filter((y) => y !== k) : [...x.kinds, k] }))
  const addCustom = (items: Item[]) => setO((x) => ({ ...x, custom: [...x.custom, ...items].slice(-60) }))
  const lookup = async (e: Event) => {
    e.preventDefault()
    if (!word().trim()) return
    setBusy('dic'); setMsg('')
    try {
      const d = await dicionarioAberto(word())
      if (d) { addCustom([{ kind: 'palavra', q: word().trim().toLowerCase(), a: d }]); setWord(''); setMsg(`Adicionada: ${d}`) } else setMsg('Não achei essa palavra no Dicionário Aberto.')
    } catch { setMsg('Sem resposta do Dicionário Aberto.') } finally { setBusy('') }
  }
  const gen = async (k: 'manchete' | 'engracada') => {
    setBusy(k); setMsg('')
    try {
      const list = await aiList(k === 'manchete' ? 'Começos de manchetes de jornal absurdas sobre família para os jogadores completarem (sem o final).' : 'Perguntas ou situações para os jogadores darem a resposta mais engraçada.')
      addCustom(list.map((q) => ({ kind: k, q })))
      setMsg(`${list.length} novas da IA.`)
    } catch (e) { setMsg((e as Error).message) } finally { setBusy('') }
  }
  const go = async () => {
    setBusy('go')
    localStorage.setItem(SAVED, JSON.stringify(o()))
    let items: Item[] = []
    try {
      const r = await repertorio<Rep>('mentira')
      items = [
        ...shuffled(r.palavras).slice(0, 80).map((x) => ({ kind: 'palavra' as Kind, ...x })),
        ...shuffled(r.fatos).slice(0, 60).map((x) => ({ kind: 'fato' as Kind, ...x })),
        ...shuffled(r.manchetes).slice(0, 60).map((q) => ({ kind: 'manchete' as Kind, q })),
        ...shuffled(r.engracadas).slice(0, 60).map((q) => ({ kind: 'engracada' as Kind, q })),
      ]
    } catch { /* o projetor tem uma reserva */ }
    setBusy('')
    p.start({ rounds: o().rounds, seconds: o().seconds, kinds: o().kinds, items: [...o().custom, ...items] })
  }
  return (
    <div class="g-options">
      <div class="g-two">
        <label class="field">Rodadas
          <select value={String(saved.rounds)} onChange={(e) => setO((x) => ({ ...x, rounds: Number(e.currentTarget.value) }))}>
            <For each={[3, 4, 6, 8, 10]}>{(n) => <option value={String(n)}>{n} rodadas</option>}</For>
          </select>
        </label>
        <label class="field">Tempo para escrever
          <select value={String(saved.seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
            <For each={[[45, '45 s'], [75, '75 s'], [120, '2 min'], [180, '3 min']]}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
          </select>
        </label>
      </div>
      <fieldset class="mt-kinds"><legend>Tipos de rodada (alternam)</legend>
        <For each={KINDS}>{(k) => (
          <label class="check"><input type="checkbox" checked={o().kinds.includes(k)} onChange={() => toggle(k)} /> {kindInfo[k].emoji} {kindInfo[k].label}</label>
        )}</For>
      </fieldset>
      <details>
        <summary>Conteúdo extra ({o().custom.length})</summary>
        <form class="g-write" onSubmit={lookup}>
          <input aria-label="Palavra rara" placeholder="Palavra rara (busca no Dicionário Aberto)" value={word()} onInput={(e) => setWord(e.currentTarget.value)} />
          <button type="submit" disabled={!!busy()}><Show when={busy() === 'dic'}><span class="spinner" /></Show> Buscar e adicionar</button>
        </form>
        <Show when={loadConfig()}>
          <div class="g-two">
            <button disabled={!!busy()} onClick={() => gen('manchete')}><Show when={busy() === 'manchete'}><span class="spinner" /></Show> Manchetes pela IA</button>
            <button disabled={!!busy()} onClick={() => gen('engracada')}><Show when={busy() === 'engracada'}><span class="spinner" /></Show> Perguntas pela IA</button>
          </div>
        </Show>
        <Show when={o().custom.length}><button class="g-skip" onClick={() => setO((x) => ({ ...x, custom: [] }))}>Limpar conteúdo extra</button></Show>
        <Show when={msg()}><p class="hint">{msg()}</p></Show>
      </details>
      <p class="hint" style={{ margin: 0 }}>Cada um escreve no próprio celular (ou revezando um celular). No telão as respostas aparecem sem nome; vote no celular. O anfitrião pode juntar respostas quase iguais e recusar quem copiou a verdadeira.</p>
      <button class="primary" disabled={!o().kinds.length || !!busy()} onClick={go}><Show when={busy() === 'go'}><span class="spinner" /></Show> Começar</button>
    </div>
  )
}

function Write(p: P) {
  const v = () => view(p)
  const [text, setText] = createSignal('')
  const [facts, setFacts] = createSignal(['', '', ''])
  const [lie, setLie] = createSignal(2)
  createEffect(() => `${v().round}`, () => {
    setText(v().mine ?? '')
    setFacts(v().myFacts?.facts ?? ['', '', '']); setLie(v().myFacts?.lie ?? 2)
  })
  const info = () => kindInfo[v().kind]
  return (
    <section class="card">
      <span class="hint">Rodada {v().round} de {v().rounds} · {info().emoji} {info().label}</span>
      <Show when={v().kind === 'verdades'} fallback={
        <form class="g-write" onSubmit={(e) => { e.preventDefault(); p.link.act('write', text()) }}>
          <p>{info().ask} <b class="mt-prompt">{v().prompt}</b></p>
          <textarea aria-label="Sua resposta" maxlength={140} rows={3} value={text()} onInput={(e) => setText(e.currentTarget.value)} />
          <button class="primary" type="submit" disabled={!text().trim()}>{v().mine ? 'Atualizar' : 'Enviar'}</button>
        </form>
      }>
        <form class="g-write" onSubmit={(e) => { e.preventDefault(); p.link.act('facts', { facts: facts(), lie: lie() }) }}>
          <p>{info().ask}</p>
          <For each={[0, 1, 2]}>{(i) => (
            <div class="mt-fact">
              <input aria-label={`Frase ${i + 1}`} maxlength={140} value={facts()[i]} onInput={(e) => { const f = [...facts()]; f[i] = e.currentTarget.value; setFacts(f) }} />
              <label class="check"><input type="radio" name="lie" checked={lie() === i} onChange={() => setLie(i)} /> mentira</label>
            </div>
          )}</For>
          <button class="primary" type="submit" disabled={facts().some((f) => !f.trim())}>{v().myFacts ? 'Atualizar' : 'Enviar'}</button>
        </form>
      </Show>
      <Show when={v().mine || v().myFacts}><p class="hint">Enviado. Dá para trocar até o tempo acabar.</p></Show>
    </section>
  )
}

function Vote(p: P) {
  const v = () => view(p)
  const [tool, setTool] = createSignal<'' | 'merge' | 'reject'>('')
  const [sel, setSel] = createSignal<number[]>([])
  const mySubject = () => v().subject === p.room.you
  const click = (i: number) => {
    if (!tool()) return p.link.act('vote', i)
    if (tool() === 'reject') { p.link.act('reject', [i]); setTool(''); return }
    const s = [...sel(), i]
    if (s.length === 2) { p.link.act('merge', s); setSel([]); setTool('') } else setSel(s)
  }
  return (
    <>
      <Show when={v().kind === 'verdades'}>
        <p class="hint">{mySubject() ? 'São as suas frases: torça para enganarem!' : `Qual é a mentira de ${nameOf(p, v().subject)}?`}</p>
      </Show>
      <Show when={v().kind !== 'verdades'}><p class="hint">{kindInfo[v().kind].rule}</p></Show>
      <Show when={!mySubject()}>
        <div class="mm-vote" role="group" aria-label="Seu voto">
          <For each={v().entries ?? []}>{(c, i) => (
            <button aria-pressed={String(tool() ? sel().includes(i()) : v().vote === i()) as 'true' | 'false'} disabled={!tool() && c.mine} onClick={() => click(i())}>
              <b>{i() + 1}</b> <span>{c.mine ? `(a sua) ${c.text}` : c.text}</span>
            </button>
          )}</For>
        </div>
      </Show>
      <Show when={p.room.control}>
        <div class="g-two">
          <Show when={v().kind !== 'verdades'}>
            <button aria-pressed={String(tool() === 'merge') as 'true' | 'false'} onClick={() => { setTool(tool() === 'merge' ? '' : 'merge'); setSel([]) }}>Juntar iguais</button>
            <Show when={v().kind === 'palavra' || v().kind === 'fato'}>
              <button aria-pressed={String(tool() === 'reject') as 'true' | 'false'} onClick={() => setTool(tool() === 'reject' ? '' : 'reject')}>Recusar cópia</button>
            </Show>
          </Show>
          <button class="g-skip" onClick={() => p.link.act('skip')}>Encerrar a votação</button>
        </div>
        <Show when={tool()}><p class="hint">{tool() === 'merge' ? 'Toque em duas respostas quase iguais (a segunda some e os autores dividem os votos).' : 'Toque na resposta que copiou a verdadeira: ela sai da votação.'} Os votos recomeçam.</p></Show>
      </Show>
    </>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  return (
    <Switch>
      <Match when={v().phase === 'write'}><Write {...p} /></Match>
      <Match when={v().phase === 'vote'}><Vote {...p} /></Match>
      <Match when={true}>
        <div class="g-big">
          <Show when={v().answer}><p>A verdadeira: <b>{v().answer}</b></p></Show>
          <Show when={(v().gained?.[p.room.you ?? ''] ?? 0) > 0} fallback={<p>Nada nesta rodada.</p>}>
            <strong class="g-plus">+{v().gained![p.room.you!]}</strong>
          </Show>
        </div>
      </Match>
    </Switch>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => v().done)
  const info = () => kindInfo[v().kind]
  const best = () => Object.entries(v().gained ?? {}).sort((a, b) => b[1] - a[1])[0]
  return (
    <div class="tv-center mt-tv">
      <Show when={v().phase === 'reveal' && best()}>
        <Spot room={p.room} id={best()![0]} caption={v().kind === 'manchete' || v().kind === 'engracada' ? 'mais engraçado' : 'mentiroso do ano'} stamp={`+${best()![1]}`} tone="green" />
      </Show>
      <Tarja emoji={info().emoji} text={v().phase === 'write' ? `${info().label}: escreva no celular!` : v().phase === 'vote' ? 'Vote no celular!' : 'Resultado'} testid="tv-mentira-title" />
      <Show when={v().kind === 'verdades' && v().subject} fallback={
        <p class="mt-big">{v().kind === 'palavra' || v().kind === 'fato' ? <>{info().ask} <b>{v().prompt}</b></> : <b>{v().prompt}</b>}</p>
      }>
        <p class="mt-big">Qual é a mentira de <b>{nameOf(p, v().subject)}</b>?</p>
      </Show>
      <Show when={v().kind === 'verdades' && v().phase === 'write'}><p class="mt-big">{info().ask}</p></Show>
      <Show when={v().phase !== 'write'} fallback={<p class="muted">Rodada {v().round} de {v().rounds} · {v().done.length} de {p.room.players.length} já escreveram</p>}>
        <ol class="mt-list" data-testid="tv-entries">
          <For each={v().entries ?? []}>{(c, i) => (
            <li class={v().phase === 'reveal' && c.real ? 'real' : ''}>
              <b class="mm-n">{i() + 1}</b>
              <span>{c.text}</span>
              <Show when={v().phase === 'reveal'}>
                <small class="mm-who">{c.real ? (v().kind === 'verdades' ? 'A MENTIRA' : 'VERDADEIRA') : (c.authors ?? []).map((a) => nameOf(p, a)).join(' + ')} · {c.votes ?? 0} {c.votes === 1 ? 'voto' : 'votos'}</small>
                <Show when={c.real}><Stamp text={v().kind === 'verdades' ? 'MENTIRA!' : 'VERDADE!'} tone={v().kind === 'verdades' ? 'red' : 'green'} /></Show>
              </Show>
            </li>
          )}</For>
        </ol>
        <Show when={v().rejected}><p class="muted">{v().rejected} resposta(s) recusada(s) pelo anfitrião.</p></Show>
      </Show>
    </div>
  )
}

export const mentira: GameUI = { Phone, Tv, Options }
