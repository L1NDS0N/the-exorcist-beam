const WIDTH = 160

function jpeg(src: CanvasImageSource, w: number, h: number): Promise<Blob | null> {
  const c = document.createElement('canvas')
  const scale = WIDTH / Math.max(w, h)
  c.width = Math.max(1, Math.round(w * scale)); c.height = Math.max(1, Math.round(h * scale))
  c.getContext('2d')!.drawImage(src, 0, 0, c.width, c.height)
  return new Promise((done) => c.toBlob(done, 'image/jpeg', 0.7))
}

const once = (el: HTMLVideoElement, name: string) => new Promise<void>((ok, no) => {
  const t = setTimeout(() => no(new Error('demorou')), 6000)
  el.addEventListener(name, () => { clearTimeout(t); ok() }, { once: true })
  el.addEventListener('error', () => { clearTimeout(t); no(new Error('formato')) }, { once: true })
})

/**
 * Miniatura de uma foto ou de um quadro do vídeo, feita aqui no navegador para o projetor não
 * decodificar nada. null quando este navegador não abre o formato (a fila mostra o ícone).
 */
export async function thumbOf(f: File): Promise<Blob | null> {
  if (f.type.startsWith('image/')) {
    try {
      const b = await createImageBitmap(f)
      return await jpeg(b, b.width, b.height)
    } catch { return null }
  }
  if (!f.type.startsWith('video/')) return null
  const v = document.createElement('video')
  const url = URL.createObjectURL(f)
  try {
    v.muted = true; v.playsInline = true; v.preload = 'auto'
    const loaded = once(v, 'loadeddata')
    v.src = url
    await loaded
    // o primeiro quadro costuma ser preto
    const seeked = once(v, 'seeked')
    v.currentTime = Math.min(2, (v.duration || 0) / 10)
    await seeked
    return await jpeg(v, v.videoWidth, v.videoHeight)
  } catch { return null } finally {
    v.removeAttribute('src'); v.load()
    URL.revokeObjectURL(url)
  }
}
