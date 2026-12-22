import { loadConfig, runTurn } from './assistant'

/**
 * Repertórios simples de um arquivo só (data/<jogo>/index.json): baixa pelo jsDelivr e
 * guarda no localStorage pela `versao`. Sem rede, usa o último guardado.
 */
export const DATA_BASE = 'https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/'

export async function repertorio<T extends { versao: string }>(jogo: string): Promise<T> {
  const key = `hy300.rep.${jogo}`
  let saved: T | null = null
  try { saved = JSON.parse(localStorage.getItem(key) ?? 'null') } catch { /* sem cache */ }
  try {
    const base = localStorage.getItem('hy300.dataBase') || DATA_BASE
    const r = await fetch(`${base}${jogo}/index.json${saved ? `?v=${Date.now() >> 22}` : ''}`)
    if (!r.ok) throw new Error(`HTTP ${r.status}`)
    const j = (await r.json()) as T
    try { localStorage.setItem(key, JSON.stringify(j)) } catch { /* cheio */ }
    return j
  } catch (e) {
    if (saved) return saved
    throw e
  }
}

/** Embaralha uma cópia. */
export const shuffled = <T,>(xs: T[]): T[] => {
  const a = [...xs]
  for (let i = a.length - 1; i > 0; i--) { const j = Math.floor(Math.random() * (i + 1)); [a[i], a[j]] = [a[j], a[i]] }
  return a
}

/** Pede à IA deste navegador uma lista curta de textos. */
export async function aiList(pedido: string, n = 8): Promise<string[]> {
  if (!loadConfig()) throw new Error('Configure uma IA no Assistente primeiro')
  let got: string[] = []
  const msgs = await runTurn({
    maxSteps: 1,
    tools: [{ name: 'entregar', description: 'Entrega a lista pedida', mutating: false, parameters: { type: 'object', properties: { itens: { type: 'array', items: { type: 'string' } } }, required: ['itens'] } }],
    callTool: async (_n, a) => { got = ((a as { itens?: unknown[] })?.itens ?? []).map(String); return { ok: true } },
    system: 'Você cria conteúdo para jogos de festa em família, em português do Brasil, bem-humorado e sem ofender ninguém. Entregue a lista com a ferramenta "entregar" (ou, se não puder, um item por linha, sem numeração).',
    history: [{ role: 'user', content: `${pedido} Gere ${n} itens.` }],
  })
  if (!got.length) got = msgs.filter((m) => m.role === 'assistant').map((m) => (m as { content?: string | null }).content ?? '').join('\n').split('\n')
  return got.map((l) => l.replace(/^\s*(\d+[.)]|[-*•])\s*/, '').trim()).filter((l) => l.length > 3 && l.length < 140).slice(0, n)
}

/** Definição de uma palavra no Dicionário Aberto (api.dicionario-aberto.net), ou null. */
export async function dicionarioAberto(word: string): Promise<string | null> {
  const r = await fetch(`https://api.dicionario-aberto.net/word/${encodeURIComponent(word.trim().toLowerCase())}`)
  if (!r.ok) return null
  const j = (await r.json()) as { xml?: string }[]
  for (const e of j ?? []) {
    const m = /<def>([\s\S]*?)<\/def>/i.exec(e.xml ?? '')
    if (m) {
      const def = m[1].replace(/<[^>]+>/g, '').replace(/_/g, '').split('\n').map((s) => s.trim()).filter(Boolean)[0]
      if (def) return def.slice(0, 140)
    }
  }
  return null
}
