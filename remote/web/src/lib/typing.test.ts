import { describe, expect, it } from 'vitest'
import { coalesce, createTypingQueue, diffInput, type TypeOp } from './typing'

describe('diffInput', () => {
  it('manda so as letras novas', () => expect(diffInput('the', 'the b')).toEqual([{ t: 'text', s: ' b' }]))
  it('apagar vira N backspaces', () => expect(diffInput('the boys', 'the b')).toEqual([{ t: 'del', n: 3 }]))
  it('troca (autocorretor do IME) apaga e digita', () => expect(diffInput('teh', 'the ')).toEqual([{ t: 'del', n: 2 }, { t: 'text', s: 'he ' }]))
  it('acentos e emojis contam como um caractere', () => {
    expect(diffInput('caf', 'café')).toEqual([{ t: 'text', s: 'é' }])
    expect(diffInput('oi 😀', 'oi ')).toEqual([{ t: 'del', n: 1 }])
  })
  it('sem mudanca nao manda nada', () => expect(diffInput('x', 'x')).toEqual([]))
})

describe('fila', () => {
  it('junta rajadas e mantem a ordem', async () => {
    expect(coalesce([{ t: 'text', s: 'a' }, { t: 'text', s: 'b' }, { t: 'del', n: 1 }, { t: 'del', n: 2 }])).toEqual([{ t: 'text', s: 'ab' }, { t: 'del', n: 3 }])
    const sent: TypeOp[] = []
    let release!: () => void
    const q = createTypingQueue(async (op) => { sent.push(op); if (sent.length === 1) await new Promise<void>((r) => (release = r)) })
    const first = q.push({ t: 'text', s: 'a' })
    q.push({ t: 'text', s: 'b' }); q.push({ t: 'text', s: 'c' }); q.push({ t: 'key', k: 'enter' })
    release(); await first
    expect(sent).toEqual([{ t: 'text', s: 'a' }, { t: 'text', s: 'bc' }, { t: 'key', k: 'enter' }])
  })
})
