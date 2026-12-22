import { expect, test } from 'vitest'
import { place } from './tooltip'

const at = (left: number, top: number, width = 40, height = 40) => ({ left, top, width, bottom: top + height })

test('abre acima e centralizado quando cabe', () => {
  expect(place(at(300, 300), 100, 30, 800, 600)).toEqual({ left: 270, top: 262 })
})
test('no topo, abre para baixo', () => {
  expect(place(at(300, 5), 100, 30, 800, 600).top).toBe(53)
})
test('perto das laterais, desliza para dentro', () => {
  expect(place(at(0, 300), 260, 60, 360, 600).left).toBe(8)
  expect(place(at(330, 300), 260, 60, 360, 600).left).toBe(92)
})
test('sem espaço em cima nem embaixo, ainda fica dentro da tela', () => {
  const { top } = place(at(0, 10, 360, 580), 100, 60, 360, 600)
  expect(top).toBeGreaterThanOrEqual(8)
  expect(top + 60).toBeLessThanOrEqual(592)
})
