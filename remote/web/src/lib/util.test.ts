import { describe, expect, it } from 'vitest'
import { fold, shuffle } from './util'

describe('util', () => {
  it('fold tira acento e caixa', () => expect(fold('Ação ÉPICA')).toBe('acao epica'))
  it('shuffle devolve as mesmas cartas sem mexer na lista original', () => {
    const xs = [1, 2, 3, 4, 5]
    const out = shuffle(xs, () => 0)
    expect(xs).toEqual([1, 2, 3, 4, 5])
    expect(out).toEqual([2, 3, 4, 5, 1])
  })
})
