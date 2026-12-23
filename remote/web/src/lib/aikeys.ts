// Chaves de IA: várias chaves (cada uma com provedor e modelo) e revezamento entre elas.
// Tudo fica só neste navegador (localStorage); o projetor nunca recebe as chaves.

export type Provider = 'gemini' | 'groq' | 'cerebras' | 'nvidia' | 'openrouter' | 'mistral' | 'custom'
export type Strategy = 'ordem' | 'roundrobin' | 'balanceamento'

export type ProviderInfo = { label: string; baseUrl: string; keysUrl: string; note?: string }

/** Provedores compatíveis com OpenAI que têm uso gratuito. Sem modelo padrão: a lista vem do provedor. */
export const providers: Record<Provider, ProviderInfo> = {
  gemini: { label: 'Google Gemini', baseUrl: 'https://generativelanguage.googleapis.com/v1beta/openai', keysUrl: 'https://aistudio.google.com/app/apikey' },
  groq: { label: 'Groq', baseUrl: 'https://api.groq.com/openai/v1', keysUrl: 'https://console.groq.com/keys' },
  cerebras: { label: 'Cerebras', baseUrl: 'https://api.cerebras.ai/v1', keysUrl: 'https://cloud.cerebras.ai' },
  nvidia: { label: 'NVIDIA NIM', baseUrl: 'https://integrate.api.nvidia.com/v1', keysUrl: 'https://build.nvidia.com/settings/api-keys', note: 'A NVIDIA costuma bloquear chamadas diretas do navegador (CORS).' },
  openrouter: { label: 'OpenRouter', baseUrl: 'https://openrouter.ai/api/v1', keysUrl: 'https://openrouter.ai/keys' },
  mistral: { label: 'Mistral', baseUrl: 'https://api.mistral.ai/v1', keysUrl: 'https://console.mistral.ai/api-keys' },
  custom: { label: 'Outro (compatível com OpenAI)', baseUrl: 'http://localhost:11434/v1', keysUrl: '' },
}

export type AIKey = {
  id: string
  provider: Provider
  label: string
  key: string
  model: string
  enabled: boolean
  /** Só em opções avançadas: troca a URL base conhecida do provedor. */
  baseUrl?: string
  /** Última falha (ms), para o balanceamento evitar quem falhou há pouco. */
  failedAt?: number
  /** Modelos da última sincronização (para o seletor). */
  models?: string[]
  /** Desliga o repasse pelo projetor para esta chave. */
  noRelay?: boolean
  /** Lembrado: o provedor bloqueia o navegador (CORS), então vai pelo projetor. */
  viaRelay?: boolean
  /** Só modelos gratuitos (padrão ligado no OpenRouter). */
  freeOnly?: boolean
  /** Modelos com preço zero, vistos na última sincronização. */
  freeModels?: string[]
}

/** O filtro "Só modelos gratuitos" está ligado para esta chave? */
export const freeOn = (k: Pick<AIKey, 'provider' | 'freeOnly'>) => k.freeOnly ?? k.provider === 'openrouter'
/** Modelo gratuito: id terminando em ":free" ou preço zero no /models. */
export const isFree = (k: Pick<AIKey, 'freeModels'>, model: string) => /:free$/.test(model) || !!k.freeModels?.includes(model)
/** Modelos que a chave pode usar (com o filtro de gratuitos aplicado). */
export const modelsFor = (k: AIKey) => (freeOn(k) ? (k.models ?? []).filter((m) => isFree(k, m)) : k.models ?? [])

export type AIStore = { keys: AIKey[]; strategy: Strategy; selected: 'auto' | string; rr: number }

/** Um destino concreto de chamada (uma chave + modelo). */
export type AIConfig = { provider: Provider; baseUrl: string; model: string; key: string; id?: string; noRelay?: boolean; viaRelay?: boolean }

export const STORE_KEY = 'hy300.ai.keys'
export const LEGACY_KEY = 'hy300.ai'

type Store = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

