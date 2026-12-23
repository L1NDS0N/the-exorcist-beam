import { describe, expect, it } from 'vitest'
import { face, suitInfo, suitName } from './descarta'

describe('Descarta! cartas', () => {
  it('lê número, ação e coringa', () => {
    expect(face('s7')).toMatchObject({ suit: 's', label: '7', name: '7 de Sol', points: 7, wild: false })
    expect(face('oP')).toMatchObject({ label: '⦸', name: 'Pula de Onda', points: 20 })
    expect(face('rD').label).toBe('+2')
    expect(face('*Q')).toMatchObject({ wild: true, suit: undefined, name: 'Coringa +4', points: 50 })
    expect(face('*W').color).toBe('#222')
  })
  it('cada naipe tem cor e forma próprias', () => {
    const v = Object.values(suitInfo)
    expect(new Set(v.map((x) => x.color)).size).toBe(4)
    expect(new Set(v.map((x) => x.path)).size).toBe(4)
    expect(suitName('f')).toBe('Folha')
    expect(suitName('x')).toBe('')
  })
})
