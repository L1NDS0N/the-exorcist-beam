import { describe, expect, it } from 'vitest'
import { AIHttpError, LEGACY_KEY, STORE_KEY, aiFetch, candidates, listModels, pingModel, rememberRelay, loadStore, saveStore, withRotation, type AIKey, type AIStore } from './aikeys'
import { runTurn } from './assistant'

function mem() {
  const m = new Map<string, string>()
  return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v), removeItem: (k: string) => void m.delete(k) }
}
const key = (id: string, extra: Partial<AIKey> = {}): AIKey => ({ id, provider: 'groq', label: id, key: 'k-' + id, model: 'm-' + id, enabled: true, ...extra })
const st = (keys: AIKey[], extra: Partial<AIStore> = {}): AIStore => ({ keys, strategy: 'ordem', selected: 'auto', rr: 0, ...extra })

describe('migração da chave única', () => {
  it('converte hy300.ai em uma chave da lista, sem URL quando é a conhecida', () => {
    const s = mem()
    s.setItem(LEGACY_KEY, JSON.stringify({ provider: 'gemini', baseUrl: 'https://generativelanguage.googleapis.com/v1beta/openai/', model: 'gemini-x', key: 'abc' }))
    const out = loadStore(s)
    expect(out.keys).toHaveLength(1)
    expect(out.keys[0]).toMatchObject({ provider: 'gemini', key: 'abc', model: 'gemini-x', enabled: true })
    expect(out.keys[0].baseUrl).toBeUndefined()
    expect(s.getItem(LEGACY_KEY)).toBeNull()
    expect(JSON.parse(s.getItem(STORE_KEY)!).keys[0].key).toBe('abc')
  })
  it('provedor antigo desconhecido (openai) vira personalizado com a URL guardada', () => {
    const s = mem()
    s.setItem(LEGACY_KEY, JSON.stringify({ provider: 'openai', baseUrl: 'https://api.openai.com/v1', model: 'x', key: 'k' }))
    expect(loadStore(s).keys[0]).toMatchObject({ provider: 'custom', baseUrl: 'https://api.openai.com/v1' })
  })
  it('sem nada guardado, lista vazia', () => {
    expect(loadStore(mem()).keys).toEqual([])
  })
})

describe('revezamento', () => {
  it('precedência segue a ordem e pula desligadas e sem modelo', () => {
    const s = st([key('a', { enabled: false }), key('b', { model: '' }), key('c'), key('d')])
    expect(candidates(s).map((k) => k.id)).toEqual(['c', 'd'])
  })
  it('round robin começa na próxima da vez', () => {
    const s = st([key('a'), key('b'), key('c')], { strategy: 'roundrobin', rr: 1 })
    expect(candidates(s).map((k) => k.id)).toEqual(['b', 'c', 'a'])
  })
  it('balanceamento põe por último quem falhou há menos tempo', () => {
    const s = st([key('a', { failedAt: 200 }), key('b'), key('c', { failedAt: 100 })], { strategy: 'balanceamento' })
    expect(candidates(s, () => 0.5).map((k) => k.id)).toEqual(['b', 'c', 'a'])
  })
  it('chave escolhida fixa usa só ela', () => {
    const s = st([key('a'), key('b')], { selected: 'b' })
    expect(candidates(s).map((k) => k.id)).toEqual(['b'])
  })
  it('cai para a próxima em 429 e marca a falha', async () => {
    const s = mem()
    saveStore(st([key('a'), key('b')]), s)
    const tried: string[] = []
    const r = await withRotation(async (c, k) => { tried.push(k.id); if (k.id === 'a') throw new AIHttpError(429, 'cota'); return c.key }, { store: s, now: () => 42 })
    expect(r).toBe('k-b')
    expect(tried).toEqual(['a', 'b'])
    expect(loadStore(s).keys[0].failedAt).toBe(42)
  })
  it('erro 400 não troca de chave', async () => {
    const s = mem()
    saveStore(st([key('a'), key('b')]), s)
    await expect(withRotation(async () => { throw new AIHttpError(400, 'ruim') }, { store: s })).rejects.toThrow('ruim')
  })
  it('round robin avança a vez a cada chamada', async () => {
    const s = mem()
    saveStore(st([key('a'), key('b')], { strategy: 'roundrobin' }), s)
    const used: string[] = []
    for (let i = 0; i < 3; i++) await withRotation(async (_c, k) => { used.push(k.id) }, { store: s })
    expect(used).toEqual(['a', 'b', 'a'])
  })
  it('sem chave pronta avisa', async () => {
    await expect(withRotation(async () => 1, { store: mem() })).rejects.toThrow('Nenhuma chave')
  })
  it('runTurn sem cfg usa o revezamento', async () => {
    const s = mem()
    saveStore(st([key('a'), key('b', { provider: 'mistral' })]), s)
    const urls: string[] = []
    const fetchFn = (async (url: string) => {
      urls.push(url)
      if (url.includes('groq')) return new Response('quota', { status: 429 })
      return new Response(JSON.stringify({ choices: [{ message: { content: 'oi' } }] }))
    }) as unknown as typeof fetch
    const out = await runTurn({ store: s, tools: [], history: [{ role: 'user', content: 'x' }], fetchFn, callTool: async () => ({ ok: true }) })
    expect(urls).toEqual(['https://api.groq.com/openai/v1/chat/completions', 'https://api.mistral.ai/v1/chat/completions'])
    expect(out.at(-1)).toEqual({ role: 'assistant', content: 'oi' })
  })
})