export const newId = () => Math.random().toString(36).slice(2, 10)
export const emptyStore = (): AIStore => ({ keys: [], strategy: 'ordem', selected: 'auto', rr: 0 })
export const baseOf = (k: Pick<AIKey, 'provider' | 'baseUrl'>) => (k.baseUrl?.trim() || providers[k.provider]?.baseUrl || '').replace(/\/+$/, '')
export const toConfig = (k: AIKey): AIConfig => ({ provider: k.provider, baseUrl: baseOf(k), model: k.model, key: k.key, id: k.id, noRelay: k.noRelay, viaRelay: k.viaRelay })

/** Lê as chaves; migra a config antiga de chave única (hy300.ai) uma vez. */
export function loadStore(store: Store = globalThis.localStorage): AIStore {
  if (!store) return emptyStore()
  try {
    const raw = store.getItem(STORE_KEY)
    if (raw) {
      const s = JSON.parse(raw) as Partial<AIStore>
      return { ...emptyStore(), ...s, keys: Array.isArray(s.keys) ? s.keys : [] }
    }
    const old = JSON.parse(store.getItem(LEGACY_KEY) ?? 'null') as { provider?: string; baseUrl?: string; model?: string; key?: string } | null
    const s = emptyStore()
    if (old && (old.key || old.baseUrl)) {
      const provider = (old.provider && old.provider in providers ? old.provider : 'custom') as Provider
      const known = providers[provider].baseUrl
      s.keys.push({
        id: newId(), provider, label: providers[provider].label, key: old.key ?? '', model: old.model ?? '', enabled: true,
        ...(old.baseUrl && old.baseUrl.replace(/\/+$/, '') !== known ? { baseUrl: old.baseUrl } : {}),
      })
      saveStore(s, store)
      store.removeItem(LEGACY_KEY)
    }
    return s
  } catch { return emptyStore() }
}

export function saveStore(s: AIStore, store: Pick<Storage, 'setItem'> = globalThis.localStorage) {
  store.setItem(STORE_KEY, JSON.stringify(s))
}

/** Chaves que podem ser usadas (ligadas, com modelo escolhido). */
export const usable = (s: AIStore) => s.keys.filter((k) => k.enabled && k.model && baseOf(k) && (!freeOn(k) || isFree(k, k.model)))

/**
 * Ordem de tentativa para uma chamada. Escolha fixa de chave: só ela.
 * ordem: na ordem da lista. roundrobin: começa na próxima da vez. balanceamento:
 * quem nunca falhou (ou falhou há mais tempo) primeiro; empate sorteado.
 */
export function candidates(s: AIStore, rand: () => number = Math.random): AIKey[] {
  const list = usable(s)
  if (s.selected !== 'auto') {
    const k = list.find((x) => x.id === s.selected)
    return k ? [k] : list
  }
  if (!list.length) return []
  if (s.strategy === 'roundrobin') {
    const i = ((s.rr % list.length) + list.length) % list.length
    return [...list.slice(i), ...list.slice(0, i)]
  }
  if (s.strategy === 'balanceamento') {
    return list.map((k) => ({ k, r: rand() })).sort((a, b) => (a.k.failedAt ?? 0) - (b.k.failedAt ?? 0) || a.r - b.r).map((x) => x.k)
  }
  return list
}

/** Erros em que vale tentar a próxima chave (cota, chave inválida, provedor fora, rede/CORS). */
export const shouldFallback = (status: number) => status === 0 || status === 401 || status === 403 || status === 404 || status === 408 || status === 429 || status >= 500

export class AIHttpError extends Error {
  status: number
  /** Valor do cabeçalho Retry-After, se o provedor mandou. */
  retryAfter?: string
  constructor(status: number, msg: string, retryAfter?: string) { super(msg); this.status = status; this.retryAfter = retryAfter }
}

/**
 * Faz uma chamada usando o revezamento: tenta cada candidato até um responder.
 * `call` recebe um destino e devolve a resposta; erros AIHttpError com status de cota/chave caem para o próximo.
 */
