import type { Core, Proc } from './api'

/** Tooltip do botao de encerrar: o motivo quando o processo e protegido. */
export const killTip = (p: Proc) => (p.protected ? `Protegido: ${p.protected}` : 'Encerrar processo')

/** Pergunta de confirmacao antes de encerrar. */
export const killQuestion = (p: Proc) => `Encerrar ${p.name} (pid ${p.pid})? O que não foi salvo nele se perde.`

export type ProcSort = 'name' | 'pss' | 'rss'

/** Ordena a lista do Monitor sem mexer na original. Sem PSS medido, vale o RSS. */
export function sortProcs(l: Proc[], by: ProcSort): Proc[] {
  if (by === 'name') return [...l].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
  const v = (p: Proc) => (by === 'pss' ? p.pssMB || p.rssMB : p.rssMB)
  return [...l].sort((a, b) => v(b) - v(a))
}

/** "34% · 1,20 GHz", "desligado" ou so o uso quando o kernel nao informa a frequencia. */
export function coreText(c: Core): string {
  if (!c.online) return 'desligado'
  const ghz = c.mhz ? ` · ${(c.mhz / 1000).toFixed(2).replace('.', ',')} GHz` : ''
  return `${Math.round(c.pct)}%${ghz}`
}
