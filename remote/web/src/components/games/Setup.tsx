import { For, Show, createMemo, createSignal } from 'solid-js'
import type { GameDef, GameOpt, RoomState, Seat } from '../../lib/games'
import { lookOf } from '../../lib/games'
import type { RoomLink } from '../../lib/room'
import { notify } from '../../lib/store'
import { CONTINENTS, QS_DECKS, blocker, initialValues, manualColors, manualFaces, modeLabels,  playersRange, problem, saveValues, visible, type OptValues } from '../../lib/setup'
import { levelChoices, wordThemes } from '../../lib/decks'
import { categories } from '../../lib/wordsource'
import { themes as mestreThemes } from '../../lib/mestre'
import { quizIndex } from '../../lib/quizdata'
import { AsyncButton } from '../AsyncButton'
import { Sheet } from '../Sheet'
import { Icon } from '../Icon'

/** Listas que o navegador completa (o agente só diz o nome da lista). */
const [quizCats, setQuizCats] = createSignal<[string, string][] | null>(null)
const sources: Record<string, () => [unknown, string][]> = {
  themes: () => wordThemes,
  levels: () => levelChoices,
  wordcats: () => categories.map((c) => [c.id, c.name]),
  mestre: () => mestreThemes.map((t) => [t.id, t.label]),
  qsdecks: () => QS_DECKS,
  continents: () => CONTINENTS,
  quizcats: () => {
    if (!quizCats()) quizIndex().then((i) => setQuizCats(i.perguntas.map((c) => [c.id, c.nome])), () => setQuizCats([]))
    return quizCats() ?? []
  },
}
const choicesOf = (o: GameOpt): [unknown, string][] => [...(o.source ? sources[o.source]?.() ?? [] : []), ...(o.choices ?? []).map((c) => [c.value, c.label] as [unknown, string])]

function Field(p: { o: GameOpt; v: OptValues; set: (k: string, v: unknown) => void }) {
  const val = () => p.v[p.o.key]
  const [draft, setDraft] = createSignal('')
  const addItem = () => {
    const t = draft().trim()
    const list = (val() as string[]) ?? []
    if (!t) return
    if (p.o.max && list.length >= p.o.max) return notify(`No máximo ${p.o.max}`)
    if (list.some((x) => x.toLowerCase() === t.toLowerCase())) return notify('Já está na lista')
    p.set(p.o.key, [...list, t]); setDraft('')
  }
  switch (p.o.type) {
    case 'toggle':
      return <label class="g-opt-toggle"><input type="checkbox" checked={!!val()} onChange={(e) => p.set(p.o.key, e.currentTarget.checked)} /> {p.o.label}</label>
    case 'line':
      return (
        <label class="field">{p.o.label}
          <input value={(val() as string) ?? ''} maxlength={p.o.max || 60} onInput={(e) => p.set(p.o.key, e.currentTarget.value)} />
        </label>
      )
    case 'text':
      return (
        <label class="field">{p.o.label}
          <textarea rows="5" maxlength={p.o.max || 1500} value={(val() as string) ?? ''} onInput={(e) => p.set(p.o.key, e.currentTarget.value)} />
        </label>
      )
    case 'multi': {
      const list = () => (val() as unknown[]) ?? []
      return (
        <fieldset class="field g-cats"><legend>{p.o.label}</legend>
          <For each={choicesOf(p.o)} fallback={<span class="hint">Carregando…</span>}>{([id, name]) => (
            <label><input type="checkbox" checked={list().includes(id)} onChange={(e) => p.set(p.o.key, e.currentTarget.checked ? [...list(), id] : list().filter((x) => x !== id))} /> {name}</label>
          )}</For>
          <Show when={p.o.help}><span class="hint">{p.o.help}</span></Show>
        </fieldset>
      )
    }
    case 'list':
      return (
        <div class="field">
          <span class="hint">{p.o.label}{p.o.help ? ` — ${p.o.help}` : ''}</span>
          <div class="g-chips">
            <For each={(val() as string[]) ?? []}>{(c) => <button type="button" aria-label={`Tirar ${c}`} onClick={() => p.set(p.o.key, (val() as string[]).filter((x) => x !== c))}>{c} ×</button>}</For>
          </div>
          <form style={{ display: 'flex', gap: '8px' }} onSubmit={(e) => { e.preventDefault(); addItem() }}>
            <input value={draft()} onInput={(e) => setDraft(e.currentTarget.value)} placeholder="Novo item" aria-label={`Nova ${p.o.label.toLowerCase().replace(/s$/, '')}`} maxlength={24} autocomplete="off" style={{ flex: 1, 'min-width': 0 }} />
            <button type="submit" style={{ padding: '0 14px' }}>Incluir</button>
          </form>
        </div>
      )
    default: {
      const list = () => choicesOf(p.o)
      return (
        <label class="field">{p.o.label}
          <select value={String(val())} onChange={(e) => p.set(p.o.key, list().find(([x]) => String(x) === e.currentTarget.value)?.[0])}>
            <For each={list()}>{([v, label]) => <option value={String(v)}>{label}</option>}</For>
          </select>
        </label>
      )
    }
  }
}

