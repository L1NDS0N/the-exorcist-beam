import { describe, expect, it } from 'vitest'
import {
  buckets, customRange, fromJSON, heatAfterHour, lightHeat, linePath, pan, presetRange, ramDrops, scale, screenDays, sessions, slice, timeTicks, toCSV, toJSON, usage, whoUsed, zoom, type Sample,
} from './telemetry'

const S = (t: number, x: Partial<Sample> = {}): Sample => ({ t, c: 70, cpu: 10, ram: 500, swap: 100, on: true, play: false, ...x })
/** n amostras a cada 30 s a partir de t. */
const run = (t: number, n: number, x: (i: number) => Partial<Sample> = () => ({})) => Array.from({ length: n }, (_, i) => S(t + i * 30, x(i)))

describe('período', () => {
  it('hoje começa à meia-noite local; 7 dias termina agora', () => {
    const now = new Date(2026, 11, 22, 15, 30)
    expect(presetRange('today', now).from * 1000).toBe(new Date(2026, 11, 22).getTime())
    const w = presetRange('week', now)
    expect(w.to - w.from).toBe(7 * 86400)
  })
  it('personalizado inclui o último dia inteiro e aceita datas invertidas', () => {
    const r = customRange('2026-12-21', '2026-12-20')!
    expect(r.from * 1000).toBe(new Date(2026, 11, 20).getTime())
    expect(r.to * 1000).toBe(new Date(2026, 11, 22).getTime())
    expect(customRange('', '2026-12-20')).toBeNull()
  })
  it('zoom mantém o ponto sob o dedo e respeita o mínimo; arrastar não passa de agora', () => {
    const r = { from: 0, to: 10000 }
    expect(zoom(r, 0.5, 2500)).toEqual({ from: 1250, to: 6250 })
    const z = zoom(r, 0.001, 5000)
    expect(z.to - z.from).toBe(600)
    expect(pan(r, 500, 10200)).toEqual({ from: 200, to: 10200 })
    expect(pan(r, -500, 10200)).toEqual({ from: -500, to: 9500 })
  })
  it('slice corta [from, to)', () => {
    expect(slice([S(1), S(2), S(3), S(4)], { from: 2, to: 4 }).map((s) => s.t)).toEqual([2, 3])
  })
})

describe('agregações', () => {
  it('buckets: máxima, média, falha sem amostra e sensor ausente', () => {
    const b = buckets([S(0, { c: 60 }), S(5, { c: 80 }), S(25, { c: 0, ram: 300 })], { from: 0, to: 30 }, 3)
    expect(b[0]).toMatchObject({ max: 80, avg: 70, ram: 500 })
    expect(b[1]).toMatchObject({ max: null, avg: null, cpu: null, ram: null })
    expect(b[2]).toMatchObject({ max: null, ram: 300 })
  })
  it('luz e uso contam o tempo entre amostras, sem somar o projetor desligado', () => {
    const t = new Date(2026, 11, 22, 20, 0).getTime() / 1000 // terça, 20h
    const l = [...run(t, 11, () => ({ app: 'a.flow' })), ...run(t + 7200, 21, () => ({ app: 'b.prime' })), S(t + 7830, { on: false })]
    const h = lightHeat(l)
    expect(h[2][20]).toBe(300)
    expect(h[2][22]).toBe(630)
    expect(h.flat().reduce((a, b) => a + b, 0)).toBe(930)
    expect(usage(l)).toEqual([{ app: 'b.prime', sec: 630 }, { app: 'a.flow', sec: 300 }])
  })
  it('1 h de vídeo: compara o começo com a marca de 1 h', () => {
    const video = (t: number) => run(t, 140, (i) => ({ play: true, c: i <= 10 ? 60 : 72 }))
    expect(heatAfterHour([...video(0), ...video(20000)])).toEqual({ delta: 12, n: 2 })
    expect(heatAfterHour(run(0, 60, () => ({ play: true })))).toBeNull() // meia hora só
    expect(heatAfterHour(run(0, 200))).toBeNull() // nada tocando
  })
  it('quem usou, tempo de tela por dia e sessões', () => {
    const t = new Date(2026, 11, 22, 20, 0).getTime() / 1000
    const l = [...run(t, 11, () => ({ u: 'ana' })), ...run(t + 330, 10), S(t + 630, { on: false }), ...run(t + 86400, 5, () => ({ u: 'bia' }))]
    expect(whoUsed(l)).toEqual([{ user: 'ana', sec: 330 }, { user: '', sec: 300 }, { user: 'bia', sec: 120 }])
    const d = screenDays(l, { from: t - 3600, to: t + 2 * 86400 - 3600 })
    expect(d.map((x) => x.sec)).toEqual([630, 120, 0])
    expect(sessions(l)).toEqual([{ from: t, to: t + 630, users: ['ana'] }, { from: t + 86400, to: t + 86520, users: ['bia'] }])
  })
  it('RAM ao abrir: média das aberturas, com pelo menos 3', () => {
    const cycle = (t: number) => [...run(t, 10, () => ({ app: 'home', ram: 500 })), ...run(t + 300, 10, () => ({ app: 'prime', ram: 380 }))]
    expect(ramDrops([...cycle(0), ...cycle(5000)])).toEqual([])
    expect(ramDrops([...cycle(0), ...cycle(5000), ...cycle(10000)])).toEqual([{ app: 'prime', drop: 120, n: 3 }])
  })
})

