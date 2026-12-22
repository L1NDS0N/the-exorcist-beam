import { For, Show, createMemo, createSignal, onCleanup, onSettled } from 'solid-js'
import { api, type Settings } from '../lib/api'
import { appNames, clear, count, read, save, sync } from '../lib/telemetrydb'
import {
  buckets, customRange, dayLabel, fromJSON, heatAfterHour, lightHeat, pan, presetRange, ramDrops, slice, timeLabel, toCSV, toJSON, usage, zoom,
  type Preset, type Range, type Sample,
} from '../lib/telemetry'
import { duration } from '../lib/format'
import { notify } from '../lib/store'
import { AsyncButton } from '../components/AsyncButton'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { LightHeatmap } from '../components/LightHeatmap'
import { PageSkeleton } from '../components/Lazy'
import { TimeChart } from '../components/TimeChart'
import { ScreenTime, WhoUsed } from '../components/ScreenTime'

const POINTS = 120
const C = { avg: '#338ced', max: '#e76624', ram: '#00a888', swap: '#d28e05', cpu: '#9887ef' }
const presets: [Preset, string][] = [['today', 'Hoje'], ['week', '7 dias'], ['month', '30 dias']]
const nowSec = () => Date.now() / 1000

/** Histórico de telemetria (issue #14): tudo é lido e calculado neste navegador. */
export function History() {
  const [mode, setMode] = createSignal<Preset | 'dates' | null>('today')
  const [range, setRange] = createSignal<Range>(presetRange('today', new Date()))
  // resumos pesados e leitura do banco esperam o dedo parar
  const [calm, setCalm] = createSignal<Range>(presetRange('today', new Date()))
  const [data, setData] = createSignal<{ r: Range; list: Sample[] } | null>(null)
  const [total, setTotal] = createSignal<number | null>(null)
  const [names, setNames] = createSignal<Record<string, string>>({})
  const [cfg, setCfg] = createSignal<Settings | null>(null)
  const [offline, setOffline] = createSignal(false)
  const [failed, setFailed] = createSignal(false)

  let timer: number | undefined
  let want = presetRange('today', new Date())
  const load = async (force = false) => {
    const d = data()
    if (!force && d && want.from >= d.r.from && want.to <= d.r.to) return
    const pad = want.to - want.from, r = { from: want.from - pad, to: want.to + pad }
    try {
      const [list, n] = await Promise.all([read(r), count()])
      setData({ r, list })
      setTotal(n)
    } catch { setFailed(true) }
  }
  const show = (r: Range, m: Preset | 'dates' | null) => {
    want = r
    setMode(m)
    setRange(r)
    clearTimeout(timer)
    timer = window.setTimeout(() => { setCalm(r); load() }, m ? 0 : 250)
  }
  const free = (r: Range) => show(r, null)
  const refresh = async () => {
    try {
      const n = await sync()
      setOffline(false)
      if (!n) return
    } catch { setOffline(true); return }
    const m = mode()
    if (m && m !== 'dates') { want = presetRange(m, new Date()); setRange(want); setCalm(want) }
    await load(true)
  }
  onSettled(() => {
    load().then(refresh)
    appNames().then(setNames).catch(() => {})
    api.settings().then((v) => setCfg(v)).catch(() => {})
  })
  const poll = window.setInterval(() => { if (document.visibilityState === 'visible') refresh() }, 60_000)
  onCleanup(() => { clearInterval(poll); clearTimeout(timer) })

  const view = createMemo(() => buckets(slice(data()?.list ?? [], range()), range(), POINTS))
  const picked = createMemo(() => slice(data()?.list ?? [], calm()))
  const heat = createMemo(() => lightHeat(picked()))
  const limit = () => cfg()?.thermal.limitC

  let from!: HTMLInputElement, to!: HTMLInputElement
  const dates = () => { const r = customRange(from.value, to.value); if (r) show(r, 'dates') }
  const start = async () => {
    const v = await api.settings()
    setCfg(await api.saveSettings({ ...v, telemetry: { ...v.telemetry, enabled: true } }))
    notify('Gravação ligada')
    window.setTimeout(refresh, 1500)
  }

  return (
    <Show when={!failed()} fallback={<section class="card" role="alert"><h2>Este navegador não deixou abrir o histórico</h2><p class="hint">Janelas anônimas e navegadores sem espaço livre bloqueiam o armazenamento. Abra o painel numa janela normal.</p></section>}>
      <Show when={total() !== null} fallback={<PageSkeleton />}>
        <Show when={cfg() && !cfg()!.telemetry.enabled}>
          <section class="card" data-testid="telemetry-off">
            <h2>A gravação está desligada</h2>
            <p class="hint" style={{ margin: 0 }}>Ligada, o projetor anota temperatura, memória, luz e apps, e o histórico fica só neste navegador. O intervalo se ajusta em Config, aba Projetor.</p>
            <AsyncButton class="primary" testid="telemetry-start" run={() => start().catch((e: Error) => notify(e.message))}>Ligar gravação</AsyncButton>
          </section>
        </Show>
        <Show when={offline()}><p class="hint" role="status" style={{ margin: 0 }}>Sem falar com o projetor. Mostrando o que já está neste aparelho.</p></Show>
        <Show when={total()! > 0} fallback={<Show when={cfg()?.telemetry.enabled}><section class="card"><p class="muted" style={{ margin: 0 }}>Gravando. Os primeiros dados aparecem aqui em até {cfg()!.telemetry.seconds} s.</p></section></Show>}>
          <div class="seg tl-period" role="group" aria-label="Período">
            <For each={presets}>{([id, label]) => <button aria-pressed={String(mode() === id) as 'true' | 'false'} onClick={() => show(presetRange(id, new Date()), id)}>{label}</button>}</For>
            <button aria-pressed={String(mode() === 'dates') as 'true' | 'false'} onClick={() => setMode('dates')}>Datas</button>
          </div>
          <Show when={mode() === 'dates'}>
            <div class="g-two">
              <label class="field">De<input ref={from} type="date" onChange={dates} /></label>
              <label class="field">Até<input ref={to} type="date" onChange={dates} /></label>
            </div>
          </Show>
          <div class="tl-bar">
            <span class="muted" data-testid="range-label">{dayLabel(range().from)} {timeLabel(range().from)} a {dayLabel(range().to)} {timeLabel(range().to)}</span>
            <button class="icon-btn" data-tip="Voltar no tempo" aria-label="Voltar no tempo" onClick={() => free(pan(range(), -(range().to - range().from) / 2, nowSec()))}><Icon name="left" /></button>
            <button class="icon-btn" data-tip="Avançar no tempo" aria-label="Avançar no tempo" onClick={() => free(pan(range(), (range().to - range().from) / 2, nowSec()))}><Icon name="right" /></button>
            <button class="icon-btn" data-tip="Afastar" aria-label="Afastar" onClick={() => free(zoom(range(), 2, (range().from + range().to) / 2))}><Icon name="zoomOut" /></button>
            <button class="icon-btn" data-tip="Aproximar" aria-label="Aproximar" onClick={() => free(zoom(range(), 0.5, (range().from + range().to) / 2))}><Icon name="zoomIn" /></button>
          </div>
          <Show when={!picked().length}><p class="muted" data-testid="empty-range" role="status" style={{ margin: 0 }}>Nada gravado neste período.</p></Show>
          <div class="tl-grid">
            <TimeChart title="Temperatura" unit="°C" testid="chart-temp" range={range()} setRange={free} include={limit() ? [limit()!] : []}
              info="Sensor mais quente do projetor. Arraste o gráfico para mudar o período e use a pinça, ou Ctrl e a roda do mouse, para aproximar."
              limit={limit() ? { value: limit()!, label: 'Alerta' } : undefined}
              lines={[{ label: 'Máxima', color: C.max, vals: view().map((b) => b.max) }, { label: 'Média', color: C.avg, vals: view().map((b) => b.avg) }]} />
            <TimeChart title="Memória" unit="MB" testid="chart-ram" range={range()} setRange={free} include={[0]}
              info="RAM livre e swap usada. Swap alta com pouca RAM livre deixa o projetor lento."
              lines={[{ label: 'RAM livre', color: C.ram, vals: view().map((b) => b.ram) }, { label: 'Swap usada', color: C.swap, vals: view().map((b) => b.swap) }]} />
            <TimeChart title="Processador" unit="%" testid="chart-cpu" range={range()} setRange={free} include={[0, 100]}
              info="Uso médio da CPU no período de cada ponto."
              lines={[{ label: 'CPU', color: C.cpu, vals: view().map((b) => b.cpu) }]} />
            <ScreenTime list={picked()} range={calm()} />
            <LightHeatmap heat={heat()} />
            <AppUsage list={picked()} names={names()} />
            <WhoUsed list={picked()} />
            <Findings list={picked()} names={names()} />
          </div>
        </Show>
        <YourData total={total()!} changed={() => load(true)} />
      </Show>
    </Show>
  )
}

