import { For, createSignal } from 'solid-js'
import type { JSX } from '@solidjs/web'
import { dropIndex } from '../lib/sort'
import { Icon } from './Icon'

type Drag = { id: string; from: number; to: number; dy: number; h: number }

/** Lista que se reordena arrastando a alça, ou com as setas do teclado quando a alça está em foco. */
export function SortList<T>(p: {
  items: T[]; id: (x: T) => string; name: (x: T) => string
  onMove: (id: string, to: number) => void
  class: string; rowClass: (x: T) => string; testid?: string; rowTestid?: string
  children: (x: () => T) => JSX.Element
}) {
  let list!: HTMLUListElement
  const [drag, setDrag] = createSignal<Drag | null>(null)
  let y0 = 0, mids: number[] = []
  const down = (e: PointerEvent, id: string, from: number) => {
    if (e.button !== 0) return
    e.preventDefault()
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    const boxes = [...list.children].map((x) => x.getBoundingClientRect())
    mids = boxes.map((b) => b.top + b.height / 2)
    y0 = e.clientY
    setDrag({ id, from, to: from, dy: 0, h: boxes[from].height })
  }
  const move = (e: PointerEvent) => {
    const d = drag()
    if (d) setDrag({ ...d, dy: e.clientY - y0, to: dropIndex(mids, d.from, mids[d.from] + e.clientY - y0) })
  }
  const up = () => {
    const d = drag()
    setDrag(null)
    if (d && d.to !== d.from) p.onMove(d.id, d.to)
  }
  const key = (e: KeyboardEvent, id: string, i: number) => {
    const to = e.key === 'ArrowUp' ? i - 1 : e.key === 'ArrowDown' ? i + 1 : -1
    if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return
    e.preventDefault(); e.stopPropagation() // as setas também são o controle do projetor
    if (to < 0 || to >= p.items.length) return
    const el = e.currentTarget as HTMLElement
    p.onMove(id, to)
    setTimeout(() => el.focus()) // mover a linha tira o foco
  }
  const style = (id: string, i: number) => {
    const d = drag()
    if (!d) return undefined
    if (d.id === id) return { transform: `translateY(${d.dy}px)`, 'z-index': '1' }
    const shift = i > d.from && i <= d.to ? -d.h : i < d.from && i >= d.to ? d.h : 0
    return { transform: `translateY(${shift}px)`, transition: 'transform .12s' }
  }
  return (
    <ul class={`sort-list ${p.class}`} ref={list} data-testid={p.testid}>
      <For each={p.items} keyed={(x: T) => p.id(x)}>{(x, i) => (
        <li class={`${p.rowClass(x())} ${drag()?.id === p.id(x()) ? 'dragging' : ''}`} style={style(p.id(x()), i())} data-testid={p.rowTestid}>
          <button type="button" class="sort-grip" aria-label={`Mover ${p.name(x())}`} data-tip="Arraste para mudar a ordem, ou use ↑ e ↓"
            onPointerDown={(e) => down(e, p.id(x()), i())} onPointerMove={move} onPointerUp={up} onPointerCancel={() => setDrag(null)}
            onKeyDown={(e) => key(e, p.id(x()), i())}><Icon name="grip" /></button>
          {p.children(x)}
        </li>
      )}</For>
    </ul>
  )
}
