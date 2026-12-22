import { For, createEffect, createSignal, onCleanup, onSettled } from 'solid-js'
import { MAX_POINTS, PALETTE, Throttle, WIDTHS, paint, points, simplify, toGrid, type Stroke } from '../../lib/sketch'

/** Só mostra um desenho (telão, revelação). Redesenha quando os traços mudam. */
export function SketchView(p: { strokes?: Stroke[]; label: string; class?: string }) {
  let canvas!: HTMLCanvasElement
  const draw = () => {
    const size = Math.max(64, Math.round(canvas.clientWidth * (devicePixelRatio || 1)))
    if (canvas.width !== size) { canvas.width = size; canvas.height = size }
    paint(canvas.getContext('2d')!, p.strokes, size)
  }
  createEffect(() => p.strokes, () => { if (canvas) draw() })
  let ro: ResizeObserver | undefined
  onCleanup(() => ro?.disconnect())
  onSettled(() => {
    draw()
    ro = new ResizeObserver(draw)
    ro!.observe(canvas)

  })
  return <canvas ref={canvas} class={`sk-canvas ${p.class ?? ''}`} role="img" aria-label={p.label} />
}

/**
 * Quadro para desenhar no celular. `live` recebe pedaços do traço em andamento
 * (a cada ~200 ms) para o telão ver ao vivo; `onChange` recebe o desenho inteiro.
 */
export function Board(p: {
  live?: { line: (s: Stroke & { new: boolean }) => void; undo: () => void; clear: () => void }
  onChange?: (list: Stroke[]) => void
  initial?: Stroke[]
  disabled?: boolean
}) {
  let canvas!: HTMLCanvasElement
  const [color, setColor] = createSignal(0)
  const [width, setWidth] = createSignal(2)
  const [list, setList] = createSignal<Stroke[]>(p.initial ?? [])
  let current: Stroke | undefined
  const th = new Throttle((chunk, fresh) => p.live?.line({ c: color(), w: width(), p: chunk, new: fresh }))
  const redraw = () => {
    const size = Math.max(64, Math.round(canvas.clientWidth * (devicePixelRatio || 1)))
    if (canvas.width !== size) { canvas.width = size; canvas.height = size }
    paint(canvas.getContext('2d')!, current ? [...list(), current] : list(), size)
  }
  const commit = (next: Stroke[]) => { setList(next); p.onChange?.(next); redraw() }
  const at = (e: PointerEvent) => { const r = canvas.getBoundingClientRect(); return toGrid(e.clientX - r.left, e.clientY - r.top, r.width, r.height) }
  const down = (e: PointerEvent) => {
    if (p.disabled) return
    if (points(list()) >= MAX_POINTS - 20) return
    canvas.setPointerCapture(e.pointerId)
    const [x, y] = at(e)
    current = { c: color(), w: width(), p: [x, y] }
    th.start(); th.add(x, y)
    redraw()
  }
  const move = (e: PointerEvent) => {
    if (!current) return
    const [x, y] = at(e)
    const n = current.p.length
    if (Math.abs(current.p[n - 2] - x) + Math.abs(current.p[n - 1] - y) < 4) return
    if (points(list()) + n / 2 >= MAX_POINTS - 10) return
    current.p.push(x, y); th.add(x, y)
    redraw()
  }
  const up = () => {
    if (!current) return
    th.flush()
    const s = { ...current, p: simplify(current.p) }
    current = undefined
    commit([...list(), s])
  }
  let ro: ResizeObserver | undefined
  onCleanup(() => ro?.disconnect())
  onSettled(() => {
    redraw()
    ro = new ResizeObserver(redraw)
    ro!.observe(canvas)

  })
  const undo = () => { commit(list().slice(0, -1)); p.live?.undo() }
  const clear = () => { commit([]); p.live?.clear() }
  return (
    <div class="sk-board">
      <canvas ref={canvas} class="sk-canvas draw" aria-label="Quadro de desenho" onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up} />
      <div class="sk-tools" role="toolbar" aria-label="Ferramentas">
        <For each={[...PALETTE]}>{(c, i) => (
          <button class="sk-color" style={{ background: c }} aria-pressed={String(color() === i()) as 'true' | 'false'} data-tip={i() === 7 ? 'Borracha (branco)' : 'Cor'} aria-label={i() === 7 ? 'Branco' : `Cor ${i() + 1}`} onClick={() => setColor(i())} />
        )}</For>
        <For each={[1, 2, 3]}>{(w) => (
          <button class="sk-width" aria-pressed={String(width() === w) as 'true' | 'false'} data-tip={['Fino', 'Médio', 'Grosso'][w - 1]} aria-label={['Fino', 'Médio', 'Grosso'][w - 1]} onClick={() => setWidth(w)}>
            <span style={{ width: `${WIDTHS[w] / 2.2 + 3}px`, height: `${WIDTHS[w] / 2.2 + 3}px` }} />
          </button>
        )}</For>
        <button class="sk-act" data-tip="Desfazer" aria-label="Desfazer" disabled={!list().length} onClick={undo}>↶</button>
        <button class="sk-act" data-tip="Apagar tudo" aria-label="Apagar tudo" disabled={!list().length} onClick={clear}>🗑</button>
      </div>
    </div>
  )
}
