import { describe, expect, it } from 'vitest'
import { aiTrios, byLevel, fallback, loadBank, parseTrios, problems, valid, type Trio } from './pistas'

const data = import.meta.glob('../../../../data/pistas/*.json', { eager: true, import: 'default' }) as Record<string, unknown>
const file = (n: string) => data['../../../../data/pistas/' + n]
const mem = () => { const m = new Map<string, string>(); return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => { m.set(k, v) } } }
const cfg = { provider: 'custom' as const, baseUrl: 'http://ia', model: 'm', key: '' }
const reply = (o: unknown) => new Response(JSON.stringify({ choices: [{ message: { content: '```json\n' + JSON.stringify(o) + '\n```' } }] }))

describe('regras das pistas', () => {
  it('recusa pista que entrega', () => {
    expect(problems({ w: 'Banana', d: 1, cat: 'x', pistas: ['Tem gente que escorrega nela.', 'Vem em penca.', 'Macaco come.'] })).toContain('pista 1: pronome ou artigo que denuncia a resposta')
    expect(valid({ w: 'Banana', d: 1, cat: 'x', pistas: ['É escorregadio.', 'É uma fruta amarela.', 'Macaco come.'] })).toBe(false)
    expect(valid({ w: 'Banana', d: 1, cat: 'x', pistas: ['É escorregadio.', 'Tem bananeira.', 'Macaco come.'] })).toBe(false)
    expect(valid({ w: 'Banana', d: 1, cat: 'x', pistas: ['É escorregadio.', 'Vem em penca na feira.', 'Macaco descasca antes de comer.'] })).toBe(true)
  })
  it('reserva embutida passa nas regras', () => {
    for (const t of fallback) expect(problems(t), t.w).toEqual([])
    expect(fallback.length).toBeGreaterThanOrEqual(30)
  })
  it('banco do repositório: válido, sem repetidas, com índice certo', () => {
    const idx = file('index.json') as { version: number; files: string[] }
    expect([...idx.files].sort()).toEqual(Object.keys(data).map((k) => k.split('/').pop()!).filter((f) => f !== 'index.json').sort())
    const all: Trio[] = idx.files.flatMap((f) => file(f) as Trio[])
    const bad = all.map((t) => [t.w, problems(t)] as const).filter(([, p]) => p.length)
    expect(bad).toEqual([])
    const words = all.map((t) => t.w.toLowerCase())
    expect(words.filter((w, i) => words.indexOf(w) !== i)).toEqual([])
    expect(all.length).toBeGreaterThanOrEqual(1000)
    expect(byLevel(all, 'dificil').length).toBeGreaterThan(50)
  })
})

describe('banco e IA', () => {
  it('cacheia o banco por versão e cai na reserva sem rede', async () => {
    const s = mem()
    let calls = 0
    const f = (async (u: string) => { calls++; return new Response(JSON.stringify(u.endsWith('index.json') ? { version: 3, files: ['a.json'] } : fallback.slice(0, 5))) }) as unknown as typeof fetch
    expect((await loadBank(f, s)).length).toBe(5)
    expect((await loadBank(f, s)).length).toBe(5)
    expect(calls).toBe(3) // 2a vez só o índice
    expect(await loadBank((async () => { throw new Error('off') }) as unknown as typeof fetch, mem())).toBe(fallback)
  })
  it('lê JSON com cercas e repete só o que falhou', async () => {
    expect(parseTrios('blá {"trios":[{"w":"x"}]} fim')).toHaveLength(1)
    const asks: string[] = []
    const good = { w: 'Anel', d: 1, cat: 'objetos', pistas: ['Pode cair mesmo sendo de ouro.', 'Dá voltas sem sair do canto.', 'Vai no dedo no casamento.'] }
    const bad = { w: 'Banana', d: 1, cat: 'comidas', pistas: ['Tem gente que escorrega nela.', 'Vem em penca.', 'Macaco come.'] }
    const fixed = { ...bad, pistas: ['É escorregadio.', 'Vem em penca na feira.', 'Macaco descasca antes de comer.'] }
    let n = 0
    const f = (async (_u: string, init: RequestInit) => { asks.push(JSON.parse(String(init.body)).messages[1].content); return reply({ trios: n++ ? [fixed] : [good, bad] }) }) as unknown as typeof fetch
    const out = await aiTrios(['Anel', 'Banana'], 2, { cfg, fetchFn: f })
    expect(out.map((t) => t.w)).toEqual(['Anel', 'Banana'])
    expect(asks[1]).toContain('Banana')
    expect(asks[1]).not.toContain('Anel')
  })
})