describe('teste da chave', () => {
  it('lista os modelos do GET /models', async () => {
    const fetchFn = (async (url: string, init: RequestInit) => {
      expect(url).toBe('https://generativelanguage.googleapis.com/v1beta/openai/models')
      expect((init.headers as Record<string, string>).Authorization).toBe('Bearer k')
      return new Response(JSON.stringify({ data: [{ id: 'models/gemini-b' }, { id: 'models/gemini-a' }] }))
    }) as unknown as typeof fetch
    expect(await listModels({ provider: 'gemini', key: 'k' }, fetchFn)).toEqual(['gemini-a', 'gemini-b'])
  })
  it('explica chave recusada e bloqueio de CORS', async () => {
    await expect(listModels({ provider: 'groq', key: 'x' }, (async () => new Response('no', { status: 401 })) as unknown as typeof fetch)).rejects.toThrow('Chave recusada')
    await expect(listModels({ provider: 'nvidia', key: 'x' }, (async () => { throw new TypeError('Failed to fetch') }) as unknown as typeof fetch)).rejects.toThrow('CORS')
  })
})

describe('repasse pelo projetor e ping-pong', () => {
  const cors = () => { throw new TypeError('Failed to fetch') }
  const okJson = (o: unknown, h: Record<string, string> = {}) => new Response(JSON.stringify(o), { status: 200, headers: { 'Content-Type': 'application/json', ...h } })

  it('cai no repasse quando a chamada direta dá erro de rede/CORS', async () => {
    const calls: { url: string; body?: string }[] = []
    const fetchFn = (async (url: string, init?: RequestInit) => {
      calls.push({ url, body: init?.body as string })
      if (url !== '/api/ai/relay') cors()
      return okJson({ data: [{ id: 'auto/coding:free' }] }, { 'X-AI-Relay': '1' })
    }) as unknown as typeof fetch
    const { r, viaRelay } = await aiFetch({ baseUrl: 'https://www.freeai.com/api/v1/', key: 'sk' }, '/models', {}, fetchFn)
    expect(viaRelay).toBe(true)
    expect(r.ok).toBe(true)
    expect(calls.map((c) => c.url)).toEqual(['https://www.freeai.com/api/v1/models', '/api/ai/relay'])
    expect(JSON.parse(calls[1].body!)).toEqual({ base: 'https://www.freeai.com/api/v1', path: '/models', method: 'GET', key: 'sk', body: '' })
  })

  it('vai direto ao repasse quando já lembrado e não repassa com o repasse desligado ou http', async () => {
    const urls: string[] = []
    const fetchFn = (async (url: string) => { urls.push(url); if (url !== '/api/ai/relay') cors(); return okJson({}, { 'X-AI-Relay': '1' }) }) as unknown as typeof fetch
    await aiFetch({ baseUrl: 'https://x.ai/v1', key: 'k', viaRelay: true }, '/models', {}, fetchFn)
    expect(urls).toEqual(['/api/ai/relay'])
    await expect(aiFetch({ baseUrl: 'https://x.ai/v1', key: 'k', noRelay: true }, '/models', {}, fetchFn)).rejects.toThrow('Usar o projetor como repasse')
    await expect(aiFetch({ baseUrl: 'http://localhost:11434/v1', key: '' }, '/models', {}, fetchFn)).rejects.toThrow('CORS')
  })

  it('ping-pong mostra pong e latência, ou o erro real do provedor', async () => {
    let t = 0
    const now = () => (t += 120)
    const ok = (async () => okJson({ choices: [{ message: { content: 'pong' } }] })) as unknown as typeof fetch
    const p = await pingModel({ provider: 'custom', baseUrl: 'https://www.freeai.com/api/v1', key: 'k', model: 'auto/coding:free' }, ok, now)
    expect(p).toMatchObject({ ok: true, ms: 120 })
    expect(p.text).toContain('"pong"')
    const bad = (async () => new Response(JSON.stringify({ error: { message: 'model not found' } }), { status: 404 })) as unknown as typeof fetch
    const e = await pingModel({ provider: 'groq', key: 'k', model: 'x' }, bad, now)
    expect(e.ok).toBe(false)
    expect(e.text).toContain('HTTP 404')
    expect(e.text).toContain('model not found')
    expect((await pingModel({ provider: 'groq', key: 'k', model: '' }, ok)).ok).toBe(false)
  })

  it('ping funciona pelo repasse mesmo sem lista de modelos', async () => {
    const fetchFn = (async (url: string) => { if (url !== '/api/ai/relay') cors(); return okJson({ choices: [{ message: { content: 'pong' } }] }, { 'X-AI-Relay': '1' }) }) as unknown as typeof fetch
    const p = await pingModel({ provider: 'custom', baseUrl: 'https://www.freeai.com/api/v1', key: 'k', model: 'auto/coding:free' }, fetchFn)
    expect(p).toMatchObject({ ok: true, viaRelay: true })
  })

  it('lembra o repasse por chave', () => {
    const mem = new Map<string, string>()
    const st = { getItem: (k: string) => mem.get(k) ?? null, setItem: (k: string, v: string) => { mem.set(k, v) }, removeItem: (k: string) => { mem.delete(k) } }
    saveStore({ keys: [{ id: 'a', provider: 'custom', label: 'F', key: 'k', model: 'm', enabled: true }], strategy: 'ordem', selected: 'auto', rr: 0 }, st)
    rememberRelay('a', st)
    expect(loadStore(st).keys[0].viaRelay).toBe(true)
  })
})
