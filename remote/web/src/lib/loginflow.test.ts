import { describe, expect, it } from 'vitest'
import { pairOptions, type UserInfo } from './auth'

const root: UserInfo = { name: 'root', role: 'admin', qr: true }
const bia: UserInfo = { name: 'bia', role: 'user', qr: true }
const caio: UserInfo = { name: 'caio', role: 'user', qr: false }

describe('pairOptions', () => {
  it('nunca oferece admin sem senha', () => {
    const k = pairOptions({ users: [root, bia, caio], google: false, signup: false })
    expect(k).toEqual([{ kind: 'qr', user: bia }, { kind: 'password' }])
  })
  it('ordem: aparelho > Google > QR > senha > criar conta', () => {
    const k = pairOptions({ device: root, users: [bia], google: true, signup: true }).map((o) => o.kind)
    expect(k).toEqual(['device', 'google', 'qr', 'password', 'signup'])
  })
  it('nao repete a conta do aparelho na lista', () => {
    const k = pairOptions({ device: bia, users: [bia], google: false, signup: false })
    expect(k).toEqual([{ kind: 'device', user: bia }, { kind: 'password' }])
  })
})
