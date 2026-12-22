/** 8040 -> "2h14"; 300 -> "5min"; 40 -> "40s" */
export function duration(sec: number): string {
  const s = Math.max(0, Math.floor(sec))
  const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60)
  if (h > 0) return `${h}h${String(m).padStart(2, '0')}`
  if (m > 0) return `${m}min`
  return `${s}s`
}

/** Contagem regressiva: 3490 -> "58:10"; 4000 -> "1:06:40" */
export function countdown(sec: number): string {
  const s = Math.max(0, Math.round(sec))
  const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60), r = s % 60
  const mm = String(m).padStart(h ? 2 : 1, '0'), ss = String(r).padStart(2, '0')
  return h ? `${h}:${mm}:${ss}` : `${mm}:${ss}`
}

/** Horario local HH:MM de um instante. */
export function clock(d: Date): string {
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

/** Tamanho legível: 0 B, 512 B, 1,5 KB, 12 MB, 3,2 GB. */
export function bytes(n: number): string {
  const u = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  while (n >= 1024 && i < u.length - 1) { n /= 1024; i++ }
  const v = i === 0 || n >= 10 ? Math.round(n).toString() : n.toFixed(1).replace('.', ',')
  return `${v} ${u[i]}`
}
