import { describe, expect, it } from 'vitest'
import { allowed, defaultShortcuts, move, normalize, toggle } from './shortcuts'

describe('atalhos', () => {
  it('normalize: padrao quando invalido; remove desconhecidos e repetidos', () => {
    expect(normalize(null)).toEqual(defaultShortcuts)
    expect(normalize(['hdmi', 'xyz', 'hdmi', 'mute'])).toEqual(['hdmi', 'mute'])
    expect(normalize([])).toEqual([])
  })
  it('move e toggle', () => {
    expect(move(['a', 'b', 'c'] as never, 'b' as never, -1)).toEqual(['b', 'a', 'c'])
    expect(move(['hdmi', 'mute'], 'hdmi', -1)).toEqual(['hdmi', 'mute'])
    expect(toggle(['hdmi'], 'mute')).toEqual(['hdmi', 'mute'])
    expect(toggle(['hdmi', 'mute'], 'hdmi')).toEqual(['mute'])
  })
})

describe('modo convidado', () => {
  it('esconde os atalhos que o agente barra e mantém a ordem', () => {
    expect(allowed(['hdmi', 'mic', 'schedule', 'mute'], true)).toEqual(['mic', 'mute'])
    expect(allowed(['hdmi', 'mic'], false)).toEqual(['hdmi', 'mic'])
  })
})
