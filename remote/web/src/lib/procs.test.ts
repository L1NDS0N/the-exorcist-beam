import { describe, expect, it } from 'vitest'
import { killQuestion, killTip } from './procs'

describe('encerrar processo', () => {
  it('tooltip explica protecao', () => {
    expect(killTip({ pid: 9, name: 'Painel', rssMB: 1, protected: 'É o próprio agente do painel' })).toBe('Protegido: É o próprio agente do painel')
    expect(killTip({ pid: 9, name: 'VLC', rssMB: 1 })).toBe('Encerrar processo')
  })
  it('confirmacao cita nome e pid', () => {
    expect(killQuestion({ pid: 42, name: 'VLC', rssMB: 1 })).toContain('VLC (pid 42)')
  })
})
