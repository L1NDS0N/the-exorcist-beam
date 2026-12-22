import { createSignal, onCleanup, onSettled } from 'solid-js'
import { reducedMotion } from '../lib/emoji'

/**
 * Imagem animada sob demanda (#60): baixa só quando visível e mostra a prévia parada;
 * a versão animada toca no hover/foco ou quando `active`, nunca com prefers-reduced-motion.
 * Ao sair da tela, solta a animação.
 */
export function LazyAnim(p: { still: string; anim: string; active?: boolean; size?: number; class?: string; onError?: () => void }) {
  const [seen, setSeen] = createSignal(false)
  const [hover, setHover] = createSignal(false)
  let el!: HTMLImageElement
  onSettled(() => {
    if (typeof IntersectionObserver !== 'function') { setSeen(true); return }
    const io = new IntersectionObserver(([e]) => setSeen(e.isIntersecting), { rootMargin: '64px' })
    io.observe(el)
    const host = el.closest('button, a, li') ?? el
    const on = () => setHover(true), off = () => setHover(false)
    for (const [k, f] of [['pointerenter', on], ['pointerleave', off], ['focusin', on], ['focusout', off]] as const) host.addEventListener(k, f)
    onCleanup(() => {
      io.disconnect()
      for (const [k, f] of [['pointerenter', on], ['pointerleave', off], ['focusin', on], ['focusout', off]] as const) host.removeEventListener(k, f)
    })
  })
  const src = () => (seen() && (hover() || p.active) && !reducedMotion() ? p.anim : p.still)
  return <img ref={el} class={p.class} src={src()} alt="" loading="lazy" decoding="async" referrerpolicy="no-referrer"
    width={p.size} height={p.size} onError={() => p.onError?.()} />
}
