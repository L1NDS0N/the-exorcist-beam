import { describe, expect, it } from 'vitest'
import { coreText, killQuestion, killTip, sortProcs } from './procs'

describe('encerrar processo', () => {
  it('tooltip explica protecao', () => {
    expect(killTip({ pid: 9, name: 'Painel', rssMB: 1, protected: 'É o próprio agente do painel' })).toBe('Protegido: É o próprio agente do painel')
    expect(killTip({ pid: 9, name: 'VLC', rssMB: 1 })).toBe('Encerrar processo')
  })
  it('confirmacao cita nome e pid', () => {
    expect(killQuestion({ pid: 42, name: 'VLC', rssMB: 1 })).toContain('VLC (pid 42)')
  })
})

describe('memória por app e núcleos', () => {
  const l = [{ pid: 1, name: 'Zeta', rssMB: 200, pssMB: 50 }, { pid: 2, name: 'Água', rssMB: 150, pssMB: 100 }, { pid: 3, name: 'Beta', rssMB: 70 }]
  const pids = (by: 'name' | 'pss' | 'rss') => sortProcs(l, by).map((p) => p.pid)
  it('ordena por nome, PSS (com RSS de reserva) e RSS', () => {
    expect(pids('name')).toEqual([2, 3, 1])
    expect(pids('pss')).toEqual([2, 3, 1])
    expect(pids('rss')).toEqual([1, 2, 3])
    expect(l[0].pid).toBe(1)
  })
  it('descreve o núcleo', () => {
    const c = { id: 0, online: true, pct: 33.6, mhz: 1200, maxMhz: 1512 }
    expect(coreText(c)).toBe('34% · 1,20 GHz')
    expect(coreText({ ...c, mhz: 0 })).toBe('34%')
    expect(coreText({ ...c, online: false })).toBe('desligado')
  })
})
