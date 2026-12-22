import { describe, expect, it } from 'vitest'
import { openPhoneMirror, phoneApkUrl, phoneMirrorLink } from './share'

describe('phoneMirrorLink', () => {
  it('abre o app emissor com o ticket e cai no download sem o app', () => {
    const l = phoneMirrorLink('https://192.168.0.10:8300', 'ab'.repeat(16))
    expect(l).toMatch(/^intent:\/\/espelhar\?base=https%3A%2F%2F192\.168\.0\.10%3A8300&t=(ab){16}#Intent;/)
    expect(l).toContain('scheme=exorcistbeam;package=io.exorcist.beam;')
    expect(l).toContain(`S.browser_fallback_url=${encodeURIComponent(phoneApkUrl)};end`)
  })
})

describe('openPhoneMirror', () => {
  it('usa a ponte do app quando existe', () => {
    const calls: string[][] = []
    ;(globalThis as Record<string, unknown>).ExorcistBeam = { mirror: (b: string, t: string) => calls.push([b, t]) }
    let nav = ''
    openPhoneMirror('https://1.2.3.4:8300', 't1', (u) => { nav = u })
    delete (globalThis as Record<string, unknown>).ExorcistBeam
    expect(calls).toEqual([['https://1.2.3.4:8300', 't1']])
    expect(nav).toBe('')
  })
  it('cai no intent sem a ponte', () => {
    let nav = ''
    openPhoneMirror('https://1.2.3.4:8300', 't1', (u) => { nav = u })
    expect(nav).toMatch(/^intent:\/\/espelhar/)
  })
})