/**
 * Opções de um jogo a partir do que ele declara: o básico à vista, com padrões que
 * deixam começar em 1 toque, e o resto em "Opções avançadas" (fechado).
 */
export function OptionsForm(p: { game: GameDef; start: (o: OptValues) => Promise<unknown> | unknown; disabled?: string }) {
  const [v, setV] = createSignal<OptValues>(initialValues(p.game))
  const set = (k: string, x: unknown) => setV((o) => ({ ...o, [k]: x }))
  const shown = (adv: boolean) => (p.game.options ?? []).filter((o) => !!o.advanced === adv && visible(o, v()))
  const field = (o: GameOpt) => <Field o={o} v={v()} set={set} />
  const why = () => p.disabled || problem(p.game, v())
  const go = async () => { saveValues(p.game.id, v()); await p.start(v()) }
  return (
    <div class="g-options" data-testid="options-form">
      <div class="g-two">
        <For each={shown(false).filter((o) => o.type === 'choice')}>{field}</For>
      </div>
      <For each={shown(false).filter((o) => o.type !== 'choice')}>{field}</For>
      <Show when={(p.game.options ?? []).some((o) => o.advanced)}>
        <details class="g-advanced" data-testid="advanced">
          <summary>Opções avançadas</summary>
          <div class="g-two">
            <For each={shown(true).filter((o) => o.type === 'choice')}>{field}</For>
          </div>
          <For each={shown(true).filter((o) => o.type !== 'choice')}>{field}</For>
        </details>
      </Show>
      <span data-tip={why() || undefined} class="g-start-wrap">
        <AsyncButton class="primary" testid="start" run={go} disabled={!!why()}>Começar</AsyncButton>
      </span>
      <Show when={why()}><p class="hint" style={{ margin: 0 }} role="status">{why()}</p></Show>
    </div>
  )
}

/** Modos de jogar aceitos pelo jogo, em selos. */
export function ModeBadges(p: { game: GameDef }) {
  return (
    <ul class="g-modes" aria-label="Modos de jogar">
      <For each={p.game.modes ?? ['own']}>{(m) => <li><span aria-hidden="true">{modeLabels[m]?.icon}</span> {modeLabels[m]?.label}</li>}</For>
    </ul>
  )
}

/**
 * Ficha do jogo (#104): sempre abre, para todos. Descrição, regras, jogadores, modos,
 * exemplos e, para o anfitrião, as opções e o Começar.
 */