const medidas = (n: number) => `${n.toLocaleString('pt-BR')} ${n === 1 ? 'medida' : 'medidas'}`
const label = (names: Record<string, string>, pkg: string) => names[pkg] ?? pkg

function AppUsage(p: { list: Sample[]; names: Record<string, string> }) {
  const rows = createMemo(() => {
    const u = usage(p.list)
    const rest = u.slice(8).reduce((a, x) => a + x.sec, 0)
    return [...u.slice(0, 8).map((x) => ({ name: label(p.names, x.app), sec: x.sec })), ...(rest ? [{ name: 'Outros', sec: rest }] : [])]
  })
  const top = () => Math.max(1, ...rows().map((r) => r.sec))
  return (
    <section class="card" data-testid="app-usage">
      <CardHead title="Uso por app" info="Tempo com o app na frente e a luz acesa." />
      <For each={rows()} fallback={<p class="muted" style={{ margin: 0 }}>Nenhum app aberto com a luz acesa neste período.</p>}>
        {(r) => (
          <div>
            <div class="kv"><span>{r.name}</span><span>{duration(r.sec)}</span></div>
            <div class="bar"><i style={{ width: `${(100 * r.sec) / top()}%`, background: C.avg }} /></div>
          </div>
        )}
      </For>
    </section>
  )
}

