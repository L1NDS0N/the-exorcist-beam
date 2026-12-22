import { beforeEach, describe, expect, it, vi } from 'vitest'
import { CDN, RAW, deckEntries, deckIndex, drawCards, withDeck } from './decks'

const store = new Map<string, string>()
beforeEach(() => {
  store.clear()
  vi.stubGlobal('localStorage', { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => store.set(k, v) })
})

const index = (hash = 'h1') => ({
  schema: 1, version: 'v', decks: [
    { id: 'animais', title: 'Animais', games: ['megasenha', 'rabisco'], path: 'animais.json', count: 3, levels: [1, 1, 1], hash },
    { id: 'quiz', title: 'Enigmas', games: ['quiz'], path: 'quiz.json', count: 1, levels: [0, 1, 0], hash: 'q' },
  ],
})
const animais = { entries: [{ w: 'gato', d: 1 }, { w: 'capivara', d: 2, alt: ['capivara-comum'] }, { w: 'ornitorrinco', d: 3 }] }
const ok = (j: unknown) => new Response(JSON.stringify(j))

function server(routes: Record<string, () => Response>) {
  return vi.fn(async (url: string) => {
    for (const [k, r] of Object.entries(routes)) if (url.startsWith(k)) return r()
    throw new Error('offline ' + url)
  })
}

describe('repertório estático', () => {
  it('busca no jsDelivr e guarda o baralho pelo hash', async () => {
    const f = server({ [CDN + 'index.json']: () => ok(index()), [CDN + 'animais.json']: () => ok(animais) })
    const e = await deckEntries('animais', { fetch: f as never, now: 0 })
    expect(e.map((x) => x.w)).toEqual(['gato', 'capivara', 'ornitorrinco'])
    expect(f.mock.calls.map((c) => c[0])).toContain(CDN + 'animais.json?v=h1')
    await deckEntries('animais', { fetch: f as never, now: 1000 })
    expect(f).toHaveBeenCalledTimes(2) // índice e baralho em cache
  })

  it('cai no raw.githubusercontent quando o CDN falha', async () => {
    const f = server({ [RAW + 'index.json']: () => ok(index()), [RAW + 'animais.json']: () => ok(animais) })
    expect(await deckEntries('animais', { fetch: f as never })).toHaveLength(3)
  })

  it('stale-while-revalidate: índice velho responde na hora e hash novo baixa de novo', async () => {
    let hash = 'h1'
    const f = server({ [CDN + 'index.json']: () => ok(index(hash)), [CDN + 'animais.json']: () => ok(animais) })
    await deckEntries('animais', { fetch: f as never, now: 0 })
    hash = 'h2'
    const idx = await deckIndex({ fetch: f as never, now: 7 * 3600_000 })
    expect(idx?.decks[0].hash).toBe('h1') // respondeu do cache
    await new Promise((r) => setTimeout(r, 0))
    await deckEntries('animais', { fetch: f as never, now: 7 * 3600_000 })
    expect(f.mock.calls.map((c) => c[0])).toContain(CDN + 'animais.json?v=h2')
  })

  it('offline: usa o cache; sem cache, lista vazia (agente usa o embutido)', async () => {
    const off = vi.fn(async () => { throw new Error('offline') })
    expect(await drawCards('megasenha', [], '', { fetch: off as never })).toEqual([])
    const f = server({ [CDN + 'index.json']: () => ok(index()), [CDN + 'animais.json']: () => ok(animais) })
    await deckEntries('animais', { fetch: f as never, now: 0 })
    expect(await deckEntries('animais', { fetch: off as never, now: 0 })).toHaveLength(3)
  })

  it('sorteia pelo jogo e pela dificuldade, com variantes e tema', async () => {
    const f = server({ [CDN + 'index.json']: () => ok(index()), [CDN + 'animais.json']: () => ok(animais), [CDN + 'quiz.json']: () => ok({ entries: [{ w: 'frozen', d: 2, hint: 'Filme', emoji: '❄️👸' }] }) })
    const all = await drawCards('megasenha', [], '', { fetch: f as never })
    expect(all.map((c) => c.word).sort()).toEqual(['capivara', 'gato', 'ornitorrinco'])
    expect(f.mock.calls.some((c) => String(c[0]).includes('quiz.json'))).toBe(false) // só baralhos do jogo
    const med = await drawCards('megasenha', [], 'medio', { fetch: f as never })
    expect(med).toEqual([{ word: 'capivara', theme: 'Animais', d: 2, alt: ['capivara-comum'], hint: undefined, emoji: undefined }])
    const q = await drawCards('quiz', ['quiz'], '', { fetch: f as never })
    expect(q[0]).toMatchObject({ word: 'frozen', emoji: '❄️👸', hint: 'Filme' })
    expect(await drawCards('megasenha', [], '', { fetch: f as never, max: 2 })).toHaveLength(2)
  })

  it('tema fora do embutido vira "" para o agente ter fallback', async () => {
    const f = server({ [CDN + 'index.json']: () => ok(index()), [CDN + 'animais.json']: () => ok(animais) })
    expect((await withDeck('megasenha', { theme: 'animais', level: '' }, { fetch: f as never })).theme).toBe('animais')
    const o = await withDeck('megasenha', { theme: 'tecnologia', level: '' }, { fetch: f as never })
    expect(o.theme).toBe('')
    expect(o.cards).toEqual([])
  })
})
