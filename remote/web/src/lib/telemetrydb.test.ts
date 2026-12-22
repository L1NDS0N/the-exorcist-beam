import 'fake-indexeddb/auto'
import { IDBFactory } from 'fake-indexeddb'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Sample } from './telemetry'

const S = (t: number): Sample => ({ t, c: 70, cpu: 1, ram: 1, swap: 1, on: true, play: false })

/** Projetor de mentira: entrega o que passa do cursor e apaga no ack, como o agente. */
const box = { list: [] as { seq: number; s: Sample }[], next: 1000, clients: new Set<string>(), failAck: false }
vi.mock('./api', () => ({
  api: {
    telemetry: async (client: string, since: number) => {
      box.clients.add(client)
      return { samples: box.list.filter((x) => x.seq > since).map((x) => x.s), cursor: box.next - 1 }
    },
    telemetryAck: async (_: string, cursor: number) => {
      if (box.failAck) throw new Error('caiu')
      box.list = box.list.filter((x) => x.seq > cursor)
    },
  },
}))
const record = (...ts: number[]) => ts.forEach((t) => box.list.push({ seq: box.next++, s: S(t) }))

let db: typeof import('./telemetrydb')
beforeEach(async () => {
  Object.assign(box, { list: [], next: 1000, clients: new Set(), failAck: false })
  globalThis.indexedDB = new IDBFactory()
  vi.resetModules()
  db = await import('./telemetrydb')
})

describe('telemetrydb', () => {
  it('baixa, guarda e o projetor apaga; a próxima traz só o novo', async () => {
    record(10, 40)
    expect(await db.sync()).toBe(2)
    expect(box.list).toHaveLength(0)
    record(70)
    expect(await db.sync()).toBe(1)
    expect((await db.read()).map((s) => s.t)).toEqual([10, 40, 70])
    expect((await db.read({ from: 40, to: 60 })).map((s) => s.t)).toEqual([40])
    expect(box.clients.size).toBe(1) // o mesmo navegador é sempre o mesmo leitor
  })
  it('confirmação perdida: nada some nem duplica, e a próxima libera o projetor', async () => {
    record(10, 40)
    box.failAck = true
    await expect(db.sync()).rejects.toThrow('caiu')
    expect(await db.count()).toBe(2)
    expect(box.list).toHaveLength(2)
    box.failAck = false
    expect(await db.sync()).toBe(0)
    expect(box.list).toHaveLength(0)
    expect(await db.count()).toBe(2)
  })
  it('chamadas juntas viram uma só; importar de novo não duplica', async () => {
    record(10)
    const [a, b] = await Promise.all([db.sync(), db.sync()])
    expect([a, b]).toEqual([1, 1])
    await db.save([S(10), S(20)])
    expect(await db.count()).toBe(2)
    await db.clear()
    expect(await db.count()).toBe(0)
    expect(await db.sync()).toBe(0) // apagar o histórico não rebaixa o que já veio
  })
})
