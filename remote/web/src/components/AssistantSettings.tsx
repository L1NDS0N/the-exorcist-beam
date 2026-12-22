import { For, Show, createSignal } from 'solid-js'
import { CardHead } from './CardHead'
import { AsyncButton } from './AsyncButton'
import { IconBtn } from './IconBtn'
import { describe, listModels, loadStore, newId, providers, saveStore, usable, type AIKey, type AIStore, type Provider, type Strategy } from '../lib/aikeys'
import { notify } from '../lib/store'

const strategies: { id: Strategy; label: string }[] = [
  { id: 'ordem', label: 'Precedência (usa a primeira; se acabar a cota ou falhar, passa para a próxima)' },
  { id: 'roundrobin', label: 'Round robin (uma de cada vez, em rodízio)' },
  { id: 'balanceamento', label: 'Balanceamento (sorteia, evitando a que falhou por último)' },
]

const openKeys = (p: Provider) => { const u = providers[p].keysUrl; if (u) window.open(u, '_blank', 'noopener') }

type Status = { ok: boolean; text: string }

/** Escolha da IA usada nas telas: uma chave/modelo fixo ou "automático" (revezamento). */
export function AIPicker(p: { onChange?: () => void; store?: () => AIStore }) {
  const [own, setOwn] = createSignal<AIStore>(loadStore())
  const s = () => p.store?.() ?? own()
  const pick = (v: string) => { const n = { ...loadStore(), selected: v }; saveStore(n); setOwn(n); p.onChange?.() }
  return (
    <Show when={usable(s()).length > 1}>
      <label class="ai-picker">IA usada
        <select value={s().selected} onChange={(e) => pick(e.currentTarget.value)} aria-label="IA usada" data-testid="ai-picker">
          <option value="auto">Automático (revezamento entre as chaves)</option>
          <For each={usable(s())}>{(k) => <option value={k.id}>{k.label} · {k.model}</option>}</For>
        </select>
      </label>
    </Show>
  )
}

