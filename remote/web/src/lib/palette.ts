export type RGB = [number, number, number]

/**
 * Extrai ate 3 cores dominantes de pixels RGBA (ex.: getImageData de um canvas reduzido).
 * Agrupa em caixas de cor, prioriza areas grandes e saturadas e descarta cores parecidas.
 * Devolve null se a imagem for quase toda preta (print de conteudo com DRM).
 */
export function extractPalette(data: ArrayLike<number>, step = 1): RGB[] | null {
  const buckets = new Map<string, { n: number; r: number; g: number; b: number }>()
  let lumSum = 0
  let count = 0
  for (let i = 0; i + 3 < data.length; i += 4 * step) {
    const r = data[i], g = data[i + 1], b = data[i + 2]
    lumSum += r + g + b
    count++
    const key = `${r >> 5},${g >> 5},${b >> 5}`
    const k = buckets.get(key) ?? { n: 0, r: 0, g: 0, b: 0 }
    k.n++; k.r += r; k.g += g; k.b += b
    buckets.set(key, k)
  }
  if (count === 0 || lumSum / (count * 3) < 12) return null
  const list = [...buckets.values()].map((o) => {
    const c: RGB = [o.r / o.n, o.g / o.n, o.b / o.n]
    const mx = Math.max(...c), mn = Math.min(...c)
    return { n: o.n, c, s: mx ? (mx - mn) / mx : 0, v: mx }
  })
  list.sort((a, b) => b.n * (0.4 + b.s) - a.n * (0.4 + a.s))
  const out: RGB[] = []
  for (const o of list) {
    if (o.v < 25) continue
    if (out.every((p) => Math.abs(p[0] - o.c[0]) + Math.abs(p[1] - o.c[1]) + Math.abs(p[2] - o.c[2]) > 90)) out.push(o.c)
    if (out.length === 3) break
  }
  if (out.length === 0) return null
  while (out.length < 3) out.push(out[out.length - 1])
  return out.map((c) => c.map(Math.round) as RGB)
}

/** Escurece uma cor para o fundo, garantindo leitura do texto claro por cima. */
export function forBackground([r, g, b]: RGB, maxLum = 110): RGB {
  const lum = 0.2126 * r + 0.7152 * g + 0.0722 * b
  const k = lum > maxLum ? maxLum / lum : 1
  return [Math.round(r * k), Math.round(g * k), Math.round(b * k)]
}

/** Cores de marca para quando o print vem preto (DRM). */
export const brandColors: Record<string, RGB[]> = {
  'com.amazon.amazonvideo.livingroom': [[0, 168, 225], [26, 43, 74], [0, 90, 140]],
  'io.github.aedev.flow': [[214, 40, 40], [60, 20, 30], [120, 30, 40]],
}

export const rgb = (c: RGB) => `rgb(${c[0]},${c[1]},${c[2]})`
