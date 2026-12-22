import { describe, expect, it } from 'vitest'
import { phoneApkUrl, phoneMirrorLink } from './share'

describe('phoneMirrorLink', () => {
  it('abre o app emissor com o ticket e cai no download sem o app', () => {
    const l = phoneMirrorLink('https://192.168.0.10:8300', 'ab'.repeat(16))
    expect(l).toMatch(/^intent:\/\/espelhar\?base=https%3A%2F%2F192\.168\.0\.10%3A8300&t=(ab){16}#Intent;/)
    expect(l).toContain('scheme=exorcistbeam;package=io.exorcist.beam;')
    expect(l).toContain(`S.browser_fallback_url=${encodeURIComponent(phoneApkUrl)};end`)
  })
})
