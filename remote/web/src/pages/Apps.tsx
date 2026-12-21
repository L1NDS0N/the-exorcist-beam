import { For, Match, Show, Switch, createSignal, onSettled } from 'solid-js'
import { api, type ManagedApp, type StoreHit } from '../lib/api'
import { me } from '../lib/auth'
import { notify } from '../lib/store'
import { Icon } from '../components/Icon'
import { Exorcism } from './Exorcism'
import { Assistant } from './Assistant'

type Tab = 'installed' | 'store' | 'exorcism' | 'assistant'

/** Apps: instalados (gerenciar), loja F-Droid e exorcismo. */
export function Apps() {
  const [tab, setTab] = createSignal<Tab>((localStorage.getItem('hy300.appsTab') as Tab) || 'installed')
  const go = (t: Tab) => { setTab(t); localStorage.setItem('hy300.appsTab', t) }
  const b = (t: Tab, label: string) => (
    <button aria-pressed={String(tab() === t) as 'true' | 'false'} onClick={() => go(t)}>{label}</button>
  )
  return (
    <>
      <div class="seg" style={{ 'grid-template-columns': 'repeat(4, 1fr)' }} role="group" aria-label="Seção de apps">
        {b('installed', 'Instalados')}{b('store', 'Loja F-Droid')}{b('exorcism', 'Exorcismo')}{b('assistant', 'IA')}
      </div>
      <Switch>
        <Match when={tab() === 'installed'}><Installed /></Match>
        <Match when={tab() === 'store'}><Store /></Match>
        <Match when={tab() === 'exorcism'}><Exorcism /></Match>
        <Match when={tab() === 'assistant'}><Assistant /></Match>
      </Switch>
    </>
  )
}

const actions: { id: string; label: string; ask?: string; danger?: boolean }[] = [
  { id: 'stop', label: 'Forçar parada' },
  { id: 'cache', label: 'Limpar cache' },
  { id: 'data', label: 'Limpar dados', ask: 'Apaga login, configurações e downloads deste app. Continuar?', danger: true },
  { id: 'uninstall', label: 'Desinstalar', ask: 'Desinstalar este app?', danger: true },
]

function Installed() {
  const [list, setList] = createSignal<ManagedApp[] | null>(null)
  const [open, setOpen] = createSignal<string | null>(null)
  const [ver, setVer] = createSignal('')
  const [busy, setBusy] = createSignal(false)
  const admin = () => me()?.role === 'admin'
  const load = () => api.manageApps().then(setList).catch(() => notify('Não deu para listar os apps'))
  onSettled(() => { load() })
  const expand = (a: ManagedApp) => {
    if (open() === a.package) return setOpen(null)
    setOpen(a.package); setVer('')
    api.appVersion(a.package).then((v) => setVer(v.version)).catch(() => {})
  }
  const run = async (a: ManagedApp, act: string, ask?: string) => {
    if (ask && !confirm(`${a.label}: ${ask}`)) return
    setBusy(true)
    try {
      await api.appDo(a.package, act, a.system)
      notify('Feito ✔')
      if (act === 'uninstall' || act === 'disable' || act === 'enable') { setOpen(null); load() }
    } catch (e) { notify((e as Error).message) } finally { setBusy(false) }
  }
  let file!: HTMLInputElement
  const upload = async () => {
    const f = file.files?.[0]
    if (!f) return
    setBusy(true); notify(`Enviando ${f.name}…`)
    try { await api.uploadApk(f); notify(`${f.name} instalado ✔`); load() } catch (e) { notify((e as Error).message) } finally { setBusy(false); file.value = '' }
  }
  return (
    <>
      <Show when={admin()}>
        <section class="card">
          <label class="field">Instalar APK do seu aparelho
            <input ref={file} type="file" accept=".apk,application/vnd.android.package-archive" disabled={busy()} onChange={upload} data-testid="apk-upload" />
          </label>
        </section>
      </Show>
      <Show when={list()} fallback={<p class="muted">Carregando…</p>}>
        <section class="card app-list">
          <For each={list()!}>{(a) => (
            <div class="app-line" data-testid="managed-app">
              <button class="app-head" onClick={() => expand(a)} aria-expanded={String(open() === a.package) as 'true' | 'false'}>
                <img src={`/api/apps/${a.package}/icon`} alt="" width="32" height="32" loading="lazy" onError={(e) => { e.currentTarget.style.visibility = 'hidden' }} />
                <span style={{ flex: 1, 'text-align': 'left' }}>
                  <b>{a.label}</b>{!a.enabled ? ' (desativado)' : ''}
                  <span class="muted" style={{ display: 'block', 'font-size': '11px' }}>{a.package}{a.system ? ' · sistema' : ''}{a.locked ? ' · protegido' : ''}</span>
                </span>
              </button>
              <Show when={open() === a.package}>
                <div class="app-actions">
                  <span class="muted" style={{ 'font-size': '12px' }}>Versão {ver() || '…'}</span>
                  <Show when={admin()} fallback={<span class="muted">Só administradores alteram apps.</span>}>
                    <div class="app-btns">
                      <For each={actions}>{(x) => (
                        <Show when={!a.locked || x.id === 'stop' || x.id === 'cache'}>
                          <button class={x.danger ? 'danger' : ''} disabled={busy()} onClick={() => run(a, x.id, x.ask)}>{x.label}</button>
                        </Show>
                      )}</For>
                      <Show when={!a.locked}>
                        <button disabled={busy()} onClick={() => run(a, a.enabled ? 'disable' : 'enable')}>{a.enabled ? 'Desativar' : 'Reativar'}</button>
                      </Show>
                    </div>
                  </Show>
                </div>
              </Show>
            </div>
          )}</For>
        </section>
      </Show>
    </>
  )
}