function Findings(p: { list: Sample[]; names: Record<string, string> }) {
  const heat = createMemo(() => heatAfterHour(p.list))
  const drops = createMemo(() => ramDrops(p.list).slice(0, 3))
  const br = (v: number) => Math.abs(v).toLocaleString('pt-BR', { maximumFractionDigits: 1 })
  return (
    <section class="card" data-testid="findings">
      <CardHead title="O que os dados mostram" info="Médias do período escolhido. Mostram o que acontece junto, não a causa." />
      <Show when={heat() || drops().length} fallback={<p class="muted" style={{ margin: 0 }}>Ainda não há dados suficientes: precisa de 1 h de vídeo seguida, ou de um app aberto pelo menos 3 vezes.</p>}>
        <Show when={heat()}>
          {(h) => <p style={{ margin: 0 }}>Depois de 1 h de vídeo, a temperatura {h().delta >= 0 ? 'sobe' : 'cai'} <b>{br(h().delta)} °C</b> em média <span class="muted">({h().n} {h().n === 1 ? 'sessão' : 'sessões'})</span></p>}
        </Show>
        <For each={drops()}>
          {(d) => <p style={{ margin: 0 }}>Quando {label(p.names, d.app)} abre, a RAM livre cai <b>{Math.round(d.drop)} MB</b> em média <span class="muted">({d.n} aberturas)</span></p>}
        </For>
      </Show>
    </section>
  )
}

function YourData(p: { total: number; changed: () => Promise<void> }) {
  let file!: HTMLInputElement
  const download = async (kind: 'csv' | 'json') => {
    const l = await read()
    const url = URL.createObjectURL(new Blob([kind === 'csv' ? toCSV(l) : toJSON(l)], { type: kind === 'csv' ? 'text/csv' : 'application/json' }))
    const a = Object.assign(document.createElement('a'), { href: url, download: `projetor-telemetria.${kind}` })
    a.click()
    setTimeout(() => URL.revokeObjectURL(url), 10_000)
  }
  const load = async () => {
    const f = file.files?.[0]
    if (!f) return
    try {
      const l = fromJSON(await f.text())
      await save(l)
      await p.changed()
      notify(`Importação pronta: ${medidas(l.length)}`)
    } catch (e) { notify((e as Error).message) }
    file.value = ''
  }
  const wipe = async () => {
    if (!confirm('Apagar o histórico guardado neste navegador? Isso não pode ser desfeito.')) return
    await clear()
    await p.changed()
    notify('Histórico apagado')
  }
  return (
    <section class="card" data-testid="your-data">
      <CardHead title="Seus dados" info="O histórico fica só neste navegador. Para levar a outro aparelho, exporte em JSON aqui e importe lá. O CSV abre em planilhas." />
      <p class="hint" style={{ margin: 0 }}>{medidas(p.total)} neste navegador.</p>
      <div class="app-btns">
        <AsyncButton disabled={!p.total} run={() => download('csv')}><Icon name="download" /> CSV</AsyncButton>
        <AsyncButton disabled={!p.total} run={() => download('json')}><Icon name="download" /> JSON</AsyncButton>
        <button class="with-icon" onClick={() => file.click()}><Icon name="upload" /> Importar</button>
        <AsyncButton class="danger" disabled={!p.total} run={wipe}><Icon name="trash" /> Apagar</AsyncButton>
      </div>
      <input ref={file} type="file" accept="application/json,.json" hidden aria-label="Arquivo do histórico" data-testid="import-file" onChange={load} />
    </section>
  )
}
