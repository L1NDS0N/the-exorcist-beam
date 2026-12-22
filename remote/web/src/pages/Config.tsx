import { For, Show, createSignal } from 'solid-js'
import { CardHead } from '../components/CardHead'
import { api, type Settings } from '../lib/api'
import { me } from '../lib/auth'
import { notify } from '../lib/store'
import { ShortcutsConfig } from '../components/ShortcutsConfig'
import { PwaConfig } from '../components/PwaConfig'
import { SecureAddress } from '../components/SecureAddress'
import { Protection } from '../components/Protection'
import { TelemetryConfig } from '../components/TelemetryConfig'
import { Account } from '../components/Account'
import { AssistantSettings } from '../components/AssistantSettings'
import { ambientOn, previewEvery, setAmbientOn, setPreviewEvery } from '../lib/store'

const intervals: [number, string][] = [[0, 'Desligado'], [15, '15 s'], [30, '30 s'], [60, '1 min (padrão)'], [120, '2 min'], [300, '5 min']]

export function Config() {
  const [cfg, setCfg] = createSignal<Settings | null>(null)
  api.settings().then((v) => setCfg(v)).catch(() => {})
  const save = async (v: Settings) => {
    try { setCfg(await api.saveSettings(v)); notify('Salvo no projetor') } catch (e) { notify((e as Error).message) }
  }
  return (
    <>
      <ShortcutsConfig />
      <Show when={cfg()}>{(c) => <Protection cfg={c()} admin={me()?.role === 'admin'} save={save} />}</Show>
      <PwaConfig />
      <Show when={cfg()}>{(c) => <SecureAddress cfg={c()} admin={me()?.role === 'admin'} save={save} />}</Show>
      <section class="card">
        <CardHead title='Projetor' info='Ligado, o projetor confere a cada 30 s se a luz está acesa, para o gráfico de horas por dia do Monitor. Desligado, nada roda em segundo plano.' />
        <label class="switch">
          Histórico de luz acesa
          <input type="checkbox" data-testid="light-history" checked={cfg()?.lightHistory ?? false} disabled={!cfg() || me()?.role !== 'admin'}
            onChange={(e) => save({ ...cfg()!, lightHistory: e.currentTarget.checked })} />
        </label>
        <Show when={me()?.role !== 'admin'}><p class="hint" style={{ margin: 0 }}>Só administradores alteram.</p></Show>
      </section>
      <Show when={cfg()}>{(c) => <TelemetryConfig cfg={c()} admin={me()?.role === 'admin'} save={save} />}</Show>
      <section class="card">
        <CardHead title='Prévia da tela' info='O projetor só tira print com o painel aberto. Intervalos maiores poupam o aparelho.' />
        <label class="field">
          Tirar print a cada
          <select aria-label="Intervalo dos prints" value={String(previewEvery())} onChange={(e) => setPreviewEvery(Number(e.currentTarget.value))}>
            <For each={intervals}>{(i) => <option value={String(i[0])}>{i[1]}</option>}</For>
          </select>
        </label>
      </section>
      <section class="card">
        <h2>Aparência</h2>
        <label class="switch">
          Fundo com as cores da tela
          <input type="checkbox" checked={ambientOn()} onChange={(e) => setAmbientOn(e.currentTarget.checked)} />
        </label>
      </section>
      <Account />
      <Show when={me()?.role === 'admin'}><AssistantSettings /></Show>
    </>
  )
}