/** Config do assistente de IA: várias chaves, teste na hora, modelos da lista do provedor e revezamento. */
export function AssistantSettings() {
  const [s, setS] = createSignal<AIStore>(loadStore())
  const [status, setStatus] = createSignal<Record<string, Status>>({})
  const commit = (fn: (x: AIStore) => void) => { const n = structuredClone(loadStore()); fn(n); saveStore(n); setS(n) }
  const patch = (id: string, fn: (k: AIKey) => void) => commit((x) => { const k = x.keys.find((y) => y.id === id); if (k) fn(k) })

  // formulario de nova chave
  const [provider, setProvider] = createSignal<Provider>('gemini')
  const [label, setLabel] = createSignal('')
  const [key, setKey] = createSignal('')
  const [baseUrl, setBaseUrl] = createSignal('')
  const [formStatus, setFormStatus] = createSignal<Status | null>(null)

  const sync = async (id: string) => {
    const k = s().keys.find((x) => x.id === id)
    if (!k) return false
    try {
      const models = await listModels(k)
      patch(id, (y) => { y.models = models; if (y.model && !models.includes(y.model) && !y.baseUrl) y.model = '' })
      const picked = !!s().keys.find((x) => x.id === id)?.model
      setStatus((m) => ({ ...m, [id]: { ok: true, text: `Chave funcionando: ${models.length} modelos disponíveis.${picked ? '' : ' Escolha o modelo abaixo.'}` } }))
      return true
    } catch (e) {
      setStatus((m) => ({ ...m, [id]: { ok: false, text: (e as Error).message } }))
      return false
    }
  }

  const add = async () => {
    if (!key().trim() && provider() !== 'custom') { setFormStatus({ ok: false, text: 'Cole a chave de API.' }); return }
    const id = newId()
    const k: AIKey = { id, provider: provider(), label: label().trim() || providers[provider()].label, key: key().trim(), model: '', enabled: true, ...(baseUrl().trim() ? { baseUrl: baseUrl().trim() } : {}) }
    commit((x) => { x.keys.push(k) })
    setKey(''); setLabel(''); setBaseUrl('')
    const ok = await sync(id)
    setFormStatus(ok ? { ok: true, text: 'Chave salva e testada. Agora escolha o modelo na lista.' } : { ok: false, text: 'Chave salva, mas o teste falhou (veja abaixo).' })
  }

  const move = (i: number, d: number) => commit((x) => { const j = i + d; if (j < 0 || j >= x.keys.length) return; [x.keys[i], x.keys[j]] = [x.keys[j], x.keys[i]] })
  const remove = (id: string) => { commit((x) => { x.keys = x.keys.filter((k) => k.id !== id); if (x.selected === id) x.selected = 'auto' }); notify('Chave apagada deste navegador') }

  return (
    <section class="card ai-settings" data-testid="ai-settings">
      <CardHead title='Assistente de IA' icon="robot" info='As chaves ficam só neste navegador e vão direto ao provedor; o projetor nunca as recebe. Cadastre quantas quiser: ao salvar, a chave é testada e a lista de modelos vem do provedor. Com várias chaves, escolha como revezar entre elas.' />

      <h3>Nova chave</h3>
      <div class="ai-form">
        <label>Provedor
          <span class="ai-prov">
            <select value={provider()} onChange={(e) => setProvider(e.currentTarget.value as Provider)} aria-label="Provedor" data-testid="ai-provider">
              <For each={Object.keys(providers) as Provider[]}>{(p) => <option value={p}>{providers[p].label}</option>}</For>
            </select>
            <Show when={providers[provider()].keysUrl}>
              <IconBtn icon="link" tip={`Pegar chave grátis: ${providers[provider()].label}`} onClick={() => openKeys(provider())} testid="ai-keys-link" />
            </Show>
          </span>
        </label>
        <label>Nome (opcional) <input value={label()} placeholder={providers[provider()].label} onInput={(e) => setLabel(e.currentTarget.value)} aria-label="Nome da chave" /></label>
        <label>Chave de API <input type="password" autocomplete="off" value={key()} onInput={(e) => setKey(e.currentTarget.value)} aria-label="Chave de API" data-testid="ai-key" /></label>
      </div>
      <Show when={providers[provider()].note}><p class="hint">{providers[provider()].note}</p></Show>
      <details class="ai-adv">
        <summary>Opções avançadas</summary>
        <label>URL base <input value={baseUrl()} placeholder={providers[provider()].baseUrl} onInput={(e) => setBaseUrl(e.currentTarget.value)} aria-label="URL base" /></label>
      </details>
      <div class="ai-actions"><AsyncButton class="primary" run={add} testid="ai-save">Salvar e testar</AsyncButton></div>
      <Show when={formStatus()}>{(st) => <p class={st().ok ? 'ai-ok' : 'ai-err'} role="status" data-testid="ai-form-status">{st().text}</p>}</Show>

      <Show when={s().keys.length}>
        <h3>Chaves cadastradas</h3>
        <Show when={s().keys.length > 1}>
          <label>Revezamento
            <select value={s().strategy} onChange={(e) => { const v = e.currentTarget.value as Strategy; commit((x) => { x.strategy = v }) }} aria-label="Revezamento" data-testid="ai-strategy">
              <For each={strategies}>{(o) => <option value={o.id}>{o.label}</option>}</For>
            </select>
          </label>
        </Show>
        <ol class="ai-keys">
          <For each={s().keys}>{(k, i) => (
            <li class="ai-key" data-testid="ai-key-row">
              <div class="ai-key-head">
                <label class="ai-on"><input type="checkbox" checked={k.enabled} onChange={(e) => { const v = e.currentTarget.checked; patch(k.id, (y) => { y.enabled = v }) }} aria-label="Usar esta chave" /> <b>{k.label}</b> <span class="hint">{providers[k.provider]?.label} · …{k.key.slice(-4)}</span></label>
                <span class="ai-key-btns">
                  <AsyncButton run={() => sync(k.id)} tip="Testa a chave e atualiza a lista de modelos">Sincronizar</AsyncButton>
                  <Show when={s().keys.length > 1}>
                    <IconBtn icon="up" tip="Subir na ordem" onClick={() => move(i(), -1)} />
                    <IconBtn icon="down" tip="Descer na ordem" onClick={() => move(i(), 1)} />
                  </Show>
                  <IconBtn icon="trash" tip="Apagar esta chave" onClick={() => remove(k.id)} />
                </span>
              </div>
              <Show when={status()[k.id]}>{(st) => <p class={st().ok ? 'ai-ok' : 'ai-err'} role="status">{st().text}</p>}</Show>
              <label>Modelo
                <select value={k.model} onChange={(e) => { const v = e.currentTarget.value; patch(k.id, (y) => { y.model = v }) }} aria-label="Modelo" data-testid="ai-model">
                  <option value="" disabled>{k.models?.length ? 'Escolha um modelo' : 'Sincronize para ver os modelos'}</option>
                  <Show when={k.model && !k.models?.includes(k.model)}><option value={k.model}>{k.model}</option></Show>
                  <For each={k.models ?? []}>{(m) => <option value={m}>{m}</option>}</For>
                </select>
              </label>
              <details class="ai-adv">
                <summary>Opções avançadas</summary>
                <div class="ai-form">
                  <label>URL base <input value={k.baseUrl ?? ''} placeholder={providers[k.provider]?.baseUrl} onChange={(e) => { const v = e.currentTarget.value.trim(); patch(k.id, (y) => { y.baseUrl = v || undefined }) }} aria-label="URL base" /></label>
                  <label>Modelo personalizado <input value={k.model} onChange={(e) => { const v = e.currentTarget.value.trim(); patch(k.id, (y) => { y.model = v }) }} aria-label="Modelo personalizado" /></label>
                </div>
              </details>
            </li>
          )}</For>
        </ol>
        <Show when={usable(s()).length} fallback={<p class="ai-err">Nenhuma chave pronta: escolha um modelo em pelo menos uma.</p>}>
          <p class="hint">Em uso: {describe(s())}</p>
        </Show>
        <AIPicker store={s} onChange={() => setS(loadStore())} />
      </Show>
    </section>
  )
}
