import { describe, expect, it } from 'vitest'
import { Breaker, LineMemory, TalkGate, fallbackMove, loadTalk, retryAfterMs, similar } from './aibudget'
import { aiStep } from './aiplayer'
import type { RoomState } from './games'

const base = { now: 0, phase: 'a', idle: false, over: false }

describe('limite de falação', () => {
  it('Pouca é o padrão e Desligada nunca fala', () => {
    expect(loadTalk({ getItem: () => null })).toBe('pouca')
    expect(new TalkGate().allow({ ...base, talk: 'off' })).toBe(false)
  })
  it('no máximo uma fala por intervalo e por fase, mesmo na Zoeira', () => {
    const g = new TalkGate()
    expect(g.allow({ ...base, talk: 'zoeira' })).toBe(true)
    g.spoke(base)
    expect(g.allow({ ...base, now: 5_000, phase: 'b', talk: 'zoeira' })).toBe(false)
    expect(g.allow({ ...base, now: 25_000, phase: 'a', talk: 'zoeira' })).toBe(false)
    expect(g.allow({ ...base, now: 25_000, phase: 'b', talk: 'zoeira' })).toBe(true)
  })
  it('espera rende só uma fala; fim de jogo só uma despedida', () => {
    const g = new TalkGate()
    const idle = { ...base, idle: true, phase: 'x' }
    g.spoke(idle)
    expect(g.allow({ ...idle, now: 99_000, phase: 'y', talk: 'normal' })).toBe(false)
    const end = { ...base, over: true }
    expect(g.allow({ ...end, talk: 'pouca' })).toBe(true)
    g.spoke(end)
    expect(g.allow({ ...end, now: 999_000, talk: 'zoeira' })).toBe(false)
  })
})

describe('sem repetição', () => {
  it('pega frases iguais ou quase iguais', () => {
    expect(similar('Ganhei de lavada! Quem vai me pagar o sorvete? 🍦', 'ganhei de lavada, quem vai me pagar o sorvete')).toBe(true)
    expect(similar('Eita, o patrão tá enrolando!', 'Eita, o patrao ta enrolando!!')).toBe(true)
    expect(similar('Boa jogada, Ana!', 'Agora eu vou ganhar essa')).toBe(false)
    const m = new LineMemory(2)
    m.add('um'); m.add('dois'); m.add('tres')
    expect(m.lines).toEqual(['dois', 'tres'])
  })
})

describe('backoff e disjuntor', () => {
  it('dobra a espera, respeita Retry-After e abre depois de N falhas', () => {
    const b = new Breaker(3, 1000)
    b.fail(0); expect(b.canCall(999)).toBe(false); expect(b.canCall(1000)).toBe(true)
    b.fail(1000, retryAfterMs('30')); expect(b.canCall(20_000)).toBe(false); expect(b.canCall(31_000)).toBe(true)
    b.fail(31_000); expect(b.open).toBe(true); expect(b.canCall(1e12)).toBe(false)
    b.reset(); expect(b.canCall(0)).toBe(true)
  })
  it('lê Retry-After em data HTTP', () => {
    expect(retryAfterMs(new Date(10_000).toUTCString(), 4_000)).toBe(6_000)
    expect(retryAfterMs(null)).toBeUndefined()
  })
})

describe('jogada simples sem IA', () => {
  it('escolhe opção, letra ou fica quieta', () => {
    expect(fallbackMove('bandeiras', { phase: 'ask', q: { opts: ['a', 'b'] } }, () => 0.9)).toEqual({ kind: 'pick', data: 1 })
    expect(fallbackMove('forca', { phase: 'play', used: ['A', 'E'] })).toEqual({ kind: 'letter', data: 'O' })
    expect(fallbackMove('detetive', { phase: 'day' })).toBeNull()
  })
})

const room: RoomState = {
  code: 'ABCD', phase: 'playing', host: 'p1', you: 'p1', control: true, now: 0,
  players: [{ id: 'p1', name: 'Ana', guest: false, online: true, score: 0 }, { id: 'p2', name: 'IA', guest: true, online: true, score: 0, ai: true }],
  game: { id: 'quiz', name: 'Quiz', about: '', min: 2 }, aiMood: 'zoeira', aiId: 'p2', aiView: { phase: 'ask' }, chat: [],
}
const cfg = { provider: 'custom' as const, baseUrl: 'http://x', model: 'm', key: '' }
const reply = (calls: object[]) => async () => new Response(JSON.stringify({ choices: [{ message: { content: null, tool_calls: calls } }] }))
const fala = (t: string) => ({ id: 'f', type: 'function', function: { name: 'falar', arguments: JSON.stringify({ texto: t }) } })

describe('passo da IA econômico', () => {
  it('não chama o modelo sem jogada nem fala permitida', async () => {
    let n = 0
    const f = (async () => { n++; return new Response('{}') }) as unknown as typeof fetch
    expect(await aiStep(room, () => {}, cfg, f, { talk: false, move: false })).toBe(false)
    expect(n).toBe(0)
  })
  it('recusa fala repetida e manda as recentes no pedido', async () => {
    const m = new LineMemory()
    m.add('Quem vai me pagar o sorvete?')
    const sent: unknown[] = []
    let body = ''
    const f = (async (_u: string, init: RequestInit) => { body = String(init.body); return reply([fala('Quem vai me pagar o sorvete?!')])() }) as unknown as typeof fetch
    await aiStep(room, (x) => sent.push(x), cfg, f, { memory: m })
    expect(sent).toEqual([])
    expect(body).toContain('NÃO repita')
    expect(body).toContain('"temperature":0.9')
  })
  it('sem permissão de falar, nem oferece a ferramenta falar', async () => {
    let body = ''
    const f = (async (_u: string, init: RequestInit) => { body = String(init.body); return reply([])() }) as unknown as typeof fetch
    await aiStep(room, () => {}, cfg, f, { talk: false })
    expect(body).not.toContain('"falar"')
  })
})

describe('OpenRouter só com modelos gratuitos', async () => {
  const { freeOn, isFree, modelsFor, usable, withRotation, AIHttpError, emptyStore, saveStore } = await import('./aikeys')
  const k = { id: 'k', provider: 'openrouter' as const, label: 'OR', key: 'x', model: 'a/b', enabled: true, models: ['a/b', 'c/d:free', 'e/f', 'g/h:free'], freeModels: ['e/f'] }
  it('filtra, liga por padrão e recusa modelo pago', () => {
    expect(freeOn(k)).toBe(true)
    expect(freeOn({ provider: 'groq' })).toBe(false)
    expect(modelsFor(k)).toEqual(['c/d:free', 'e/f', 'g/h:free'])
    expect(isFree(k, 'auto/coding:free')).toBe(true)
    expect(usable({ ...emptyStore(), keys: [k] })).toEqual([])
    expect(usable({ ...emptyStore(), keys: [{ ...k, freeOnly: false }] })).toHaveLength(1)
  })
  it('no 429 tenta outro modelo :free da mesma chave', async () => {
    const mem = new Map<string, string>()
    const store = { getItem: (x: string) => mem.get(x) ?? null, setItem: (x: string, v: string) => { mem.set(x, v) }, removeItem: (x: string) => { mem.delete(x) } }
    saveStore({ ...emptyStore(), keys: [{ ...k, model: 'c/d:free' }] }, store)
    const tried: string[] = []
    const r = await withRotation(async (c) => { tried.push(c.model); if (c.model === 'c/d:free') throw new AIHttpError(429, 'cota'); return c.model }, { store })
    expect(r).toBe('e/f')
    expect(tried).toEqual(['c/d:free', 'e/f'])
  })
})
