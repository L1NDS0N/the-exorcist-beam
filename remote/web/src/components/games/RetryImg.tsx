import { Show, createSignal, onCleanup } from 'solid-js'

/** Miniatura menor do Wikimedia Commons (".../thumb/.../800px-x.jpg" -> 400px), senão a própria URL. */
export function smallerThumb(url: string): string {
  return url.replace(/\/(\d{3,4})px-([^/]+)$/, (m, w: string, rest: string) => (Number(w) > 320 ? `/${Math.max(320, Math.round(Number(w) / 2))}px-${rest}` : m))
}

/** Pré-carrega uma imagem (próxima rodada) para o telão não esperar a rede. */
export function prefetchImg(url?: string) {
  if (!url) return
  const i = new Image()
  i.referrerPolicy = 'no-referrer'
  i.src = url
}

/**
 * Imagem externa (Wikimedia, memes...) que tenta de novo quando falha: o Wikimedia às vezes
 * responde 429 e o Wi-Fi do projetor oscila. Até 3 novas tentativas com espera crescente,
 * a partir da segunda com uma miniatura menor; enquanto isso, um placeholder em vez do ícone quebrado.
 */
export function RetryImg(p: { src: string; alt: string; class?: string }) {
  const [try_, setTry] = createSignal(0)
  const [ok, setOk] = createSignal(false)
  const [src, setSrc] = createSignal(p.src)
  let timer: ReturnType<typeof setTimeout> | undefined
  onCleanup(() => clearTimeout(timer))
  const fail = () => {
    setOk(false)
    const n = try_()
    if (n >= 3) return
    timer = setTimeout(() => {
      setTry(n + 1)
      const base = n >= 1 ? smallerThumb(p.src) : p.src
      setSrc(`${base}${base.includes('?') ? '&' : '?'}r=${n + 1}`)
    }, 1500 * 2 ** n)
  }
  return (
    <span class={`retry-img ${ok() ? 'ok' : ''} ${p.class ?? ''}`}>
      <img src={src()} alt={ok() ? p.alt : ''} referrerpolicy="no-referrer" onLoad={() => setOk(true)} onError={fail} />
      <Show when={!ok()}><span class="retry-ph" aria-hidden="true">{try_() >= 3 && !ok() ? '🖼️' : '⏳'}</span></Show>
    </span>
  )
}