export function GameSheet(p: {
  game: GameDef; room: RoomState; onClose: () => void
  start: (o?: unknown) => Promise<unknown> | unknown
  /** Formulário próprio do jogo (jogos sem opções declaradas). */
  custom?: (start: (o: unknown) => void) => unknown
  /** Só leitura (regras durante a partida). */
  readOnly?: boolean
}) {
  const g = () => p.game
  const why = () => blocker(g(), p.room.players)
  return (
    <Sheet title={`${lookOf(g().id).emoji} ${g().name}`} onClose={p.onClose}>
      <div class="g-sheet" data-testid="game-sheet">
        <p style={{ margin: 0 }}>{g().about}</p>
        <p class="hint" style={{ margin: 0 }}>👥 {playersRange(g())}</p>
        <ModeBadges game={g()} />
        <Show when={g().rules?.length}>
          <h3>Regras</h3>
          <ul class="g-rules"><For each={g().rules}>{(r) => <li>{r}</li>}</For></ul>
        </Show>
        <Show when={g().examples?.length}>
          <h3>Exemplo</h3>
          <ul class="g-rules"><For each={g().examples}>{(r) => <li>{r}</li>}</For></ul>
        </Show>
        <Show when={!p.readOnly}><Show when={p.room.control} fallback={<p class="muted" style={{ margin: 0 }}>Só o anfitrião começa a partida.</p>}>
          <Show when={g().options?.length || !p.custom} fallback={
            <Show when={!why()} fallback={<StartBlocked why={why()} />}>{p.custom!((o) => p.start(o)) as never}</Show>
          }>
            <OptionsForm game={g()} start={(o) => p.start(o)} disabled={why()} />
          </Show>
        </Show></Show>
      </div>
    </Sheet>
  )
}

function StartBlocked(p: { why: string }) {
  return (
    <>
      <span data-tip={p.why} class="g-start-wrap"><button class="primary" disabled data-testid="start">Começar</button></span>
      <p class="hint" style={{ margin: 0 }} role="status">{p.why}</p>
    </>
  )
}

/** Anfitrião cadastra quem está sem celular (nome + emoji + cor). */
export function ManualPlayers(p: { link: RoomLink }) {
  const [face, setFace] = createSignal(manualFaces[0])
  const [name, setName] = createSignal('')
  const add = (e: Event) => {
    e.preventDefault()
    const n = name().trim()
    if (!n) return
    const color = manualColors[(p.link.state()?.players.length ?? 0) % manualColors.length]
    p.link.send({ type: 'manual', data: { name: n, emoji: face(), color } })
    setName('')
  }
  return (
    <form class="g-manual" onSubmit={add} data-testid="manual-form">
      <select value={face()} onChange={(e) => setFace(e.currentTarget.value)} aria-label="Emoji">
        <For each={manualFaces}>{(f) => <option value={f}>{f}</option>}</For>
      </select>
      <input value={name()} onInput={(e) => setName(e.currentTarget.value)} placeholder="Nome de quem está sem celular" aria-label="Nome de quem está sem celular" maxlength={16} autocomplete="off" />
      <button type="submit" class="primary">Incluir</button>
    </form>
  )
}

/** Qual celular joga por um jogador sem celular (o anfitrião, por padrão). */
export function HolderPicker(p: { link: RoomLink; id: string }) {
  const s = () => p.link.state()!
  const me = () => s().players.find((x) => x.id === p.id)
  const phones = () => s().players.filter((x) => !x.manual && !x.ai)
  return (
    <select class="g-holder" aria-label={`Celular que joga por ${me()?.name}`} value={me()?.holder ?? ''}
      onChange={(e) => p.link.send({ type: 'seat', id: p.id, data: e.currentTarget.value })}>
      <option value="">📱 do anfitrião</option>
      <For each={phones().filter((x) => x.id !== s().host)}>{(x) => <option value={x.id}>📱 de {x.name}</option>}</For>
    </select>
  )
}

/**
 * Celular revezando: quem segura o celular escolhe por quem joga. Antes de mostrar
 * a tela de outra pessoa, aparece "Vez de Fulano — passe o celular" (esconde segredos).
 */
