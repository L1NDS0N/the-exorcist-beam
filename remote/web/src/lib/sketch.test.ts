import { describe, expect, it } from 'vitest'
import { Throttle, points, simplify, toGrid } from './sketch'

describe('sketch', () => {
  it('simplifica uma reta para as pontas e mantém a curva', () => {
    const line = Array.from({ length: 50 }, (_, i) => [i * 10, i * 10]).flat()
    expect(simplify(line)).toEqual([0, 0, 490, 490])
    const corner = [0, 0, 100, 0, 200, 0, 200, 100, 200, 200]
    expect(simplify(corner)).toEqual([0, 0, 200, 0, 200, 200])
  })
  it('converte para a grade 0..1000 sem sair do quadro', () => {
    expect(toGrid(150, 75, 300, 300)).toEqual([500, 250])
    expect(toGrid(-5, 999, 300, 300)).toEqual([0, 1000])
  })
  it('manda pedaços no máximo a cada intervalo e marca o traço novo', () => {
    let t = 0
    const sent: [number[], boolean][] = []
    const th = new Throttle((c, f) => sent.push([c, f]), 200, () => t)
    th.start()
    th.add(1, 1) // primeiro ponto sai na hora
    th.add(2, 2); th.add(2, 2); th.add(3, 9)
    expect(sent).toEqual([[[1, 1], true]])
    t = 250
    th.add(4, 4)
    th.flush()
    expect(sent[1]).toEqual([[2, 2, 3, 9, 4, 4], false])
    expect(sent.length).toBe(2)
    expect(points([{ c: 0, w: 1, p: [1, 1, 2, 2] }])).toBe(2)
  })
})
