import { For, Show, createSignal } from 'solid-js'
import { api, type Settings } from '../lib/api'
import { me } from '../lib/auth'
import { notify } from '../lib/store'
import { ShortcutsConfig } from '../components/ShortcutsConfig'
import { PwaConfig } from '../components/PwaConfig'
import { SecureAddress } from '../components/SecureAddress'
import { Protection } from '../components/Protection'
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
        <h2>Projetor</h2>
        <label class="switch">
          Histórico de luz acesa
          <input type="checkbox" data-testid="light-history" checked={cfg()?.lightHistory ?? false} disabled={!cfg() || me()?.role !== 'admin'}
            onChange={(e) => save({ ...cfg()!, lightHistory: e.currentTarget.checked })} />
        </label>
        <p class="hint" style={{ margin: 0 }}>Ligado, o projetor confere a cada 30 s se a luz está acesa, para o gráfico de horas por dia do Monitor. Desligado, nada roda em segundo plano.</p>
        <Show when={me()?.role !== 'admin'}><p class="hint" style={{ margin: 0 }}>Só administradores alteram.</p></Show>
      </section>
      <section class="card">
        <h2>Prévia da tela</h2>
        <label class="field">
          Tirar print a cada
          <select aria-label="Intervalo dos prints" value={String(previewEvery())} onChange={(e) => setPreviewEvery(Number(e.currentTarget.value))}>
            <For each={intervals}>{(i) => <option value={String(i[0])}>{i[1]}</option>}</For>
          </select>
        </label>
        <p class="hint" style={{ margin: 0 }}>O projetor só tira print com o painel aberto. Intervalos maiores poupam o aparelho.</p>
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
      <section class="card">
        <h2>Em breve</h2>
        <p class="hint" style={{ margin: 0 }}>Mídia (#18), espelhamento (#5) e loja F-Droid (#17).</p>
      </section>
    </>
  )
}
