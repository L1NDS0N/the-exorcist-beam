import { onCleanup } from 'solid-js'

/**
 * Encaixa o jogo no palco do telão: se o conteúdo passar da área (altura ou largura),
 * reduz o `zoom` do embrulho até caber, sem rolagem nem corte. Mede no máximo a cada
 * 300 ms (o projetor é fraco) e só quando o conteúdo ou o tamanho mudam.
 */
export function fitStage(box: HTMLElement) {
  const inner = box.firstElementChild as HTMLElement | null
  if (!inner) return
  let pending = 0
  let last = 0
  const measure = () => {
    pending = 0
    last = performance.now()
    inner.style.setProperty('--fit', '1')
    const h = box.scrollHeight / box.clientHeight
    const w = box.scrollWidth / box.clientWidth
    const r = Math.max(h, w)
    const z = r > 1.01 ? Math.max(0.45, 1 / r) : 1
    // segunda passada: o texto quebra diferente com zoom; corrige o que ainda sobrar
    inner.style.setProperty('--fit', String(z))
    if (z < 1) {
      const r2 = Math.max(box.scrollHeight / box.clientHeight, box.scrollWidth / box.clientWidth)
      if (r2 > 1.01) inner.style.setProperty('--fit', String(Math.max(0.45, z / r2)))
    }
  }
  const schedule = () => {
    if (pending) return
    pending = window.setTimeout(() => requestAnimationFrame(measure), Math.max(0, 300 - (performance.now() - last)))
  }
  const ro = new ResizeObserver(schedule)
  ro.observe(box)
  const mo = new MutationObserver(schedule)
  mo.observe(inner, { childList: true, subtree: true, characterData: true })
  inner.addEventListener('load', schedule, true) // imagens que chegam depois mudam a altura
  schedule()
  onCleanup(() => { ro.disconnect(); mo.disconnect(); clearTimeout(pending); inner.removeEventListener('load', schedule, true) })
}
