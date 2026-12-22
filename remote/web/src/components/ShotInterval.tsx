import { For } from 'solid-js'
import { previewEvery, setPreviewEvery } from '../lib/store'

const intervals: [number, string][] = [[0, 'desligado'], [15, '15 s'], [30, '30 s'], [60, '1 min'], [120, '2 min'], [300, '5 min']]

/** De quanto em quanto tempo o projetor tira print para a prévia (vale para este navegador). */
export function ShotInterval() {
  return (
    <select aria-label="Intervalo dos prints" value={String(previewEvery())} onChange={(e) => setPreviewEvery(Number(e.currentTarget.value))}>
      <For each={intervals}>{(i) => <option value={String(i[0])}>{i[1]}</option>}</For>
    </select>
  )
}
