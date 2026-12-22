import { For, createSignal } from 'solid-js'
import { CardHead } from './CardHead'
import { loadConfig, presets, saveConfig, type Provider } from '../lib/assistant'
import { notify } from '../lib/store'

/** Config do assistente de IA: provedor, modelo e chave. Fica so neste navegador. */
export function AssistantSettings() {
  const c = loadConfig()
  const [provider, setProvider] = createSignal<Provider>(c?.provider ?? 'gemini')
  const [baseUrl, setBaseUrl] = createSignal(c?.baseUrl ?? presets.gemini.baseUrl)
  const [model, setModel] = createSignal(c?.model ?? presets.gemini.model)
  const [key, setKey] = createSignal(c?.key ?? '')
  const pick = (p: Provider) => { setProvider(p); setBaseUrl(presets[p].baseUrl); setModel(presets[p].model) }
  const save = () => {
    saveConfig({ provider: provider(), baseUrl: baseUrl().trim(), model: model().trim(), key: key().trim() })
    notify('Assistente configurado neste navegador')
  }
  const clear = () => { saveConfig(null); setKey(''); notify('Chave apagada deste navegador') }
  return (
    <section class="card ai-settings" data-testid="ai-settings">
      <CardHead title='Assistente de IA' info='A chave fica só neste navegador e vai direto ao provedor. O projetor nunca a recebe.' />
      <label>Provedor
        <select value={provider()} onChange={(e) => pick(e.currentTarget.value as Provider)} aria-label="Provedor">
          <For each={Object.keys(presets) as Provider[]}>{(p) => <option value={p}>{presets[p].label}</option>}</For>
        </select>
      </label>
      <label>URL base <input value={baseUrl()} onInput={(e) => setBaseUrl(e.currentTarget.value)} aria-label="URL base" /></label>
      <label>Modelo <input value={model()} onInput={(e) => setModel(e.currentTarget.value)} aria-label="Modelo" /></label>
      <label>Chave de API <input type="password" autocomplete="off" value={key()} onInput={(e) => setKey(e.currentTarget.value)} aria-label="Chave de API" /></label>
      <div style={{ display: 'flex', gap: '8px' }}>
        <button data-tip="Salvar a chave neste navegador" class="primary" onClick={save}>Salvar</button>
        <button data-tip="Apagar a chave de IA deste navegador" onClick={clear}>Apagar chave</button>
      </div>
    </section>
  )
}
