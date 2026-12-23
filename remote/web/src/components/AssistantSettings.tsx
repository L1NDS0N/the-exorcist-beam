import { For, Show, createSignal } from 'solid-js'
import { CardHead } from './CardHead'
import { AsyncButton } from './AsyncButton'
import { IconBtn } from './IconBtn'
import { describe, freeOn, isFree, listModels, modelsFor, loadStore, newId, pingModel, providers, saveStore, usable, type AIKey, type AIStore, type Provider, type Strategy } from '../lib/aikeys'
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
  // um status por chave: o teste da chave (lista de modelos) e o do modelo (ping-pong)
  const [status, setStatus] = createSignal<Record<string, Status>>({})
  const [ping, setPing] = createSignal<Record<string, Status>>({})
  const commit = (fn: (x: AIStore) => void) => { const n = structuredClone(loadStore()); fn(n); saveStore(n); setS(n) }
  const patch = (id: string, fn: (k: AIKey) => void) => commit((x) => { const k = x.keys.find((y) => y.id === id); if (k) fn(k) })

  // formulario de nova chave
  const [provider, setProvider] = createSignal<Provider>('gemini')
  const [label, setLabel] = createSignal('')
  const [key, setKey] = createSignal('')
  const [baseUrl, setBaseUrl] = createSignal('')
  const [newModel, setNewModel] = createSignal('')
  const [formStatus, setFormStatus] = createSignal<Status | null>(null)

  const sync = async (id: string) => {
    const k = s().keys.find((x) => x.id === id)
    if (!k) return false
    try {
      let free: string[] = []
      const models = await listModels(k, fetch, (via) => { if (via && !k.viaRelay) patch(id, (y) => { y.viaRelay = true }) }, (f) => { free = f })
      patch(id, (y) => { y.models = models; y.freeModels = free.length ? free : undefined })
      const picked = !!s().keys.find((x) => x.id === id)?.model
      setStatus((m) => ({ ...m, [id]: { ok: true, text: models.length ? `Chave funcionando: ${models.length} modelos disponíveis.${picked ? '' : ' Escolha o modelo abaixo.'}` : 'Chave aceita, mas o provedor não lista modelos: digite o modelo em Modelo personalizado e teste.' } }))
      return true
    } catch (e) {
      const picked = !!s().keys.find((x) => x.id === id)?.model
      setStatus((m) => ({ ...m, [id]: { ok: false, text: `Lista de modelos falhou: ${(e as Error).message}${picked ? '' : ' Se o provedor indicou um modelo, digite em Modelo personalizado e use Testar modelo.'}` } }))
      return false
    }
  }

  /** Troca o modelo; com "Só modelos gratuitos" ligado, recusa modelo pago. */
  const pick = (k: AIKey, v: string) => {
    if (v && freeOn(k) && !isFree(k, v)) { setStatus((m) => ({ ...m, [k.id]: { ok: false, text: `${v} não é gratuito: desligue "Só modelos gratuitos" para usar modelos pagos.` } })); return }
    patch(k.id, (y) => { y.model = v })
  }

  /** Ping-pong com o modelo escolhido. */
  const test = async (id: string) => {
    const k = s().keys.find((x) => x.id === id)
    if (!k) return null
    const res = await pingModel(k)
    if (res.viaRelay && !k.viaRelay) patch(id, (y) => { y.viaRelay = true })
    setPing((m) => ({ ...m, [id]: { ok: res.ok, text: res.ok ? `✅ ${res.text}` : res.text } }))
    return res
  }

  const add = async () => {
    if (!key().trim() && provider() !== 'custom') { setFormStatus({ ok: false, text: 'Cole a chave de API.' }); return }
    const id = newId()
    const k: AIKey = { id, provider: provider(), label: label().trim() || providers[provider()].label, key: key().trim(), model: newModel().trim(), enabled: true, ...(baseUrl().trim() ? { baseUrl: baseUrl().trim() } : {}) }
    commit((x) => { x.keys.push(k) })
    setKey(''); setLabel(''); setBaseUrl(''); setNewModel('')
    setFormStatus(null)
    const listed = await sync(id)
    const p = k.model ? await test(id) : null
    const via = s().keys.find((x) => x.id === id)?.viaRelay ? ' (via projetor)' : ''
    if (p?.ok) setFormStatus({ ok: true, text: `Chave salva e funcionando${via}: ${p.text}` })
    else if (p) setFormStatus({ ok: false, text: `Chave salva, mas o modelo não respondeu: ${p.text}` })
    else if (listed) setFormStatus({ ok: true, text: `Chave salva e testada${via}. Agora escolha o modelo e use Testar modelo.` })
    else setFormStatus({ ok: false, text: `Chave salva, mas o teste falhou: ${status()[id]?.text ?? 'erro desconhecido'}` })
  }

  const move = (i: number, d: number) => commit((x) => { const j = i + d; if (j < 0 || j >= x.keys.length) return; [x.keys[i], x.keys[j]] = [x.keys[j], x.keys[i]] })
  const remove = (id: string) => { commit((x) => { x.keys = x.keys.filter((k) => k.id !== id); if (x.selected === id) x.selected = 'auto' }); notify('Chave apagada deste navegador') }

  return (
    <section class="card ai-settings" data-testid="ai-settings">
      <CardHead title='Assistente de IA' icon="robot" info='As chaves ficam só neste navegador e vão direto ao provedor. Se o provedor bloquear chamadas do navegador (CORS), o pedido pode passar pelo projetor, que só repassa: não grava nem registra a chave. Cadastre quantas quiser: ao salvar, a chave é testada e a lista de modelos vem do provedor. Com várias chaves, escolha como revezar entre elas.' />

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
        <label>Modelo (opcional) <input value={newModel()} placeholder="ex.: auto/coding:free" onInput={(e) => setNewModel(e.currentTarget.value)} aria-label="Modelo inicial" data-testid="ai-new-model" /></label>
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
                <label class="ai-on"><input type="checkbox" checked={k.enabled} onChange={(e) => { const v = e.currentTarget.checked; patch(k.id, (y) => { y.enabled = v }) }} aria-label="Usar esta chave" /> <b>{k.label}</b> <span class="hint">{providers[k.provider]?.label} · …{k.key.slice(-4)}</span> <Show when={k.viaRelay && !k.noRelay}><span class="badge" data-testid="ai-via-relay">via projetor</span></Show></label>
                <span class="ai-key-btns">
                  <AsyncButton run={() => sync(k.id)} tip="Testa a chave e atualiza a lista de modelos">Sincronizar</AsyncButton>
                  <AsyncButton run={async () => { await test(k.id) }} disabled={!k.model} tip='Manda "Responda só: pong" ao modelo e mede o tempo' testid="ai-ping">Testar modelo</AsyncButton>
                  <Show when={s().keys.length > 1}>
                    <IconBtn icon="up" tip="Subir na ordem" onClick={() => move(i(), -1)} />
                    <IconBtn icon="down" tip="Descer na ordem" onClick={() => move(i(), 1)} />
                  </Show>
                  <IconBtn icon="trash" tip="Apagar esta chave" onClick={() => remove(k.id)} />
                </span>
              </div>
              <Show when={status()[k.id]}>{(st) => <p class={st().ok ? 'ai-ok' : 'ai-err'} role="status" data-testid="ai-key-status">Chave: {st().text}</p>}</Show>
              <Show when={ping()[k.id]}>{(st) => <p class={st().ok ? 'ai-ok' : 'ai-err'} role="status" data-testid="ai-ping-status">{st().text}</p>}</Show>
              <label>Modelo
                <select value={k.model} onChange={(e) => pick(k, e.currentTarget.value)} aria-label="Modelo" data-testid="ai-model">
                  <option value="" disabled>{k.models?.length ? 'Escolha um modelo' : 'Sincronize para ver os modelos'}</option>
                  <Show when={k.model && !modelsFor(k).includes(k.model)}><option value={k.model}>{k.model}</option></Show>
                  <For each={modelsFor(k)}>{(m) => <option value={m}>{m}{isFree(k, m) ? ' (grátis)' : ''}</option>}</For>
                </select>
              </label>
              <Show when={k.model && isFree(k, k.model)}><span class="badge" data-testid="ai-free-badge">grátis</span></Show>
              <Show when={k.provider === 'openrouter'}>
                <label class="ai-on"><input type="checkbox" checked={freeOn(k)} onChange={(e) => { const v = e.currentTarget.checked; patch(k.id, (y) => { y.freeOnly = v }) }} aria-label="Só modelos gratuitos" data-testid="ai-free-only" /> Só modelos gratuitos</label>
                <Show when={freeOn(k) && k.model && !isFree(k, k.model)}><p class="ai-err">O modelo {k.model} é pago e não será usado enquanto "Só modelos gratuitos" estiver ligado.</p></Show>
              </Show>
              <details class="ai-adv">
                <summary>Opções avançadas</summary>
                <div class="ai-form">
                  <label>URL base <input value={k.baseUrl ?? ''} placeholder={providers[k.provider]?.baseUrl} onChange={(e) => { const v = e.currentTarget.value.trim(); patch(k.id, (y) => { y.baseUrl = v || undefined }) }} aria-label="URL base" /></label>
                  <label>Modelo personalizado <input value={k.model} onChange={(e) => pick(k, e.currentTarget.value.trim())} aria-label="Modelo personalizado" /></label>
                  <label class="ai-on"><input type="checkbox" checked={!k.noRelay} onChange={(e) => { const v = e.currentTarget.checked; patch(k.id, (y) => { y.noRelay = !v || undefined; if (!v) y.viaRelay = undefined }) }} aria-label="Usar o projetor como repasse" data-testid="ai-relay-toggle" /> Usar o projetor como repasse (só se o provedor bloquear o navegador; a chave não fica no projetor)</label>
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
