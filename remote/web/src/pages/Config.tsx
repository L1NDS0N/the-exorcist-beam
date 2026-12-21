import { For } from 'solid-js'
import { Account } from '../components/Account'
import { ambientOn, previewEvery, setAmbientOn, setPreviewEvery } from '../lib/store'

const intervals: [number, string][] = [[0, 'Desligado'], [15, '15 s'], [30, '30 s'], [60, '1 min (padrão)'], [120, '2 min'], [300, '5 min']]

export function Config() {
  return (
    <>
      <section class="card">
        <h2>Prévia da tela</h2>
        <label class="field">
          Tirar print a cada
          <select aria-label="Intervalo dos prints" value={String(previewEvery())} onChange={(e) => setPreviewEvery(Number(e.currentTarget.value))}>
            <For each={intervals}>{(i) => <option value={String(i[0])}>{i[1]}</option>}</For>
          </select>
        </label>
        <p class="hint" style={{ margin: 0 }}>O projetor só tira print com o painel aberto. Intervalos maiores poupam o aparelho.</p>
      </section>
      <section class="card">
        <h2>Aparência</h2>
        <label class="switch">
          Fundo com as cores da tela
          <input type="checkbox" checked={ambientOn()} onChange={(e) => setAmbientOn(e.currentTarget.checked)} />
        </label>
      </section>
      <Account />
      <section class="card">
        <h2>Em breve</h2>
        <p class="hint" style={{ margin: 0 }}>Timer de luz (#13), mídia (#18), espelhamento (#5) e loja F-Droid (#17).</p>
      </section>
    </>
  )
}
