import { beforeEach, describe, expect, it, vi } from 'vitest'
import { bucket, categoryWords, fetchWords, goodWord, sparql, wordExists, IBGE } from './wordsource'

const store = new Map<string, string>()
beforeEach(() => {
  store.clear()
  vi.stubGlobal('localStorage', { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => store.set(k, v) })
})

const sparqlReply = (rows: [string, number][]) => new Response(JSON.stringify({ results: { bindings: rows.map(([l, n]) => ({ l: { value: l }, n: { value: String(n) } })) } }))

describe('banco de palavras', () => {
  it('filtra palavras ruins', () => {
    expect(goodWord('capivara')).toBe(true)
    expect(goodWord('porco-espinho')).toBe(true)
    for (const w of ['Turdus merula', 'casa (objeto)', 'R2D2', 'ONU', 'a', 'Mus musculus']) expect(goodWord(w)).toBe(false)
    expect(goodWord('Sherlock Holmes', 3)).toBe(true)
    expect(goodWord('O Senhor dos Anéis: A Sociedade', 3)).toBe(false)
  })
  it('dificuldade pela popularidade, sem repetir', () => {
    const w = bucket([{ word: 'Leão', n: 300 }, { word: 'leão', n: 10 }, { word: 'Gato', n: 200 }, { word: 'Numbat', n: 30 }, { word: 'Felis catus', n: 400 }], 'Animais')
    expect(w).toEqual([{ word: 'leão', theme: 'Animais', level: 'facil' }, { word: 'gato', theme: 'Animais', level: 'medio' }, { word: 'numbat', theme: 'Animais', level: 'dificil' }])
  })
  it('consulta o Wikidata uma vez e guarda em cache por dias', async () => {
    const f = vi.fn(async () => sparqlReply([['Leão', 300], ['Gato', 200], ['Numbat', 30]]))
    const w = await categoryWords('animais', { fetch: f as never, now: 0 })
    expect(w.map((x) => x.word)).toEqual(['leão', 'gato', 'numbat'])
    expect(String((f.mock.calls[0] as unknown[])[0])).toContain('query.wikidata.org/sparql?format=json')
    await categoryWords('animais', { fetch: f as never, now: 3600_000 })
    expect(f).toHaveBeenCalledTimes(1)
    // venceu e a rede caiu: usa o cache velho
    const down = vi.fn(async () => { throw new Error('offline') })
    expect((await categoryWords('animais', { fetch: down as never, now: 30 * 86400_000 })).length).toBe(3)
  })
  it('sem rede e sem cache: lista vazia (o agente usa o baralho embutido)', async () => {
    const down = vi.fn(async () => new Response('', { status: 503 }))
    expect(await fetchWords(['animais', 'paises'], '', { fetch: down as never })).toEqual([])
    expect(await categoryWords('nada')).toEqual([])
  })
  it('cidades vêm do IBGE e filtra por dificuldade', async () => {
    const f = vi.fn(async (u: string) => {
      expect(u).toBe(IBGE)
      return new Response(JSON.stringify([{ 'municipio-nome': 'Manaus' }, { 'municipio-nome': 'Jaru' }, { 'municipio-nome': 'Alta Floresta D\'Oeste' }]))
    })
    expect((await fetchWords(['cidades'], 'facil', { fetch: f as never })).map((w) => w.word)).toEqual(['Manaus'])
    expect((await fetchWords(['cidades'], 'medio', { fetch: f as never })).map((w) => w.word)).toEqual(['Jaru'])
  })
  it('SPARQL tem rótulo pt e limite', () => {
    const q = sparql({ kind: 'wikidata', where: '?i wdt:P31 wd:Q6256 .', min: 0 })
    expect(q).toContain('"pt"')
    expect(q).toContain('LIMIT 500')
  })
  it('valida no Dicionário Aberto com fallback', async () => {
    const ok = vi.fn(async () => new Response('[{"word":"casa"}]'))
    const no = vi.fn(async () => new Response('[]'))
    const down = vi.fn(async () => { throw new Error('x') })
    expect(await wordExists('Casa', { fetch: ok as never })).toBe(true)
    expect(await wordExists('xpto', { fetch: no as never })).toBe(false)
    expect(await wordExists('casa', { fetch: down as never })).toBeNull()
  })
})
