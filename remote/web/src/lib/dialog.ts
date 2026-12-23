const FOCUSABLE = 'button, input, select, textarea, a[href], summary, [tabindex="0"]'

/** Janela por cima da página: recebe o foco, prende o Tab, fecha com Esc e devolve o foco ao sair. Retorna a limpeza. */
export function openDialog(el: HTMLElement, close: () => void) {
  const before = document.activeElement as HTMLElement | null
  if (!el.contains(before)) (el.querySelector<HTMLElement>('[autofocus]') ?? el).focus({ preventScroll: true })
  const onKey = (e: KeyboardEvent) => {
    if (e.key === 'Escape') { e.stopPropagation(); close() }
    if (e.key !== 'Tab') return
    const l = [...el.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((x) => !x.matches(':disabled') && x.offsetParent)
    const edge = e.shiftKey ? l[0] : l[l.length - 1]
    if (!edge || (document.activeElement !== edge && !(e.shiftKey && document.activeElement === el))) return
    e.preventDefault()
    ;(e.shiftKey ? l[l.length - 1] : l[0]).focus()
  }
  el.addEventListener('keydown', onKey)
  return () => {
    el.removeEventListener('keydown', onKey)
    if (before?.isConnected) before.focus({ preventScroll: true })
  }
}
