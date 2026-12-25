import { describe, expect, it } from 'vitest'
import { dropIndex, moveTo } from './sort'

describe('ordenar arrastando', () => {
  it('leva o item para a posição', () => {
    expect(moveTo(['a', 'b', 'c', 'd'], 3, 0)).toEqual(['d', 'a', 'b', 'c'])
    expect(moveTo(['a', 'b', 'c', 'd'], 0, 2)).toEqual(['b', 'c', 'a', 'd'])
    const xs = ['a', 'b']
    expect(moveTo(xs, 0, 2)).toBe(xs)
    expect(moveTo(xs, -1, 0)).toBe(xs)
  })
  it('acha onde a linha cai pelo centro dela', () => {
    const mids = [20, 60, 100, 140]
    expect(dropIndex(mids, 1, 60)).toBe(1)
    expect(dropIndex(mids, 1, 10)).toBe(0)
    expect(dropIndex(mids, 1, 105)).toBe(2)
    expect(dropIndex(mids, 0, 500)).toBe(3)
  })
})
