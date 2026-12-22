export type LogLine = { t: string; pid: number; lv: string; tag: string; msg: string; app: string }

export const levels: [string, string][] = [['V', 'Tudo (verbose)'], ['D', 'Depuração ou mais'], ['I', 'Informação ou mais'], ['W', 'Avisos e erros'], ['E', 'Só erros']]

/** Linhas guardadas no navegador; as mais antigas saem. */
export const maxLines = 3000

/**
 * Junta um lote ao que já está na tela. `resumed`: primeiro lote depois de reconectar; o logcat
 * repete as linhas do último instante visto, que saem aqui.
 */
export function append(buf: LogLine[], batch: LogLine[], resumed = false): LogLine[] {
  const last = buf.at(-1)?.t
  const id = (l: LogLine) => `${l.t}|${l.pid}|${l.tag}|${l.msg}`
  const seen = new Set(resumed ? buf.filter((l) => l.t === last).map(id) : [])
  return [...buf, ...batch.filter((l) => !seen.has(id(l)))].slice(-maxLines)
}

/** Filtro por app e por texto (tag, mensagem ou app), sem diferenciar maiúsculas. */
export function filterLogs(lines: LogLine[], app: string, q: string): LogLine[] {
  const s = q.trim().toLowerCase()
  return lines.filter((l) => (!app || l.app === app) && (!s || `${l.tag} ${l.msg} ${l.app}`.toLowerCase().includes(s)))
}

/** Apps presentes nas linhas, em ordem alfabética. */
export const appsIn = (lines: LogLine[]) => [...new Set(lines.map((l) => l.app))].filter(Boolean).sort()

/** Texto do arquivo baixado. */
export const toText = (lines: LogLine[]) => lines.map((l) => `${l.t} ${l.pid} ${l.lv} ${l.tag}: ${l.msg}${l.app ? `  [${l.app}]` : ''}`).join('\n') + '\n'
