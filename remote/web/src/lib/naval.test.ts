import { describe, expect, it } from 'vitest'
import { cellQuad, fits, occupied, randomFleet, rotate, sectorPoint, type Pt, type Ship } from './naval'

describe('batalha naval', () => {
  it('frota aleatória sempre cabe e não sobrepõe', () => {
    for (let n = 0; n < 200; n++) {
      const f = randomFleet([5, 4, 3, 3, 2], 10, 10)
      expect(f.map((s) => s.len)).toEqual([5, 4, 3, 3, 2])
      f.forEach((s, i) => expect(fits(s, 10, 10, occupied(f, i))).toBe(true))
    }
  })

  it('não deixa sair da grade nem ficar em cima', () => {
    const taken = occupied([{ x: 0, y: 0, len: 3 }])
    expect(fits({ x: 4, y: 0, len: 3 }, 6, 6, new Set())).toBe(false)
    expect(fits({ x: 1, y: 0, len: 2, v: true }, 6, 6, taken)).toBe(false)
    expect(fits({ x: 0, y: 1, len: 3 }, 6, 6, taken)).toBe(true) // encostar pode
  })

  it('girar recua quando bate na borda', () => {
    const ships: Ship[] = [{ x: 0, y: 4, len: 3 }]
    expect(rotate(ships, 0, 6, 6)).toEqual({ x: 0, y: 3, len: 3, v: true })
    expect(rotate([{ x: 0, y: 0, len: 6 }], 0, 6, 1)).toBeNull()
  })

  it('casas do setor cobrem o trapézio inteiro', () => {
    const c: [Pt, Pt, Pt, Pt] = [[-1, -1], [1, -1], [0.5, 0], [-0.5, 0]]
    expect(sectorPoint(c, 0.5, 0)).toEqual([0, -1])
    expect(sectorPoint(c, 1, 1)).toEqual([0.5, 0])
    const q = cellQuad(c, 4, 2, 3, 1)
    expect(q[2]).toEqual([0.5, 0])
    expect(q[0]).toEqual([0.375, -0.5])
  })
})
