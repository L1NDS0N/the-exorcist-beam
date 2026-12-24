import { expect, it } from 'vitest'
import { phoneApps } from './phoneapps'

it('apps do celular: nome amigável e conhecidos primeiro', () => {
  expect(phoneApps(['a.b.c/.Main', 'com.whatsapp/.Main', 'com.netflix.mediaclient/.ui.Launch']).map((x) => x.name)).toEqual(['Netflix', 'WhatsApp', 'a.b.c'])
})
