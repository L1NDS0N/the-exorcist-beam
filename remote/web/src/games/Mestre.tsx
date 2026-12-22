import { For, Show, createEffect, createSignal, onCleanup } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { loadConfig } from '../lib/assistant'
import { narrate, themes, type MestreView } from '../lib/mestre'
import { notify } from '../lib/store'
import { Icon } from '../components/Icon'
import type { GameUI } from '.'
import { Tarja, useAnswered } from '../components/games/Telao'

type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as MestreView
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''

const SAVED = 'hy300.mestre'
function Options(p: { start: (o: unknown) => void }) {
  let saved = { theme: 'castelo', chapters: 4, seconds: 60 }
  try { saved = { ...saved, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* padrão */ }
  const [o, setO] = createSignal(saved)
  const ai = !!loadConfig()
  return (
    <div class="g-options">
      <label class="field">Aventura
        <select value={saved.theme} onChange={(e) => setO((x) => ({ ...x, theme: e.currentTarget.value }))}>
          <For each={themes}>{(t) => <option value={t.id}>{t.label}</option>}</For>
        </select>
      </label>
      <div class="g-two">
        <label class="field">Capítulos
          <select value={String(saved.chapters)} onChange={(e) => setO((x) => ({ ...x, chapters: Number(e.currentTarget.value) }))}>
            <For each={[2, 3, 4, 5, 6]}>{(n) => <option value={String(n)}>{n}</option>}</For>
          </select>
        </label>
        <label class="field">Tempo para agir
          <select value={String(saved.seconds)} onChange={(e) => setO((x) => ({ ...x, seconds: Number(e.currentTarget.value) }))}>
            <For each={[30, 60, 90, 120]}>{(n) => <option value={String(n)}>{n} s</option>}</For>
          </select>
        </label>
      </div>
      <p class="hint" style={{ margin: 0 }}>{ai
        ? 'A IA configurada neste navegador (Assistente) narra; a chave não sai daqui. Cada um escolhe ou escreve a ação no celular, e a IA dá até 3 pontos pelas mais criativas.'
        : 'Sem IA configurada neste navegador: você narra à mão (ou configure no Assistente). Se ninguém narrar a tempo, entra um narrador de reserva.'}</p>
      <button class="primary" onClick={() => { localStorage.setItem(SAVED, JSON.stringify(o())); p.start(o()) }}>Começar</button>
    </div>
  )
}

/** No navegador de quem controla a sala: pede a narração à IA quando o projetor espera. */
function useNarrator(p: P) {
  const [busy, setBusy] = createSignal(false)
  let done = ''
  let alive = true
  onCleanup(() => { alive = false })
  const key = () => (p.room.control && view(p)?.phase === 'narrate' ? `${view(p).chapter}:${view(p).story?.length ?? 0}:${view(p).final}` : '')
  const run = async (k: string) => {
    if (!k || k === done || !loadConfig()) return
    done = k
    setBusy(true)
    try {
      const n = await narrate(view(p), (id) => nameOf(p, id))
      if (alive && n && key() === k) p.link.act('narrate', n)
      else if (alive && !n) notify('A IA não narrou; narre à mão ou espere o narrador de reserva.')
    } catch (e) {
      notify(`IA: ${(e as Error).message.slice(0, 120)}`)
    }
    setBusy(false)
  }
  createEffect(key, (k) => { void run(k) })
  return busy
}

function Manual(p: P) {
  let text!: HTMLTextAreaElement
  let opts!: HTMLInputElement
  const send = (e: Event) => {
    e.preventDefault()
    p.link.act('narrate', { text: text.value, options: opts.value.split(';').map((s) => s.trim()).filter(Boolean), points: {} })
  }
  return (
    <form class="card g-write mg-manual" onSubmit={send}>
      <span class="hint">Narrar à mão</span>
      <textarea ref={text} rows={4} aria-label="Narração" placeholder="O que acontece agora?" />
      <Show when={!view(p).final}><input ref={opts} aria-label="Opções" placeholder="Opções separadas por ; (2 a 4)" /></Show>
      <button class="primary" type="submit">Narrar</button>
    </form>
  )
}

function Story(p: P & { tv?: boolean }) {
  const story = () => view(p).story ?? []
  return (
    <div class={`mg-story ${p.tv ? 'tv' : ''}`} data-testid="mg-story">
      <For each={p.tv ? story().slice(-2) : story().slice(-1)}>{(s, i) => <p class={i() === (p.tv ? Math.min(story().length, 2) : 1) - 1 ? 'now' : 'old'}>{s}</p>}</For>
    </div>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const busy = useNarrator(p)
  const mine = () => v().acts?.find((a) => a.who === p.room.you)
  const me = () => p.room.players.find((x) => x.id === p.room.you)
  let box!: HTMLInputElement
  const write = (e: Event) => { e.preventDefault(); if (box.value.trim()) { p.link.act('action', { text: box.value }); box.value = '' } }
  return (
    <>
      <p class="hint">Capítulo {v().chapter} de {v().chapters} · {v().setting}</p>
      <Show when={v().story?.length}><section class="card"><Story {...p} /></section></Show>
      <Show when={v().phase === 'narrate'}>
        <p class="nv-status"><Show when={busy()}><span class="nv-spin"><Icon name="loader" /></span> </Show>O mestre está narrando… 📜</p>
        <Show when={p.room.control && !busy()}><Manual {...p} /></Show>
      </Show>
      <Show when={v().phase === 'act' && !me()?.ai}>
        <section class="card">
          <span class="hint">{mine() ? `Você vai: ${mine()!.text} (pode trocar)` : 'O que você faz?'}</span>
          <div class="mg-opts">
            <For each={v().options ?? []}>{(o, i) => <button class="opt" aria-pressed={(mine()?.text === o) ? 'true' : 'false'} onClick={() => p.link.act('action', { choice: i() })}>{o}</button>}</For>
          </div>
          <form class="g-write" onSubmit={write}>
            <input ref={box} maxlength={120} aria-label="Sua ação" placeholder="Ou escreva a sua ação" autocomplete="off" enterkeyhint="send" />
            <button type="submit">Fazer</button>
          </form>
        </section>
        <Show when={p.room.control}><button class="g-skip" onClick={() => p.link.act('skip')}>Não esperar mais</button></Show>
      </Show>
      <Show when={v().phase === 'epilogue'}><p class="nv-status">Fim da aventura! 🎉</p></Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => (v().phase === 'act' ? (v().acts ?? []).map((a) => a.who) : undefined))
  return (
    <div class="tv-center mg-tv">
      <p class="muted">📜 Capítulo {v().chapter} de {v().chapters} · {v().setting}</p>
      <Show when={v().story?.length} fallback={<Tarja emoji="🧙" text="O mestre prepara a aventura…" />}>
        <Story {...p} tv />
      </Show>
      <Show when={v().phase === 'narrate' && v().story?.length}><p class="muted">🧙 O mestre está pensando…</p></Show>
      <Show when={v().phase === 'act'}>
        <ol class="mg-opts tv"><For each={v().options ?? []}>{(o) => <li>{o}</li>}</For></ol>
      </Show>
      <ul class="bb-words">
        <For each={v().phase === 'act' ? (v().acts ?? []) : (v().last ?? [])}>{(a) => <li>{nameOf(p, a.who)}: <b>{a.text}</b>{a.pts ? ` ⭐${a.pts}` : ''}</li>}</For>
      </ul>
    </div>
  )
}

export const mestre: GameUI = { Phone, Tv, Options }
