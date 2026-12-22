import { describe, expect, it } from 'vitest'
import { goodPair, parsePairs } from './termometro'
import { plain } from './letra'

describe('réguas do termômetro', () => {
  it('lê pares e recusa números ou lados iguais', () => {
    expect(parsePairs('Frio | Quente\nBarato ↔ Caro\n1 | 2\nIgual | igual\nsó um')).toEqual([{ a: 'Frio', b: 'Quente' }, { a: 'Barato', b: 'Caro' }])
    expect(goodPair('x'.repeat(29), 'y')).toBeNull()
  })
  it('uma letra: tira acento e o que não é letra', () => {
    expect(plain('Jabuti-cába!')).toBe('JABUTICABA')
  })
})
