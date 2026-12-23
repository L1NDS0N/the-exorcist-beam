import type { MediaKind } from './favorites'

/**
 * Imagem ou áudio do próprio aparelho (#113). Tudo é preparado aqui no navegador: imagem encolhida
 * (o que também tira a localização da foto) e áudio cortado; o projetor só segura na RAM por 1 minuto.
 */
export const OWN_PREFIX = '/blob/'
export const OWN_MAX = 2 * 1024 * 1024
export const OWN_SECONDS = 15
const SIDE = 512
const MAX_INPUT = 40 * 1024 * 1024 // decodificar mais que isso trava celular simples
const RATE = 22050

export const isOwn = (url: string) => url.startsWith(OWN_PREFIX)

export type Prepared = { kind: MediaKind; file: Blob; note?: string }

/** Maior lado vira `max`, sem aumentar imagem pequena. */
export function fit(w: number, h: number, max = SIDE): [number, number] {
  const k = Math.min(1, max / Math.max(w, h))
  return [Math.max(1, Math.round(w * k)), Math.max(1, Math.round(h * k))]
}

/** PCM de 16 bits, mono: todo navegador e o projetor tocam. */
export function wavOf(pcm: Float32Array, rate = RATE): Blob {
  const b = new DataView(new ArrayBuffer(44 + pcm.length * 2))
  const str = (at: number, s: string) => { for (let i = 0; i < s.length; i++) b.setUint8(at + i, s.charCodeAt(i)) }
  str(0, 'RIFF'); b.setUint32(4, 36 + pcm.length * 2, true); str(8, 'WAVEfmt ')
  b.setUint32(16, 16, true); b.setUint16(20, 1, true); b.setUint16(22, 1, true)
  b.setUint32(24, rate, true); b.setUint32(28, rate * 2, true); b.setUint16(32, 2, true); b.setUint16(34, 16, true)
  str(36, 'data'); b.setUint32(40, pcm.length * 2, true)
  for (let i = 0; i < pcm.length; i++) b.setInt16(44 + i * 2, Math.max(-1, Math.min(1, pcm[i])) * 32767, true)
  return new Blob([b.buffer as ArrayBuffer], { type: 'audio/wav' })
}

const toBlob = (c: HTMLCanvasElement, type: string) => new Promise<Blob | null>((ok) => c.toBlob(ok, type, 0.85))

export async function prepareImage(f: File): Promise<Prepared> {
  if (f.size > MAX_INPUT) throw new Error('Imagem grande demais')
  const bmp = await createImageBitmap(f).catch(() => { throw new Error('Não deu para abrir esta imagem') })
  try {
    // GIF pequeno vai inteiro, para não perder a animação
    const gif = f.type === 'image/gif'
    if (gif && f.size <= OWN_MAX && Math.max(bmp.width, bmp.height) <= 1024) return { kind: 'img', file: f }
    const c = document.createElement('canvas')
    ;[c.width, c.height] = fit(bmp.width, bmp.height)
    c.getContext('2d')!.drawImage(bmp, 0, 0, c.width, c.height)
    let out = await toBlob(c, 'image/webp')
    if (out?.type !== 'image/webp') out = await toBlob(c, 'image/png') // Safari antigo não grava WebP
    if (!out || out.size > OWN_MAX) throw new Error('Não deu para preparar esta imagem')
    return { kind: 'img', file: out, note: gif ? 'GIF grande demais: vai só a primeira imagem.' : undefined }
  } finally { bmp.close() }
}

export async function prepareSound(f: File): Promise<Prepared> {
  if (f.size > MAX_INPUT) throw new Error('Áudio grande demais (máx. 40 MB)')
  // o contexto offline já converte para a taxa e o canal pedidos
  const probe = new OfflineAudioContext(1, 1, RATE)
  const src = await probe.decodeAudioData(await f.arrayBuffer()).catch(() => { throw new Error('Não deu para abrir este áudio') })
  const secs = Math.min(OWN_SECONDS, src.duration)
  const len = Math.floor(secs * RATE)
  if (len < 1) throw new Error('Este áudio está vazio')
  const ctx = new OfflineAudioContext(1, len, RATE)
  const node = ctx.createBufferSource()
  node.buffer = src
  node.connect(ctx.destination)
  node.start()
  const pcm = (await ctx.startRendering()).getChannelData(0)
  return { kind: 'sound', file: wavOf(pcm), note: src.duration > OWN_SECONDS + 0.05 ? `Vão só os primeiros ${OWN_SECONDS} segundos.` : undefined }
}

/** Manda para a RAM do projetor e devolve o endereço temporário. */
export async function uploadOwn(file: Blob, room?: string): Promise<string> {
  const r = await fetch(room ? `/api/games/room/${room}/blob` : '/api/blob', { method: 'POST', body: file })
  if (!r.ok) throw new Error((await r.text()).trim() || 'Não deu para enviar')
  return ((await r.json()) as { url: string }).url
}
