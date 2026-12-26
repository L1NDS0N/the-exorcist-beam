import { describe, expect, it } from 'vitest'
import { settingsPatch, type Settings } from './api'

const cfg: Settings = {
  idle: { enabled: true, minutes: 5, warnSeconds: 30, keepIfPlaying: true, keepIfPanel: true },
  thermal: { enabled: true, limitC: 85, noReplySeconds: 60, reAlertDeltaC: 3, reAlertMinutes: 0, dnd: false },
  telemetry: { enabled: false, seconds: 30, disk: false },
  duckdns: { domain: 'casa.duckdns.org', hasToken: true },
}

describe('settingsPatch', () => {
  it('manda só o campo que mudou', () => {
    expect(settingsPatch(cfg, { ...cfg, idle: { ...cfg.idle, minutes: 9 } })).toEqual({ idle: { minutes: 9 } })
    expect(settingsPatch(cfg, { ...cfg, talk: { users: true } })).toEqual({ talk: { users: true } })
    expect(settingsPatch(cfg, { ...cfg })).toEqual({})
  })
  it('desligar o DuckDNS manda o domínio vazio', () => {
    expect(settingsPatch(cfg, { ...cfg, duckdns: { domain: '', token: '', hasToken: false } })).toEqual({ duckdns: { domain: '', token: '', hasToken: false } })
  })
})