describe('desenho', () => {
  it('linePath quebra na falha e marca ponto isolado', () => {
    expect(linePath([0, 100, null, 50], 40, 10, 0, 100)).toBe('M5.0,10.0L5.0,10.0L15.0,0.0M35.0,5.0L35.0,5.0')
    expect(linePath([null], 10, 10, 0, 1)).toBe('')
  })
  it('scale usa números redondos', () => {
    expect(scale(52, 88)).toEqual({ min: 50, max: 90, ticks: [50, 60, 70, 80, 90] })
    expect(scale(0, 530).ticks).toEqual([0, 200, 400, 600])
    expect(scale(5, 5).max).toBeGreaterThan(5)
  })
  it('timeTicks: horas no dia, datas no mês, nunca mais que 6', () => {
    const t = new Date(2026, 11, 22).getTime() / 1000
    expect(timeTicks({ from: t, to: t + 15 * 3600 }).map((x) => x.label)).toEqual(['22/12', '03:00', '06:00', '09:00', '12:00', '15:00'])
    expect(timeTicks({ from: t - 7 * 86400, to: t }).map((x) => x.label)).toEqual(['15/12', '17/12', '19/12', '21/12'])
    for (const h of [0.2, 1, 5, 30, 200, 800, 8000]) expect(timeTicks({ from: t, to: t + h * 3600 }).length).toBeLessThanOrEqual(6)
  })
})

describe('exportar e importar', () => {
  it('JSON vai e volta igual', () => {
    const l = [S(1, { app: 'a.b', play: true, u: 'ana' }), S(2, { on: false })]
    expect(fromJSON(toJSON(l))).toEqual(l)
  })
  it('CSV tem cabeçalho e uma linha por amostra', () => {
    expect(toCSV([S(1766433600, { app: 'a.b', c: 0 })])).toBe(
      'data,t,temperatura_c,cpu_pct,ram_livre_mb,swap_usada_mb,luz_acesa,tocando,app,usuario\n2025-12-22T20:00:00.000Z,1766433600,,10,500,100,1,0,a.b,\n')
  })
  it('recusa outro arquivo e limpa valores sem sentido', () => {
    expect(() => fromJSON('{"a":1}')).toThrow(/histórico/)
    expect(() => fromJSON('oi')).toThrow(/histórico/)
    const bad = JSON.stringify({ kind: 'exorcist-beam-telemetria', samples: [null, { t: 'x' }, { t: 5, c: 9999, cpu: -3, app: '=cmd()' }] })
    expect(fromJSON(bad)).toEqual([{ t: 5, c: 200, cpu: 0, ram: 0, swap: 0, on: false, play: false }])
  })
})
