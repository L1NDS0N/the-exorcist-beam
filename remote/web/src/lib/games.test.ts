import { describe, expect, it } from 'vitest'
import { auraOf, cleanCode, faceOf, gameLook, leaderOf, lookOf, names, places, roomInPath, secondsLeft, validNick } from './games'

describe('jogos', () => {
  it('lê o código da sala no endereço', () => {
    expect(roomInPath('/sala/kxpt')).toBe('KXPT')
    expect(roomInPath('/sala/KXPT/')).toBe('KXPT')
    expect(roomInPath('/sala')).toBe('')
    expect(roomInPath('/')).toBeNull()
    expect(roomInPath('/salada/KXPT')).toBeNull()
    expect(cleanCode(' kx-p t9z')).toBe('KXPT')
  })
  it('ordena o placar sem trocar empatados de lugar', () => {
    expect(places([{ id: 'a', score: 5 }, { id: 'b', score: 9 }, { id: 'c', score: 5 }])).toEqual({ b: 0, a: 1, c: 2 })
  })
  it('conta o tempo pelo relógio do projetor', () => {
    expect(secondsLeft(10_000, 4_000, 2_000)).toBe(4)
    expect(secondsLeft(10_000, 9_500, 0)).toBe(1)
    expect(secondsLeft(10_000, 20_000, 0)).toBe(0)
    expect(secondsLeft(undefined, 0, 0)).toBe(0)
  })
  it('junta nomes', () => {
    expect([names([]), names(['Ana']), names(['Ana', 'Bia']), names(['Ana', 'Bia', 'Caio'])]).toEqual(['', 'Ana', 'Ana e Bia', 'Ana, Bia e Caio'])
  })
})

describe('apelido de jogo e cara dos jogos', () => {
  it('valida como o agente', () => {
    expect(validNick('Vó Maria')).toBe(true)
    expect(validNick(' Rainha  do  Lar ')).toBe(true)
    expect(validNick('-x')).toBe(false)
    expect(validNick('a'.repeat(17))).toBe(false)
  })
  it('todo jogo tem emoji; desconhecido cai no dado', () => {
    for (const id of ['adedanha', 'megasenha', 'naval', 'velha', 'quemsou', 'bomba', 'quiz', 'memes', 'oito', 'detetive', 'fuga', 'infiltrado', 'duplas']) expect(gameLook[id].emoji).toBeTruthy()
    expect(lookOf('nada').emoji).toBe('🎲')
  })
})

describe('faixa do topo do telão', () => {
  it('coroa no líder; ninguém com zero', () => {
    expect(leaderOf([{ id: 'a', score: 0 }, { id: 'b', score: 0 }])).toBeUndefined()
    expect(leaderOf([{ id: 'a', score: 5 }, { id: 'b', score: 9 }, { id: 'c', score: 9 }])).toBe('b')
  })
  it('aura esquenta com a sequência e trava no lendário', () => {
    expect([0, 1, 2, 3, 4, 5, 6, 9].map((n) => auraOf(n))).toEqual([undefined, undefined, 'gelo', 'aurora', 'brasa', 'inferno', 'lendario', 'lendario'])
  })
  it('emoji fixo por nome', () => {
    expect(faceOf('Ana')).toBe(faceOf('Ana'))
    expect([...faceOf('Bia')].length).toBe(1)
  })
})

describe('forca e bingo', () => {
  it('têm cara própria e emoji único', async () => {
    expect(gameLook.forca.emoji).toBeTruthy()
    expect(gameLook.bingo.emoji).toBeTruthy()
    const all = Object.values(gameLook).map((l) => l.emoji)
    expect(new Set(all).size).toBe(all.length)
    const { moveHints } = await import('./aiplayer')
    expect(moveHints.forca).toContain('"letter"')
    expect(moveHints.bingo).toContain('ready')
  })
})

describe('termômetro, sequência e uma letra', () => {
  it('têm cara própria e dicas para a IA', async () => {
    for (const id of ['termometro', 'sequencia', 'letra']) expect(gameLook[id].emoji).toBeTruthy()
    const { moveHints } = await import('./aiplayer')
    expect(moveHints.termometro).toContain('"clue"')
    expect(moveHints.letra).toContain('"letter"')
  })
})
