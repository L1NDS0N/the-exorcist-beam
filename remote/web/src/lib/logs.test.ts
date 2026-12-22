import { expect, test } from 'vitest'
import { append, appsIn, filterLogs, maxLines, toText, type LogLine } from './logs'

const line = (o: Partial<LogLine>): LogLine => ({ t: '12-22 10:00:00.000', pid: 1, lv: 'I', tag: 'Tag', msg: 'oi', app: '', ...o })

test('ao retomar, tira so as linhas repetidas do ultimo instante', () => {
  const a = line({ msg: 'a' }), b = line({ t: '12-22 10:00:01.000', msg: 'b' })
  const c = line({ t: '12-22 10:00:01.000', msg: 'c' })
  expect(append([a, b], [{ ...b }, c], true).map((l) => l.msg)).toEqual(['a', 'b', 'c'])
  expect(append([a, b], [{ ...b }]).length).toBe(3) // linha igual de verdade fica
})
test('guarda no maximo maxLines, descartando as antigas', () => {
  const r = append(Array.from({ length: maxLines }, () => line({})), [line({ msg: 'nova' })])
  expect(r.length).toBe(maxLines)
  expect(r.at(-1)!.msg).toBe('nova')
})
test('filtra por app e por tag ou texto', () => {
  const l = [line({ tag: 'MediaCodec', app: 'com.prime' }), line({ msg: 'mediacodec falhou', app: 'com.flow' }), line({ app: 'com.prime' })]
  expect(filterLogs(l, '', 'mediacodec').length).toBe(2)
  expect(filterLogs(l, 'com.prime', 'mediacodec').length).toBe(1)
  expect(appsIn(l)).toEqual(['com.flow', 'com.prime'])
})
test('texto do download', () => {
  expect(toText([line({ app: 'com.flow' })])).toBe('12-22 10:00:00.000 1 I Tag: oi  [com.flow]\n')
})