export async function withRotation<T>(call: (cfg: AIConfig, k: AIKey) => Promise<T>, opts: { store?: Store; now?: () => number; rand?: () => number } = {}): Promise<T> {
  const store = opts.store ?? globalThis.localStorage
  const now = opts.now ?? Date.now
  const s = loadStore(store)
  const list = candidates(s, opts.rand)
  if (!list.length) throw new Error('Nenhuma chave de IA pronta: cadastre uma chave e escolha o modelo em Apps › IA.')
  if (s.selected === 'auto' && s.strategy === 'roundrobin') { s.rr = (s.rr + 1) % Math.max(1, usable(s).length); saveStore(s, store) }
  let last: unknown
  for (const k of list) {
    try {
      return await call(toConfig(k), k)
    } catch (e) {
      last = e
      const status = e instanceof AIHttpError ? e.status : 0
      // sem cota num modelo gratuito: tenta outros ":free" da mesma chave antes de desistir dela
      if (status === 429 && freeOn(k)) {
        for (const m of modelsFor(k).filter((x) => x !== k.model).slice(0, 2)) {
          try { return await call({ ...toConfig(k), model: m }, k) } catch (e2) { last = e2; if (!(e2 instanceof AIHttpError && e2.status === 429)) break }
        }
      }
      const cur = loadStore(store)
      const ref = cur.keys.find((x) => x.id === k.id)
      if (ref) { ref.failedAt = now(); saveStore(cur, store) }
      if (!shouldFallback(status)) throw e
    }
  }
  throw last
}

export const RELAY_URL = '/api/ai/relay'
export const CORS_MSG = 'Não deu para falar com o provedor direto do navegador (bloqueio de CORS ou sem rede).'

type Dest = { baseUrl: string; key: string; noRelay?: boolean; viaRelay?: boolean }

/**
 * Chama o provedor. Direto do navegador; se falhar por rede/CORS (e o repasse não
 * estiver desligado), tenta pelo projetor, que só encaminha (não grava a chave).
 * Com viaRelay, vai direto pelo projetor. Só https passa pelo repasse.
 */
export async function aiFetch(d: Dest, path: string, init: { method?: 'GET' | 'POST'; body?: string } = {}, fetchFn: typeof fetch = fetch): Promise<{ r: Response; viaRelay: boolean }> {
  const base = d.baseUrl.replace(/\/+$/, '')
  const canRelay = !d.noRelay && base.startsWith('https://')
  const relay = async () => {
    let r: Response
    try {
      r = await fetchFn(RELAY_URL, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ base, path, method: init.method ?? 'GET', key: d.key, body: init.body ?? '' }) })
    } catch { throw new AIHttpError(0, CORS_MSG + ' O repasse pelo projetor também não respondeu.') }
    if (!r.headers.get('X-AI-Relay') && !r.ok) throw new AIHttpError(r.status, `Repasse pelo projetor recusou (${r.status}): ${(await r.text()).slice(0, 200)}`)
    return { r, viaRelay: true }
  }
  if (canRelay && d.viaRelay) return relay()
  try {
    const r = await fetchFn(base + path, {
      method: init.method ?? 'GET',
      headers: { ...(init.body ? { 'Content-Type': 'application/json' } : {}), ...(d.key ? { Authorization: `Bearer ${d.key}` } : {}) },
      ...(init.body ? { body: init.body } : {}),
    })
    return { r, viaRelay: false }
  } catch {
    if (!canRelay) throw new AIHttpError(0, CORS_MSG + (d.noRelay ? ' Ligue "Usar o projetor como repasse" em Opções avançadas.' : ' Tente outro provedor ou uma URL base https.'))
    return relay()
  }
}

/** Mensagem do provedor (JSON {error:{message}} ou texto). */
export async function errText(r: Response): Promise<string> {
  const t = (await r.text()).slice(0, 400)
  try { const j = JSON.parse(t); const m = j?.error?.message ?? j?.error ?? j?.message; if (typeof m === 'string') return m.slice(0, 200) } catch { /* texto */ }
  return t.slice(0, 200)
}

