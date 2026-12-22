import { describe, expect, it } from 'vitest'
import { dicebear, giphyResults, photoError, randomSeeds, shown } from './profile'

describe('perfil', () => {
  it('valida a URL da foto como o servidor', () => {
    expect(photoError('')).toBeNull()
    expect(photoError('https://x.com/a.gif')).toBeNull()
    expect(photoError('https://x.com/a.webp?x=1')).toBeNull()
    expect(photoError('http://x.com/a.png')).toMatch(/https/)
    expect(photoError('javascript:alert(1)')).toMatch(/https/)
    expect(photoError('https://u:p@x.com/a.png')).toBe('Endereço inválido')
    expect(photoError('nada')).toBe('Endereço inválido')
  })
  it('DiceBear sem chave e seeds aleatórias', () => {
    expect(dicebear('bottts', 'a b')).toBe('https://api.dicebear.com/9.x/bottts/svg?seed=a%20b')
    let i = 0
    expect(randomSeeds(3, () => [0.1, 0.2, 0.3][i++])).toHaveLength(3)
  })
  it('lê resultados do GIPHY preferindo WebP', () => {
    const r = giphyResults({ data: [{ id: '1', title: 't', images: { original: { url: 'https://g/a.gif', webp: 'https://g/a.webp' }, fixed_width_small: { url: 'https://g/s.gif' } } }, { id: '2', title: 'x', images: {} }] })
    expect(r).toEqual([{ id: '1', title: 't', thumb: 'https://g/s.gif', url: 'https://g/a.webp' }])
  })
  it('nome exibido', () => {
    expect(shown({ name: 'ana', display: 'Ana Clara' })).toBe('Ana Clara')
    expect(shown({ name: 'ana' })).toBe('ana')
  })
})
