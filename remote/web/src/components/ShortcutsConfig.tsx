import { For, Show } from 'solid-js'
import { allIds, catalog, defaultShortcuts, toggle, type ShortcutId } from '../lib/shortcuts'
import { setShortcuts, shortcuts } from '../lib/store'
import { moveTo } from '../lib/sort'
import { Icon } from './Icon'
import { SortList } from './SortList'

/** Escolher e ordenar os atalhos secundarios do controle (salvo neste navegador). */
export function ShortcutsConfig() {
  const off = () => allIds.filter((x) => !shortcuts().includes(x))
  const Check = (p: { id: ShortcutId }) => (
    <label><input type="checkbox" checked={shortcuts().includes(p.id)} onChange={() => setShortcuts(toggle(shortcuts(), p.id))} aria-label={catalog[p.id].label} />
      <Icon name={catalog[p.id].icon} /> {catalog[p.id].label}</label>
  )
  return (
    <section class="card" data-testid="shortcuts-config">
      <h2>Atalhos do controle</h2>
      <span class="hint">Aparecem abaixo dos botões principais. Marque os que quer ver e arraste para mudar a ordem.</span>
      <SortList class="sc-list" items={shortcuts()} id={(x) => x} name={(x) => catalog[x].label} rowClass={() => 'sc-item'}
        onMove={(id, to) => setShortcuts(moveTo(shortcuts(), shortcuts().indexOf(id as ShortcutId), to))}>{(x) => <Check id={x()} />}</SortList>
      <Show when={off().length}>
        <h3 class="sc-off">Fora do controle</h3>
        <div class="sc-list"><For each={off()}>{(id) => <div class="sc-item"><Check id={id} /></div>}</For></div>
      </Show>
      <button onClick={() => setShortcuts([...defaultShortcuts])}>Restaurar padrão</button>
    </section>
  )
}
