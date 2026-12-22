import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flagFeed, flagPool, ladderPick, markSeen, pickFresh, type Country, type Question, type QuizIndex } from './quizdata'

// o repertório fica fora do app: o teste lê direto do repositório
const raw = import.meta.glob('../../../../data/quiz/**/*.json', { eager: true, query: '?raw', import: 'default' }) as Record<string, string>
const text = (f: string) => raw['../../../../data/quiz/' + f].replace(/\r\n/g, '\n') // autocrlf no Windows
const read = <T,>(f: string): T => JSON.parse(text(f))
const fold = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9]/g, '')

describe('repertório data/quiz', () => {
  const idx = read<QuizIndex>('index.json')
  const paises = read<{ paises: Country[]; continentes: Record<string, string> }>('paises.json')

  it('versão é o hash do conteúdo e os totais batem', async () => {
    const all = [idx.paises.arquivo, ...idx.perguntas.map((c) => c.arquivo)].map(text).join('')
    const h = new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(all)))
    expect(idx.versao).toBe([...h].map((b) => b.toString(16).padStart(2, '0')).join('').slice(0, 12))
    expect(paises.paises.length).toBe(idx.paises.total)
  })

  it('perguntas: ids únicos, 4 opções distintas, dificuldade 1-5, 600+', () => {
    const ids = new Set<string>()
    let total = 0
    for (const c of idx.perguntas) {
      const qs = read<{ perguntas: Question[] }>(c.arquivo).perguntas
      expect(qs.length).toBe(c.total)
      for (const q of qs) {
        expect(ids.has(q.id), q.id).toBe(false)
        ids.add(q.id)
        expect(q.a).toHaveLength(4)
        expect(new Set(q.a.map(fold)).size, q.q).toBe(4)
        expect(q.d).toBeGreaterThanOrEqual(1)
        expect(q.d).toBeLessThanOrEqual(5)
        expect(q.q.length).toBeLessThanOrEqual(240)
        if (q.img) expect(q.img).toMatch(/^https:\/\/upload\.wikimedia\.org\//)
      }
      total += qs.length
    }
    expect(total).toBeGreaterThanOrEqual(600)
  })

  it('países: códigos ISO únicos, continentes conhecidos', () => {
    const codes = new Set(paises.paises.map((p) => p.c))
    expect(codes.size).toBe(paises.paises.length)
    for (const p of paises.paises) {
      expect(p.c).toMatch(/^[a-z]{2}$/)
      expect(paises.continentes[p.ct], p.n).toBeTruthy()
      expect([1, 2, 3]).toContain(p.d)
    }
  })
})

describe('sorteio', () => {
  const store = new Map<string, string>()
  beforeEach(() => {
    store.clear()
    vi.stubGlobal('localStorage', { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => store.set(k, v) })
  })
  const all: Country[] = [
    { c: 'br', n: 'Brasil', cap: 'Brasília', ct: 'ams', d: 1, alt: ['brazil'] },
    { c: 'ar', n: 'Argentina', cap: 'Buenos Aires', ct: 'ams', d: 1 },
    { c: 'uy', n: 'Uruguai', cap: 'Montevidéu', ct: 'ams', d: 1 },
    { c: 'py', n: 'Paraguai', cap: 'Assunção', ct: 'ams', d: 2 },
    { c: 'pt', n: 'Portugal', cap: 'Lisboa', ct: 'eu', d: 1 },
  ]

  it('não repete o que já saiu neste navegador', () => {
    markSeen('flag:br'); markSeen('flag:ar'); markSeen('flag:uy')
    const pool = flagPool(all, { continents: ['ams'], level: 3 })
    expect(pickFresh(pool, (x) => 'flag:' + x.c, new Set())?.c).toBe('py')
    // tudo visto: volta o mais antigo
    markSeen('flag:py')
    expect(pickFresh(pool, (x) => 'flag:' + x.c, new Set())?.c).toBe('br')
  })

  it('monta opções com a certa primeiro e erradas do mesmo continente', () => {
    const f = flagFeed(1, all[0], all, { mode: 'escolha', kind: 'bandeira', continents: [], level: 3 })
    expect(f.a![0]).toBe('Brasil')
    expect(f.a).toHaveLength(4)
    expect(f.a).not.toContain('Portugal')
    expect(f.img).toBe('https://flagcdn.com/w640/br.png')
    const d = flagFeed(1, all[0], all, { mode: 'digitar', kind: 'capital', continents: [], level: 3 })
    expect(d.answers).toEqual(['Brasília'])
    expect(d.id).toBe('cap:br')
  })

  it('escada pede a dificuldade do degrau', () => {
    const qs: Question[] = [1, 2, 3, 4, 5].map((d) => ({ id: `q${d}`, d, q: '?', a: ['a', 'b', 'c', 'd'] }))
    expect(ladderPick(qs, 3, new Set())?.id).toBe('q3')
    expect(ladderPick(qs, 3, new Set(['q3']))?.d).toBe(4)
  })
})
