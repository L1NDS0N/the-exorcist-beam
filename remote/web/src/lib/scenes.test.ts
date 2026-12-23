import { describe as group, expect, it, vi } from 'vitest'
import { defaultScenes, describe, normalizeScenes, runScene, type Scene } from './scenes'

const fake = (fail = '') => {
  const calls: string[] = []
  const f = (name: string, ret: unknown = undefined) => vi.fn(async (...args: unknown[]) => {
    calls.push(`${name} ${JSON.stringify(args)}`)
    if (name === fail) throw new Error('x')
    return ret
  })
  return { calls, api: {
    audio: f('audio', { audio: { profile: 'off', bands: [0, 0], pre: 0 }, bands: [60, 150] }), setAudio: f('setAudio'),
    voice: f('voice'), openApp: f('openApp'), screenMessage: f('screenMessage'), schedule: f('schedule'),
  } as never }
}
const full: Scene = { id: 'a', name: 'A', emoji: '✨', volume: 30, sound: 'movie', app: { package: 'p.q', label: 'Q' }, message: 'oi', off: 30 }

group('cenas', () => {
  it('nada salvo traz as prontas; lista vazia continua vazia; lixo é descartado', () => {
    expect(normalizeScenes(null)).toEqual(defaultScenes())
    expect(normalizeScenes([])).toEqual([])
    expect(normalizeScenes([{ id: 'x', name: ' Tarde ', emoji: '?', volume: 900, sound: 'custom', off: 7 }, { id: 'x', name: 'repetida' }, null, 3]))
      .toEqual([{ id: 'x', name: 'Tarde', emoji: '✨' }])
  })
  it('faz tudo em ordem e nunca desliga o aparelho', async () => {
    const f = fake()
    expect(await runScene(full, true, f.api)).toEqual([])
    expect(f.calls.map((c) => c.split(' ')[0])).toEqual(['audio', 'setAudio', 'voice', 'openApp', 'screenMessage', 'schedule'])
    expect(f.calls.at(-1)).toBe('schedule [["pause","sleep"],1800]')
    expect(f.calls.join()).not.toContain('poweroff')
  })
  it('um passo com erro não para os outros', async () => {
    const f = fake('openApp')
    expect(await runScene(full, true, f.api)).toEqual(['Q'])
    expect(f.calls.at(-1)).toContain('schedule')
  })
  it('usuário comum não mexe no perfil de som', async () => {
    const f = fake()
    await runScene(full, false, f.api)
    expect(f.calls.join()).not.toContain('udio')
    expect(describe(full, false)).toBe('volume 30% · abre Q · mostra um aviso · apaga a luz em 30 min')
  })
})
