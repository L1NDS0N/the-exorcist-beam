import { describe, expect, it } from 'vitest'
import { canBlock, canDelete, methodLabel, shortAgent, type AdminUser } from './users'

const user = (o: Partial<AdminUser>): AdminUser => ({ name: 'bia', role: 'user', qr: false, blocked: false, root: false, sessions: 0, created: '', ...o })

describe('users', () => {
  it('protege o root e a propria conta', () => {
    expect(canDelete(user({ root: true, name: 'ana' }), 'caio')).toBe(false)
    expect(canBlock(user({ root: true, name: 'ana' }), 'caio')).toBe(false)
    expect(canDelete(user({ name: 'caio', role: 'admin' }), 'caio')).toBe(false)
    expect(canDelete(user({}), 'ana')).toBe(true)
    expect(canBlock(user({}), 'ana')).toBe(true)
  })
  it('resume o user agent', () => {
    expect(shortAgent('Mozilla/5.0 (Linux; Android 14; Pixel 7) AppleWebKit/537.36 Chrome/120 Mobile Safari/537.36')).toBe('Chrome · Android')
    expect(shortAgent('Mozilla/5.0 (Windows NT 10.0) AppleWebKit/537.36 Chrome/120 Safari/537.36 Edg/120')).toBe('Edge · Windows')
    expect(shortAgent('')).toBe('desconhecido')
    expect(shortAgent('curl/8')).toBe('curl/8')
  })
  it('nomeia o metodo de login', () => {
    expect(methodLabel('qr')).toBe('QR')
    expect(methodLabel('xyz')).toBe('xyz')
  })
})
