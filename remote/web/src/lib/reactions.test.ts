import { describe, expect, it, vi } from 'vitest'
import { SoundQueue, pushToast, reactionVolume } from './reactions'

function fake() {
  const srcs: string[] = []
  const made: { src: string; volume: number; played: boolean; paused: boolean; onended: (() => void) | null; onerror: (() => void) | null; play(): Promise<void>; pause(): void }[] = []
  const make = (src: string) => {
    const a = { src, volume: 1, played: false, paused: false, onended: null as (() => void) | null, onerror: null as (() => void) | null,
      play() { a.played = true; return Promise.resolve() }, pause() { a.paused = true } }
    made.push(a); srcs.push(src)
    return a
  }
  return { made, make, srcs }
}

describe('reações', () => {
  it('toca um som por vez, com fila curta', () => {
    const f = fake()
    const q = new SoundQueue(f.make, () => 0.3, () => false, 2)
    for (const u of ['a', 'b', 'c', 'd']) q.push(u)
    expect(f.srcs).toEqual(['a'])
    expect(f.made[0].volume).toBe(0.3)
    f.made[0].onended!()
    f.made[1].onended!()
    expect(f.srcs).toEqual(['a', 'b', 'c'])
    expect(q.pending).toBe(1)
  })
  it('mudo não toca e corta sons longos', () => {
    vi.useFakeTimers()
    const f = fake()
    let muted = true
    const q = new SoundQueue(f.make, () => 1, () => muted, 3, 1000)
    q.push('a')
    expect(f.made).toHaveLength(0)
    muted = false
    q.push('b')
    vi.advanceTimersByTime(1000)
    expect(f.made[0].paused).toBe(true)
    expect(q.pending).toBe(0)
    vi.useRealTimers()
  })
  it('volume limitado e toasts empilhados', () => {
    expect(reactionVolume(1)).toBe(0.6)
    expect(reactionVolume(0.5)).toBeCloseTo(0.3)
    let l = pushToast([], { from: 'p1', name: 'Ana', kind: 'img', url: 'u', at: 0 }, 1)
    for (let i = 2; i < 7; i++) l = pushToast(l, { from: 'p1', name: 'Ana', kind: 'img', url: 'u', at: 0 }, i)
    expect(l.map((t) => t.key)).toEqual([3, 4, 5, 6])
  })
})
