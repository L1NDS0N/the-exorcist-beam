import { describe, expect, it } from 'vitest'
import { artOf, codepoints, grouped, metaOf } from './catalog'
import { gameLook, type GameDef } from './games'

const g = (id: string, name: string): GameDef => ({ id, name, about: '', min: 2 })
describe('catalog', () => {
  it('todo jogo conhecido tem categoria', () => {
    for (const id of Object.keys(gameLook)) expect(metaOf(id).cat).toBeTruthy()
  })
  it('codepoints tira o fe0f', () => {
    expect(codepoints('🏳️')).toBe('1f3f3')
    expect(artOf('bomba')).toContain('/1f4a3/128.png')
  })
  it('agrupa, filtra e busca sem acento', () => {
    const list = [g('forca', 'Forca'), g('quiz', 'Quiz Relâmpago'), g('velha', 'Jogo da velha')]
    expect(grouped(list, '', '').map((c) => c.id)).toEqual(['palavras', 'quiz', 'tabuleiro'])
    expect(grouped(list, 'quiz', '')[0].games).toHaveLength(1)
    expect(grouped(list, '', 'relampago')[0].games[0].id).toBe('quiz')
  })
})
