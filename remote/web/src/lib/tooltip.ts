type Rect = { left: number; top: number; bottom: number; width: number }
const gap = 8

/** Posição do tooltip: acima e centralizado; sem espaço, abre para baixo e desliza para dentro da tela. */
export function place(a: Rect, w: number, h: number, vw: number, vh: number) {
  const fit = (v: number, size: number, max: number) => Math.max(gap, Math.min(v, max - size - gap))
  const above = a.top - h - gap
  const below = a.bottom + gap
  const top = above >= gap || below + h > vh - gap ? above : below
  return { left: fit(a.left + a.width / 2 - w / 2, w, vw), top: fit(top, h, vh) }
}

/**
 * Tooltip único do painel, para qualquer elemento com data-tip. Fica solto na página
 * (position: fixed), então nenhum card, gaveta ou área com rolagem o corta.
 */
export function startTooltips() {
  const box = document.createElement('div')
  box.className = 'tooltip'
  box.setAttribute('role', 'tooltip')
  box.hidden = true
  document.body.append(box)
  const hide = () => { box.hidden = true }
  const show = (el: Element | null) => {
    const text = el?.getAttribute('data-tip')
    if (!el || !text) return hide()
    box.textContent = text
    box.style.left = box.style.top = '0'
    box.hidden = false
    const { left, top } = place(el.getBoundingClientRect(), box.offsetWidth, box.offsetHeight, document.documentElement.clientWidth, window.innerHeight)
    box.style.left = `${left}px`
    box.style.top = `${top}px`
  }
  const near = (e: Event) => (e.target as Element).closest('[data-tip]')
  document.addEventListener('pointerover', (e) => { if (e.pointerType === 'mouse') show(near(e)) })
  document.documentElement.addEventListener('pointerleave', hide)
  // teclado, ou toque no botão ⓘ
  document.addEventListener('focusin', (e) => {
    const el = near(e)
    if (el?.matches(':focus-visible, .info')) show(el)
  })
  document.addEventListener('focusout', hide)
  document.addEventListener('pointerdown', hide)
  document.addEventListener('scroll', hide, true)
}
