import { describe, expect, it } from 'vitest'
import { activeFor, append, backoff, hue, people, summary, type Msg, type Online } from './chat'

const at = '2026-12-21T22:00:00Z'
const u = (name: string, device: Online['device'] = 'pc'): Online => ({ name, device, since: at })

describe('chat', () => {
  it('guarda só as últimas 100 mensagens, com ids únicos', () => {
    let l: Msg[] = []
    for (let i = 0; i < 130; i++) l = append(l, { type: 'chat', from: 'ana', text: String(i), at })
    expect(l).toHaveLength(100)
    expect(l[0].text).toBe('30')
    expect(new Set(l.map((m) => m.id)).size).toBe(100)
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
