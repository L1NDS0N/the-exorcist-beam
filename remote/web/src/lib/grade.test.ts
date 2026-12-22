import { describe, expect, it } from 'vitest'
import { clueProblem, tally } from './grade'
import { gameLook } from './games'
import { moveHints } from './aiplayer'

describe('Grade Assombrada', () => {
  const grid = ['CACHORRO', 'PÃO DE AÇÚCAR', 'LUA']
  it('aceita uma palavra que não está na grade', () => {
    expect(clueProblem('Latido', grid)).toBe('')
  })
  it('recusa várias palavras, números e palavras da grade', () => {
    expect(clueProblem('dois nomes', grid)).not.toBe('')
    expect(clueProblem('x1', grid)).not.toBe('')
    expect(clueProblem('cachorrada', grid)).toMatch(/grade/)
    expect(clueProblem('açúcar', grid)).toMatch(/grade/)
    expect(clueProblem('', grid)).not.toBe('')
  })
  it('conta votos sem o passar', () => {
    expect(tally({ a: 3, b: 3, c: -1, d: 0 })).toEqual({ 3: 2, 0: 1 })
  })
})

describe('catálogo', () => {
  it('cada jogo tem emoji e cor próprios', () => {
    const looks = Object.values(gameLook)
    expect(new Set(looks.map((l) => l.emoji)).size).toBe(looks.length)
    expect(new Set(looks.map((l) => l.color)).size).toBe(looks.length)
  })
  it('a IA sabe jogar os jogos novos', () => {
    expect(moveHints.mimica).toBeTruthy()
    expect(moveHints.grade).toMatch(/clue/)
  })
})
