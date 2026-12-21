import { describe, expect, it } from 'vitest'
import { points, push, type Sample } from './series'

describe('series', () => {
  it('push limita o tamanho', () => {
    let l: Sample[] = []
    for (let i = 0; i < 5; i++) l = push(l, { t: i, temp: 1, cpu: 1, ram: 1 }, 3)
    expect(l.map((x) => x.t)).toEqual([2, 3, 4])
  })
  it('points escala e ignora nulos', () => {
    expect(points([0, null, 100], 10, 10, 0, 100)).toBe('0.0,10.0 10.0,0.0')
    expect(points([5], 10, 10, 0, 100)).toBe('')
    expect(points([200, -5], 10, 10, 0, 100)).toBe('0.0,0.0 10.0,10.0')
  })
})