/** Lembra que esta chave vai pelo projetor (o provedor bloqueia o navegador). */
export function rememberRelay(id: string, store: Store = globalThis.localStorage) {
  const s = loadStore(store)
  const k = s.keys.find((x) => x.id === id)
  if (k && !k.viaRelay) { k.viaRelay = true; saveStore(s, store) }
}

export type Ping = { ok: boolean; text: string; ms?: number; viaRelay?: boolean }

/** Ping-pong: um chat mínimo com o modelo escolhido; mostra "pong" e a latência ou o erro real. */
export async function pingModel(k: Pick<AIKey, 'provider' | 'baseUrl' | 'key' | 'model' | 'noRelay' | 'viaRelay'>, fetchFn: typeof fetch = fetch, now: () => number = () => performance.now()): Promise<Ping> {
  if (!k.model) return { ok: false, text: 'Escolha um modelo (ou digite um em Modelo personalizado) para testar.' }
  const t0 = now()
  try {
    const { r, viaRelay } = await aiFetch({ baseUrl: baseOf(k), key: k.key, noRelay: k.noRelay, viaRelay: k.viaRelay }, '/chat/completions', {
      method: 'POST', body: JSON.stringify({ model: k.model, messages: [{ role: 'user', content: 'Responda só: pong' }], max_tokens: 16, temperature: 0 }),
    }, fetchFn)
    const ms = Math.round(now() - t0)
    if (!r.ok) return { ok: false, viaRelay, ms, text: `Modelo ${k.model} falhou: HTTP ${r.status} — ${await errText(r)}` }
    const j = await r.json().catch(() => null) as { choices?: { message?: { content?: string } }[] } | null
    const said = (j?.choices?.[0]?.message?.content ?? '').trim()
    if (!j?.choices) return { ok: false, viaRelay, ms, text: `Modelo ${k.model} respondeu algo inesperado.` }
    return { ok: true, viaRelay, ms, text: `Modelo ${k.model} respondeu "${said.slice(0, 40) || '(vazio)'}" em ${ms} ms${viaRelay ? ' (via projetor)' : ''}.` }
  } catch (e) {
    return { ok: false, text: (e as Error).message }
  }
}

/** Testa a chave e lista os modelos (GET /models, compatível com OpenAI). */
export async function listModels(k: Pick<AIKey, 'provider' | 'baseUrl' | 'key' | 'noRelay' | 'viaRelay'>, fetchFn: typeof fetch = fetch, onVia?: (via: boolean) => void, onFree?: (ids: string[]) => void): Promise<string[]> {
  const { r, viaRelay } = await aiFetch({ baseUrl: baseOf(k), key: k.key, noRelay: k.noRelay, viaRelay: k.viaRelay }, '/models', {}, fetchFn)
  onVia?.(viaRelay)
  if (r.status === 401 || r.status === 403) throw new AIHttpError(r.status, `Chave recusada pelo provedor (${r.status}): ${await errText(r)}`)
  if (!r.ok) throw new AIHttpError(r.status, `O provedor respondeu ${r.status}: ${await errText(r)}`)
  type M = { id?: string; name?: string; pricing?: { prompt?: string | number; completion?: string | number } }
  const j = await r.json() as { data?: M[]; models?: M[] }
  onFree?.((j.data ?? j.models ?? []).filter((m) => m.id && m.pricing && Number(m.pricing.prompt) === 0 && Number(m.pricing.completion) === 0).map((m) => m.id!))
  const ids = (j.data ?? j.models ?? []).map((m) => (m.id ?? m.name ?? '').replace(/^models\//, '')).filter(Boolean)
  return [...new Set(ids)].sort()
}

/** Nome curto do que será usado, para mostrar nas telas. */
export function describe(s: AIStore): string {
  if (s.selected !== 'auto') {
    const k = s.keys.find((x) => x.id === s.selected)
    if (k) return `${k.label} · ${k.model}`
  }
  const n = usable(s).length
  return n === 1 ? `${usable(s)[0].label} · ${usable(s)[0].model}` : `automático, ${n} chaves`
}
