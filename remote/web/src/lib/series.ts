/** Historico curto das estatisticas, so no navegador (nada gravado no projetor). */
export type Sample = { t: number; temp: number | null; cpu: number; ram: number }
export const MAX_SAMPLES = 60 // 3 min a cada 3 s

export function push(list: Sample[], s: Sample, max = MAX_SAMPLES): Sample[] {
  const out = list.length >= max ? list.slice(list.length - max + 1) : [...list]
  out.push(s)
  return out
}

/** Pontos de um polyline SVG (viewBox 0..w x 0..h), escala fixa [min,max]. */
export function points(vals: (number | null)[], w: number, h: number, min: number, max: number): string {
  const v = vals.filter((x): x is number => x != null)
  if (v.length < 2) return ''
  const span = max - min || 1
  return v.map((x, i) => {
    const y = h - (Math.min(max, Math.max(min, x)) - min) / span * h
    return `${(i / (v.length - 1) * w).toFixed(1)},${y.toFixed(1)}`
  }).join(' ')
}