function Store() {
  const [hits, setHits] = createSignal<StoreHit[] | null>(null)
  const [busy, setBusy] = createSignal<string | null>(null)
  const admin = () => me()?.role === 'admin'
  let q!: HTMLInputElement
  const search = async (e: Event) => {
    e.preventDefault()
    if (q.value.trim().length < 2) return
    setHits(null); setBusy('search')
    try { setHits(await api.storeSearch(q.value.trim())) } catch (err) { notify((err as Error).message); setHits([]) } finally { setBusy(null) }
  }
  const install = async (h: StoreHit) => {
    if (!confirm(`Instalar ${h.name} do F-Droid no projetor?`)) return
    setBusy(h.package); notify(`Baixando ${h.name} no projetor…`)
    try { const r = await api.storeInstall(h.package); notify(`${h.name} ${r.version} instalado ✔`) } catch (e) { notify((e as Error).message) } finally { setBusy(null) }
  }
  return (
    <>
      <section class="card">
        <form onSubmit={search} style={{ display: 'flex', gap: '8px' }}>
          <input ref={q} placeholder="Buscar no F-Droid (ex.: NewPipe, VLC)" aria-label="Buscar no F-Droid" style={{ flex: 1 }} data-testid="store-q" />
          <button class="primary" type="submit" disabled={busy() === 'search'}><Icon name="search" /></button>
        </form>
        <span class="hint">Apps livres do F-Droid. O projetor baixa e instala sozinho, sem abrir nada na tela.</span>
      </section>
      <Show when={hits()}>
        <section class="card app-list">
          <For each={hits()!} fallback={<p class="muted">Nada encontrado.</p>}>{(h) => (
            <div class="store-hit" data-testid="store-hit">
              <img src={h.icon} alt="" width="40" height="40" loading="lazy" referrerpolicy="no-referrer" />
              <div style={{ flex: 1 }}><b>{h.name}</b><div class="hint">{h.summary}</div></div>
              <Show when={admin()}>
                <button class="primary" disabled={!!busy()} onClick={() => install(h)}>{busy() === h.package ? '…' : 'Instalar'}</button>
              </Show>
            </div>
          )}</For>
        </section>
      </Show>
    </>
  )
}
