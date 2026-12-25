import { Match, Show, Switch, createSignal } from 'solid-js'
import { CardHead } from '../components/CardHead'
import { api, type Settings } from '../lib/api'
import { me } from '../lib/auth'
import { notify } from '../lib/store'
import { ShortcutsConfig } from '../components/ShortcutsConfig'
import { PwaConfig } from '../components/PwaConfig'
import { SecureAddress } from '../components/SecureAddress'
import { IdleLight, Overheat } from '../components/Protection'
import { MyAccount, OnlineCard, UsersCard } from '../components/Account'
import { TelemetryConfig } from '../components/TelemetryConfig'
import { DevLogsCard } from '../components/DevLogsCard'
import { AssistantSettings } from '../components/AssistantSettings'
import { PageSkeleton } from '../components/Lazy'
import { visibleAccountTabs, visibleConfigTabs, type AccountTab, type ConfigTab as Tab } from '../lib/roles'
import { Tabs, useTab, type TabItem } from '../components/Tabs'
import { ShotInterval } from '../components/ShotInterval'
import { SoundProfile } from '../components/SoundProfile'
import { LicenseCard } from '../components/Supporter'
import { ambientOn, setAmbientOn } from '../lib/store'

type ProjectorTab = 'heat' | 'telemetry' | 'talk' | 'sound' | 'logs'
type P = { cfg: Settings; admin: boolean; save: (v: Settings) => void }

/** Config em abas (#32); aba com grupos grandes ganha subabas. */
export function Config() {
  const [cfg, setCfg] = createSignal<Settings | null>(null)
  api.settings().then((v) => setCfg(v)).catch(() => {})
  const save = async (v: Settings) => {
    try { setCfg(await api.saveSettings(v)); notify('Salvo no projetor') } catch (e) { notify((e as Error).message) }
  }
  const admin = () => me()?.role === 'admin'
  /** Abas de gerência (Projetor, Rede, IA) nem aparecem para o usuário comum. */
  const items = (): TabItem<Tab>[] => visibleConfigTabs(admin())
  const [tab, go] = useTab<Tab>('hy300.configTab', items)
  return (
    <>
      <Tabs label="Seção da configuração" items={items()} value={tab()} onPick={go} />
      <Switch>
        <Match when={tab() === 'remote'}><ShortcutsConfig /></Match>
        <Match when={tab() === 'projector' && admin()}>
          <Show when={cfg()} fallback={<PageSkeleton />}>{(c) => <Projector cfg={c()} admin={admin()} save={save} />}</Show>
        </Match>
        <Match when={tab() === 'panel'}><Panel /></Match>
        <Match when={tab() === 'network' && admin()}>
          <Show when={cfg()} fallback={<PageSkeleton />}>{(c) => <SecureAddress cfg={c()} admin={admin()} save={save} />}</Show>
        </Match>
        <Match when={tab() === 'account'}><AccountTabs admin={admin()} /></Match>
        <Match when={tab() === 'ai' && admin()}><AssistantSettings /></Match>
      </Switch>
    </>
  )
}

function Projector(p: P) {
  const items = (): TabItem<ProjectorTab>[] => [['heat', 'Proteção'], ['telemetry', 'Telemetria'], ['talk', 'Falar'], ['sound', 'Som'], ['logs', 'Logs']]
  const [tab, go] = useTab<ProjectorTab>('hy300.configProjectorTab', items)
  return (
    <>
      <Tabs sub label="Seção do projetor" items={items()} value={tab()} onPick={go} />
      <Switch>
        <Match when={tab() === 'heat'}><IdleLight {...p} /><Overheat {...p} /></Match>
        <Match when={tab() === 'telemetry'}><TelemetryConfig {...p} /></Match>
        <Match when={tab() === 'sound'}><SoundProfile admin={p.admin} /></Match>
        <Match when={tab() === 'logs'}><DevLogsCard /></Match>
        <Match when={tab() === 'talk'}>
          <section class="card">
            <CardHead title='Falar no projetor' info='Quem pode segurar o botão Falar (Mídia) e sair ao vivo no alto-falante, sem confirmação. Administradores sempre podem.' />
            <label class="switch">
              Usuários comuns também podem falar
              <input type="checkbox" data-testid="talk-users" checked={!!p.cfg.talk?.users} disabled={!p.admin}
                onChange={(e) => p.save({ ...p.cfg, talk: { users: e.currentTarget.checked } })} />
            </label>
          </section>
        </Match>
      </Switch>
    </>
  )
}

function Panel() {
  return (
    <>
      <section class="card">
        <CardHead title='Prévia da tela' info='O projetor só tira print com o painel aberto. Intervalos maiores poupam o aparelho.' />
        <label class="field">
          Tirar print a cada
          <ShotInterval />
        </label>
      </section>
      <section class="card">
        <h2>Aparência</h2>
        <label class="switch">
          Fundo com as cores da tela
          <input type="checkbox" checked={ambientOn()} onChange={(e) => setAmbientOn(e.currentTarget.checked)} />
        </label>
      </section>
      <PwaConfig />
      <LicenseCard />
    </>
  )
}

function AccountTabs(p: { admin: boolean }) {
  const items = (): TabItem<AccountTab>[] => visibleAccountTabs(p.admin)
  const [tab, go] = useTab<AccountTab>('hy300.configAccountTab', items)
  return (
    <>
      <Show when={items().length > 1}><Tabs sub label="Seção da conta" items={items()} value={tab()} onPick={go} /></Show>
      <Switch>
        <Match when={tab() === 'me'}><MyAccount /></Match>
        <Match when={tab() === 'online' && p.admin}><OnlineCard /></Match>
        <Match when={tab() === 'users' && p.admin}><UsersCard /></Match>
      </Switch>
    </>
  )
}
