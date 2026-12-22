import { describe, expect, it } from 'vitest'
import { bytes, clock, countdown, duration } from './format'

describe('format', () => {
  it('duration', () => {
    expect(duration(8040)).toBe('2h14')
    expect(duration(300)).toBe('5min')
    expect(duration(40)).toBe('40s')
    expect(duration(-5)).toBe('0s')
  })
  it('countdown', () => {
    expect(countdown(3490)).toBe('58:10')
    expect(countdown(4000)).toBe('1:06:40')
    expect(countdown(9)).toBe('0:09')
  })
  it('clock', () => {
    expect(clock(new Date(2026, 11, 21, 23, 5))).toBe('23:05')
  })
})

describe('bytes', () => {
  it('formata tamanhos', () => {
    expect(bytes(0)).toBe('0 B')
    expect(bytes(512)).toBe('512 B')
    expect(bytes(1536)).toBe('1,5 KB')
    expect(bytes(12 * 1024 * 1024)).toBe('12 MB')
  })
})
