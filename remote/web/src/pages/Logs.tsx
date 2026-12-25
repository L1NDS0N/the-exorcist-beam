import { For, Show, createEffect, createSignal, onCleanup, onSettled } from 'solid-js'
import { AsyncButton } from '../components/AsyncButton'
import { CardHead } from '../components/CardHead'
import { Empty } from '../components/Empty'
import { append, appsIn, filterLogs, levels, toText, type LogLine } from '../lib/logs'
import { openSocket, type Socket } from '../lib/socket'

const maxShown = 500

/** Logs do sistema (logcat) ao vivo. O logcat só roda no projetor com esta tela aberta e visível. */
export function Logs() {
  const [level, setLevel] = createSignal('I')
  const [lines, setLines] = createSignal<LogLine[]>([])
  const [frozen, setFrozen] = createSignal<LogLine[] | null>(null) // pausado: a tela para, as linhas seguem chegando
  const [on, setOn] = createSignal(false)
  const [app, setApp] = createSignal('')
  const [q, setQ] = createSignal('')
  const shown = () => filterLogs(frozen() ?? lines(), app(), q())

  let sock: Socket | null = null
  let last = '' // hora da última linha, para retomar dali
  let resumed = false
  const stop = () => { sock?.stop(); sock = null; setOn(false) }
  const start = (lv: string) => {
    stop()
    sock = openSocket(() => `/api/admin/logs?${new URLSearchParams({ level: lv, since: last })}`, {
      open: () => { resumed = last !== ''; setOn(true) },
      down: () => { setOn(false) },
      message: (d) => {
        const batch = d as LogLine[]
        const again = resumed
        resumed = false
        last = batch.at(-1)!.t
        setLines((l) => append(l, batch, again))
      },
    })
  }
  const pickLevel = (lv: string) => {
    setLevel(lv)
    last = ''
    setLines([])
    setFrozen(null)
    start(lv)
  }
  const onVis = () => { if (document.visibilityState === 'visible') start(level()); else stop() }
  onSettled(() => { start(level()); document.addEventListener('visibilitychange', onVis) })
  onCleanup(() => { document.removeEventListener('visibilitychange', onVis); sock?.stop() })

  // acompanha o fim da lista, a não ser que a pessoa tenha rolado para cima
  let box!: HTMLDivElement
  let follow = true
  createEffect(shown, () => { if (box && follow) box.scrollTop = box.scrollHeight })

  const download = () => {
    const url = URL.createObjectURL(new Blob([toText(shown())], { type: 'text/plain' }))
    const a = document.createElement('a')
    a.href = url
    a.download = `projetor-${new Date().toISOString().slice(0, 19).replace(/[T:]/g, '-')}.log`
    a.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  }

  return (
    <section class="card" data-testid="logs">
      <CardHead title="Logs do sistema" info="O que o Android e os apps registram, ao vivo. O projetor só lê os logs enquanto esta tela está aberta. Pausar segura a lista para você ler; o download leva as linhas filtradas." />
      <div class="app-toolbar">
        <input type="search" placeholder="Filtrar por tag ou texto" aria-label="Filtrar por tag ou texto" value={q()} onInput={(e) => setQ(e.currentTarget.value)} />
        <select aria-label="Nível" value={level()} onChange={(e) => pickLevel(e.currentTarget.value)}>
          <For each={levels}>{(l) => <option value={l[0]}>{l[1]}</option>}</For>
        </select>
        <select aria-label="App" value={app()} onChange={(e) => setApp(e.currentTarget.value)}>
          <option value="">Todos os apps</option>
          <For each={appsIn(lines())}>{(a) => <option value={a}>{a}</option>}</For>
        </select>
        <button onClick={() => setFrozen(frozen() ? null : lines())} aria-pressed={String(!!frozen()) as 'true' | 'false'}>{frozen() ? 'Continuar' : 'Pausar'}</button>
        <AsyncButton disabled={!shown().length} run={download}>Baixar</AsyncButton>
      </div>
      <p class="hint" role="status">
        {frozen() ? 'Pausado' : on() ? 'Ao vivo' : 'Conectando aos logs do projetor…'} · {shown().length} linha(s){shown().length > maxShown ? `, as últimas ${maxShown} na tela` : ''}
      </p>
      <div class="log" ref={box} tabindex={0} role="region" aria-label="Linhas do log" data-testid="log-lines"
        onScroll={() => { follow = box.scrollHeight - box.scrollTop - box.clientHeight < 40 }}>
        <Show when={shown().length} fallback={<Empty icon="search" text="Nenhuma linha com esses filtros" />}>
          <For each={shown().slice(-maxShown)}>{(l) => (
            <div class={`log-line lv-${l.lv}`}><span class="muted">{l.t.slice(6)}</span> <b>{l.lv} {l.tag}</b> {l.msg} <span class="muted">{l.app}</span></div>
          )}</For>
        </Show>
      </div>
    </section>
  )
}
