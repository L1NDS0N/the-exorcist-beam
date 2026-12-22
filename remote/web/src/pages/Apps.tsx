import { For, Match, Show, Switch, createMemo, createSignal } from 'solid-js'
import { api, type ManagedApp, type StoreHit } from '../lib/api'
import { me } from '../lib/auth'
import { notify } from '../lib/store'
import { useSWR } from '../lib/swr'
import { Icon } from '../components/Icon'
import { AsyncButton, Spinner } from '../components/AsyncButton'
import { Exorcism } from './Exorcism'
import { Assistant } from './Assistant'

type Tab = 'installed' | 'store' | 'exorcism' | 'assistant'

/** Apps: instalados (gerenciar), loja F-Droid, exorcismo e IA. */
export function Apps() {
  const [tab, setTab] = createSignal<Tab>((localStorage.getItem('hy300.appsTab') as Tab) || 'installed')
  const go = (t: Tab) => { setTab(t); localStorage.setItem('hy300.appsTab', t) }
  const b = (t: Tab, label: string, tip: string) => (
    <button aria-pressed={String(tab() === t) as 'true' | 'false'} onClick={() => go(t)} data-tip={tip}>{label}</button>
  )
  return (
    <>
      <div class="seg" style={{ 'grid-template-columns': 'repeat(4, 1fr)' }} role="group" aria-label="Seção de apps">
        {b('installed', 'Instalados', 'Gerenciar os apps do projetor')}
        {b('store', 'Loja F-Droid', 'Buscar e instalar apps livres')}
        {b('exorcism', 'Exorcismo', 'Desativar malware e bloatware conhecidos')}
        {b('assistant', 'IA', 'Assistente que diagnostica o projetor')}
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

const actions: { id: string; label: string; tip: string; ask?: string; danger?: boolean }[] = [
  { id: 'stop', label: 'Forçar parada', tip: 'Fecha o app agora (ele pode abrir de novo depois)' },
  { id: 'cache', label: 'Limpar cache', tip: 'Apaga arquivos temporários; não perde login nem configurações' },
  { id: 'data', label: 'Limpar dados', tip: 'Apaga login, configurações e downloads do app', ask: 'Apaga login, configurações e downloads deste app. Continuar?', danger: true },
  { id: 'uninstall', label: 'Desinstalar', tip: 'Remove o app do projetor', ask: 'Desinstalar este app?', danger: true },
]

const iconUrl = (pkg: string) => `/api/apps/${pkg}/icon`

function AppIcon(p: { pkg: string; size: number }) {
  return (
    <span class="app-ic" style={{ width: `${p.size}px`, height: `${p.size}px` }}>
      <img src={iconUrl(p.pkg)} alt="" width={p.size} height={p.size} loading="lazy" onError={(e) => { e.currentTarget.style.visibility = 'hidden' }} />
    </span>
  )
}

function SkeletonGrid(p: { n: number }) {
  return (
    <div class="app-grid" aria-busy="true" aria-label="Carregando">
      <For each={Array.from({ length: p.n }, (_, i) => i)}>{() => (
        <div class="app-tile skeleton"><span class="sk sk-ic" /><span class="sk sk-line" /><span class="sk sk-line short" /></div>
      )}</For>
    </div>
  )
}

function Installed() {
  const apps = useSWR('apps.manage', api.manageApps)
  const [open, setOpen] = createSignal<string | null>(null)
  const [ver, setVer] = createSignal('')
  const [system, setSystem] = createSignal(false)
  const [q, setQ] = createSignal('')
  const admin = () => me()?.role === 'admin'
  const list = createMemo(() => (apps.data() ?? [])
    .filter((a) => (system() ? a.system : !a.system || !a.enabled))
    .filter((a) => !q() || `${a.label} ${a.package}`.toLowerCase().includes(q().toLowerCase())))
  const selected = () => apps.data()?.find((a) => a.package === open())
  const pick = (a: ManagedApp) => {
    if (open() === a.package) return setOpen(null)
    setOpen(a.package); setVer('')
    api.appVersion(a.package).then((v) => setVer(v.version)).catch(() => {})
  }
  const run = async (a: ManagedApp, act: string, ask?: string) => {
    if (ask && !confirm(`${a.label}: ${ask}`)) return
    try {
      await api.appDo(a.package, act, a.system)
      notify('Feito ✔')
      if (act === 'uninstall' || act === 'disable' || act === 'enable') { setOpen(null); await apps.revalidate() }
    } catch (e) { notify((e as Error).message) }
  }
  let file!: HTMLInputElement
  const [uploading, setUploading] = createSignal('')
  const upload = async () => {
    const f = file.files?.[0]
    if (!f) return
    setUploading(f.name)
    try { await api.uploadApk(f); notify(`${f.name} instalado ✔`); await apps.revalidate() } catch (e) { notify((e as Error).message) } finally { setUploading(''); file.value = '' }
  }
  return (
    <>
      <section class="card">
        <div class="app-toolbar">
          <input type="search" placeholder="Buscar app" aria-label="Buscar app" value={q()} onInput={(e) => setQ(e.currentTarget.value)} />
          <div class="seg" role="group" aria-label="Tipo de app">
            <button aria-pressed={String(!system()) as 'true' | 'false'} onClick={() => setSystem(false)} data-tip="Apps que você instalou e os desativados">Meus apps</button>
            <button aria-pressed={String(system()) as 'true' | 'false'} onClick={() => setSystem(true)} data-tip="Apps que vieram com o projetor">Sistema</button>
          </div>
          <Show when={admin()}>
            <label class={uploading() ? 'drop compact busy' : 'drop compact'} data-tip="Instalar um arquivo .apk deste aparelho no projetor">
              {uploading() ? <Spinner /> : <Icon name="upload" />}
              <span>{uploading() ? `Instalando ${uploading()}…` : 'Instalar APK'}</span>
              <input ref={file} type="file" accept=".apk,application/vnd.android.package-archive" disabled={!!uploading()} onChange={upload} data-testid="apk-upload" />
            </label>
          </Show>
        </div>
      </section>

      <Show when={selected()}>
        {(a) => (
          <section class="card app-detail">
            <div class="card-head">
              <div class="app-detail-head">
                <AppIcon pkg={a().package} size={48} />
                <div>
                  <h2>{a().label}</h2>
                  <span class="hint">{a().package} · versão {ver() || '…'}{a().system ? ' · sistema' : ''}{a().locked ? ' · protegido' : ''}</span>
                </div>
              </div>
              <button class="icon-btn" aria-label="Fechar detalhes" data-tip="Fechar detalhes" onClick={() => setOpen(null)}><Icon name="close" /></button>
            </div>
            <Show when={admin()} fallback={<span class="hint">Só administradores alteram apps.</span>}>
              <div class="app-btns">
                <For each={actions}>{(x) => (
                  <Show when={!a().locked || x.id === 'stop' || x.id === 'cache'}>
                    <AsyncButton class={x.danger ? 'danger' : ''} tip={x.tip} run={() => run(a(), x.id, x.ask)}>{x.label}</AsyncButton>
                  </Show>
                )}</For>
                <Show when={!a().locked}>
                  <AsyncButton tip={a().enabled ? 'Desliga o app sem desinstalar (reversível)' : 'Liga o app de novo'} run={() => run(a(), a().enabled ? 'disable' : 'enable')}>
                    {a().enabled ? 'Desativar' : 'Reativar'}
                  </AsyncButton>
                </Show>
              </div>
            </Show>
          </section>
        )}
      </Show>

      <Show when={apps.data()} fallback={<SkeletonGrid n={12} />}>
        <div class="app-grid">
          <For each={list()} fallback={<p class="muted">Nenhum app aqui.</p>}>{(a) => (
            <button class={open() === a.package ? 'app-tile on' : 'app-tile'} onClick={() => pick(a)} data-testid="managed-app"
              data-tip={`${a.label} (${a.package})`} aria-label={`${a.label}, ${a.package}`}>
              <AppIcon pkg={a.package} size={44} />
              <span class="app-name">{a.label}</span>
              <span class="app-pkg">{a.package}</span>
              <Show when={!a.enabled || a.locked}>
                <span class={!a.enabled ? 'badge off' : 'badge'}>{!a.enabled ? 'desativado' : 'protegido'}</span>
              </Show>
            </button>
          )}</For>
        </div>
      </Show>
    </>
  )
}

function Store() {
  const [hits, setHits] = createSignal<StoreHit[] | null>(null)
  const [searching, setSearching] = createSignal(false)
  const admin = () => me()?.role === 'admin'
  let q!: HTMLInputElement
  const search = async (e: Event) => {
    e.preventDefault()
    if (q.value.trim().length < 2) return
    setSearching(true)
    try { setHits(await api.storeSearch(q.value.trim())) } catch (err) { notify((err as Error).message); setHits([]) } finally { setSearching(false) }
  }
  const install = async (h: StoreHit) => {
    if (!confirm(`Instalar ${h.name} do F-Droid no projetor?`)) return
    try { const r = await api.storeInstall(h.package); notify(`${h.name} ${r.version} instalado ✔`) } catch (e) { notify((e as Error).message) }
  }
  return (
    <>
      <section class="card">
        <div class="card-head">
          <h2>Loja F-Droid</h2>
          <span class="info" tabindex="0" aria-label="Sobre a loja" data-tip="Apps livres e sem anúncios do F-Droid. O projetor baixa e instala sozinho, sem abrir nada na tela.">i</span>
        </div>
        <form onSubmit={search} class="link-row">
          <input ref={q} type="search" placeholder="Buscar (ex.: NewPipe, VLC)" aria-label="Buscar no F-Droid" data-testid="store-q" />
          <button class="primary with-icon" type="submit" disabled={searching()} data-tip="Buscar no F-Droid">
            {searching() ? <Spinner /> : <Icon name="search" />} Buscar
          </button>
        </form>
      </section>
      <Show when={!searching()} fallback={<SkeletonGrid n={6} />}>
        <Show when={hits()}>
          <div class="app-grid store">
            <For each={hits()!} fallback={<p class="muted">Nada encontrado.</p>}>{(h) => (
              <div class="app-tile" data-testid="store-hit">
                <span class="app-ic" style={{ width: '44px', height: '44px' }}><img src={h.icon} alt="" width="44" height="44" loading="lazy" referrerpolicy="no-referrer" /></span>
                <span class="app-name">{h.name}</span>
                <span class="app-pkg">{h.summary}</span>
                <Show when={admin()}>
                  <AsyncButton class="primary" tip={`Instalar ${h.name} no projetor`} run={() => install(h)}>Instalar</AsyncButton>
                </Show>
              </div>
            )}</For>
          </div>
        </Show>
      </Show>
    </>
  )
}
