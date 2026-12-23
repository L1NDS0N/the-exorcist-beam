import { describe, expect, it } from 'vitest'
import { activeFor, append, bubble, backoff, conversations, convOf, hue, mergeHistory, people, preview, summary, totalUnread, type Msg, type Online } from './chat'

const at = '2026-12-21T22:00:00Z'
const u = (name: string, device: Online['device'] = 'pc'): Online => ({ name, device, since: at })

describe('chat', () => {
  it('guarda só as últimas 300 mensagens, com ids únicos', () => {
    let l: Msg[] = []
    for (let i = 0; i < 330; i++) l = append(l, { type: 'chat', from: 'ana', text: String(i), at })
    expect(l).toHaveLength(300)
    expect(l[0].text).toBe('30')
    expect(new Set(l.map((m) => m.id)).size).toBe(300)
  })
  it('resumo de reação com mídia usa o rótulo, nunca "undefined"', () => {
    expect(preview({ kind: 'img', url: 'https://x/a.webp', label: 'gato' })).toBe('🖼️ gato')
    expect(preview({ kind: 'sound', url: 'https://x/vine-boom.mp3' })).toBe('🔊 vine boom')
    expect(preview({ kind: 'img', url: 'http://x/a.webp' })).toBe('')
    expect(preview({ text: 'oi' })).toBe('oi')
  })
  it('junta celular e PC da mesma pessoa', () => {
    const l = [u('ana'), u('ana', 'celular'), u('bia')]
    expect(people(l).map((x) => x.name)).toEqual(['ana', 'bia'])
    expect(summary(l)).toBe('2 pessoas online')
    expect(summary([u('ana')])).toBe('1 pessoa online')
  })
  it('tempo ativo', () => {
    const t = new Date(at).getTime()
    expect(activeFor(at, t - 5000)).toBe('ativo agora') // relógio um pouco atrasado
    expect(activeFor(at, t + 5 * 60000)).toBe('ativo há 5 min')
    expect(activeFor(at, t + 125 * 60000)).toBe('ativo há 2 h')
  })
  it('cor estável e reconexão com espera crescente', () => {
    expect(hue('ana')).toBe(hue('ana'))
    expect([0, 1, 2, 10].map(backoff)).toEqual([1000, 2000, 4000, 15000])
  })
})

describe('conversas privadas', () => {
  it('separa global e DMs, sem duplicar o histórico', () => {
    let l: Msg[] = []
    l = append(l, { type: 'chat', id: 1, from: 'ana', text: 'oi todos', at })
    l = append(l, { type: 'chat', id: 2, from: 'bia', to: 'ana', text: 'psiu', at: '2026-12-21T22:01:00Z' })
    l = append(l, { type: 'chat', id: 2, from: 'bia', to: 'ana', text: 'psiu', at })
    expect(l).toHaveLength(2)
    l = mergeHistory(l, [{ id: 1, from: 'ana', text: 'oi todos', at }, { id: 0 + 3, from: 'ana', to: 'caio', text: 'velha', at: '2026-12-21T21:00:00Z' }])
    expect(l.map((m) => m.text)).toEqual(['velha', 'oi todos', 'psiu'])
    expect(convOf(l[0], 'ana')).toBe('caio')
    expect(convOf(l[2], 'ana')).toBe('bia')
    expect(convOf(l[1], 'ana')).toBe('')
    const c = conversations(l, 'ana', { bia: 2 }, ['davi', 'ana'])
    expect(c.map((x) => x.id)).toEqual(['', 'bia', 'caio', 'davi'])
    expect(c[1].unread).toBe(2)
    expect(totalUnread({ '': 1, bia: 2 })).toBe(3)
  })
})

describe('reações no histórico', () => {
  it('bubble: emoji, imagem, som e texto', () => {
    expect(bubble({ text: '😂', media: 'emoji' })).toEqual({ kind: 'emoji', text: '😂' })
    expect(bubble({ text: '', kind: 'img', url: 'https://api.memegen.link/images/buzz.webp' })).toEqual({ kind: 'img', url: 'https://api.memegen.link/images/buzz.webp', alt: 'reação' })
    expect(bubble({ kind: 'sound', url: 'https://www.myinstants.com/media/sounds/bruh-sound_effect.mp3' })).toEqual({ kind: 'sound', url: 'https://www.myinstants.com/media/sounds/bruh-sound_effect.mp3', name: 'bruh sound effect' })
    expect(bubble({ kind: 'sound', url: 'https://x/a.mp3', label: 'BRUH' })).toMatchObject({ name: 'BRUH' })
    expect(bubble({ text: 'oi' })).toEqual({ kind: 'text', text: 'oi' })
    expect(bubble({ text: '', kind: 'img', url: 'javascript:alert(1)' })).toEqual({ kind: 'text', text: '' })
  })
  it('histórico e eventos trazem a reação com mídia', () => {
    const l = mergeHistory([], [{ id: 901, from: 'ana', at: '2026-01-01T00:00:00Z', kind: 'img', url: 'https://i.imgflip.com/x.jpg' }])
    expect(l[0]).toMatchObject({ kind: 'reaction', media: 'img', url: 'https://i.imgflip.com/x.jpg', text: '' })
    const l2 = append(l, { type: 'reaction', id: 902, from: 'bia', at: '2026-01-01T00:00:01Z', kind: 'sound', url: 'https://x/a.mp3', label: 'a' })
    expect(l2.at(-1)).toMatchObject({ media: 'sound', label: 'a' })
  })
})
