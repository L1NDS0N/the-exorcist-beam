import { For } from 'solid-js'
import { allIds, catalog, defaultShortcuts, move, toggle } from '../lib/shortcuts'
import { setShortcuts, shortcuts } from '../lib/store'
import { Icon } from './Icon'

/** Escolher e ordenar os atalhos secundarios do controle (salvo neste navegador). */
export function ShortcutsConfig() {
  const ordered = () => [...shortcuts(), ...allIds.filter((x) => !shortcuts().includes(x))]
  return (
    <section class="card">
      <h2>Atalhos do controle</h2>
      <span class="hint">Aparecem abaixo dos botões principais. Marque e ordene.</span>
      <div class="sc-list" data-testid="shortcuts-config">
        <For each={ordered()}>{(id) => (
          <div class="sc-item">
            <label><input type="checkbox" checked={shortcuts().includes(id)} onChange={() => setShortcuts(toggle(shortcuts(), id))} aria-label={catalog[id].label} />
              <Icon name={catalog[id].icon} /> {catalog[id].label}</label>
            <button data-tip={`Subir ${catalog[id].label}`} aria-label={`Subir ${catalog[id].label}`} disabled={!shortcuts().includes(id)} onClick={() => setShortcuts(move(shortcuts(), id, -1))}><Icon name="up" /></button>
            <button data-tip={`Descer ${catalog[id].label}`} aria-label={`Descer ${catalog[id].label}`} disabled={!shortcuts().includes(id)} onClick={() => setShortcuts(move(shortcuts(), id, 1))}><Icon name="down" /></button>
          </div>
        )}</For>
      </div>
      <button data-tip="Voltar aos atalhos de fábrica" onClick={() => setShortcuts([...defaultShortcuts])}>Restaurar padrão</button>
    </section>
  )
}