export function SeatSwitcher(p: { room: RoomState; link: RoomLink; children: (room: RoomState, link: RoomLink) => unknown }) {
  const [seat, setSeat] = createSignal('')
  const [open, setOpen] = createSignal(false)
  const seats = () => p.room.seats ?? []
  const cur = (): Seat | undefined => seats().find((x) => x.id === seat())
  const nameOf = (id: string) => p.room.players.find((x) => x.id === id)
  const choose = (id: string) => { setSeat(id); setOpen(false) }
  const proxied = (id: string): RoomLink => ({
    ...p.link,
    send: (v: object) => (v as { type?: string }).type === 'act' ? p.link.send({ ...v, type: 'as', id }) : p.link.send(v),
    act: (kind: string, data?: unknown) => p.link.send({ type: 'as', id, kind, data }),
  })
  const seatRoom = createMemo(() => {
    const c = cur()
    return c ? { ...p.room, you: c.id, view: c.view, control: false, seats: [] } as RoomState : null
  })
  return (
    <>
      <Show when={seats().length}>
        <div class="seg g-seats" role="group" aria-label="Jogar por">
          <button aria-pressed={String(!cur()) as 'true' | 'false'} onClick={() => choose('')}>📱 Eu</button>
          <For each={seats()}>{(x) => (
            <button aria-pressed={String(seat() === x.id) as 'true' | 'false'} onClick={() => choose(x.id)} data-testid="seat">
              {nameOf(x.id)?.emoji ?? '🙂'} {nameOf(x.id)?.name}
            </button>
          )}</For>
        </div>
      </Show>
      <Show when={seatRoom()} fallback={p.children(p.room, p.link) as never}>{(r) => (
        <Show when={open()} fallback={
          <section class="card g-card g-pass" data-testid="pass-phone">
            <span class="g-pass-emoji" aria-hidden="true">{nameOf(r().you!)?.emoji ?? '🔁'}</span>
            <h2>Vez de {nameOf(r().you!)?.name} — passe o celular</h2>
            <p class="hint">A tela dele fica escondida até ele tocar.</p>
            <button class="primary" onClick={() => setOpen(true)}>Sou {nameOf(r().you!)?.name}, mostrar</button>
          </section>
        }>
          <div class="g-seat-on">
            <div class="g-seat-bar"><b>{nameOf(r().you!)?.emoji} Jogando por {nameOf(r().you!)?.name}</b>
              <button data-tip="Esconder e passar o celular" aria-label="Esconder e passar o celular" onClick={() => setOpen(false)}><Icon name="close" /></button>
            </div>
            {p.children(r(), proxied(r().you!)) as never}
          </div>
        </Show>
      )}</Show>
    </>
  )
}

/**
 * Anfitrião decide na hora (#104): aceita/recusa uma resposta, dá o "chegou mais
 * perto" ou marca o ponto de quem está sem celular. Vale além da checagem automática.
 */
export function HostJudge(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const show = () => s().control && s().phase === 'playing' && (s().game?.judge || s().players.some((x) => x.manual))
  const adjust = (id: string, delta: number, why: string) => p.link.send({ type: 'adjust', id, data: { delta, why } })
  return (
    <Show when={show()}>
      <details class="card g-card g-judge" data-testid="host-judge">
        <summary>⚖️ Anfitrião decide</summary>
        <p class="hint" style={{ margin: 0 }}>Aceite ou recuse uma resposta, ou dê o ponto a quem chegou mais perto. Quem está sem celular é marcado aqui.</p>
        <ul class="g-judge-list">
          <For each={s().players.filter((x) => !x.ai)}>{(x) => (
            <li>
              <span>{x.emoji ?? ''} {x.name} <b>{x.score}</b></span>
              <span class="g-judge-btns">
                <button data-tip={`Aceitar a resposta de ${x.name} (+1)`} aria-label={`Aceitar a resposta de ${x.name}`} onClick={() => adjust(x.id, 1, 'aceita')}>✔️</button>
                <button data-tip={`Recusar a resposta de ${x.name} (−1)`} aria-label={`Recusar a resposta de ${x.name}`} onClick={() => adjust(x.id, -1, 'recusa')}>✖️</button>
                <button data-tip={`${x.name} chegou mais perto (+1)`} aria-label={`${x.name} chegou mais perto`} onClick={() => adjust(x.id, 1, 'perto')}>🎯</button>
              </span>
            </li>
          )}</For>
        </ul>
      </details>
    </Show>
  )
}

