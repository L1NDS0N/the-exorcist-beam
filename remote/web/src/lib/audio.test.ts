import { describe, expect, it } from 'vitest'
import { PROFILES, dbLabel, fitBands, hzLabel } from './audio'

describe('perfis de som', () => {
  it('tem os perfis do agente, Desligado primeiro', () => {
    expect(PROFILES.map((p) => p.id)).toEqual(['off', 'voice', 'movie', 'music', 'night', 'loud', 'custom'])
  })
  it('formata frequência e ganho', () => {
    expect(hzLabel(60)).toBe('60 Hz')
    expect(hzLabel(2400)).toBe('2,4 kHz')
    expect(dbLabel(3)).toBe('+3 dB')
    expect(dbLabel(-2.5)).toBe('-2,5 dB')
    expect(dbLabel(0)).toBe('0 dB')
  })
  it('ajusta bandas ao tamanho e à faixa', () => {
    expect(fitBands([20, -20, 1], 4)).toEqual([12, -12, 1, 0])
    expect(fitBands(null, 2)).toEqual([0, 0])
  })
})
