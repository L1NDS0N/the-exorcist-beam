import { describe, expect, it } from 'vitest'
import { signupSecretFrom } from './auth'

describe('signupSecretFrom', () => {
  it('extrai o segredo do link do QR do projetor', () => {
    expect(signupSecretFrom('https://192.168.0.10:8300/#signup=abc_DEF-123')).toBe('abc_DEF-123')
  })
  it('recusa outros QRs', () => {
    expect(signupSecretFrom('https://exemplo.com/#pair=xyz')).toBeNull()
    expect(signupSecretFrom('texto qualquer')).toBeNull()
  })
})
