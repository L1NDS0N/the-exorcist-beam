/** Pasta data/ do repositório: jsDelivr (CDN do GitHub, com CORS) e, se ele falhar, o GitHub direto. */
const CDN = 'https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/'
const RAW = 'https://raw.githubusercontent.com/L1NDS0N/the-exorcist-beam/main/data/'
/** Endereços de uma pasta de data/, na ordem em que se tenta. */
export const dataURLs = (dir: string): [string, string] => [CDN + dir, RAW + dir]

/** JSON do primeiro endereço que responder, com prazo por tentativa. */
export async function firstJSON(bases: string[], path: string, f: typeof fetch = fetch, init: RequestInit = {}): Promise<unknown> {
  let last: unknown
  for (const base of bases) {
    const ctl = new AbortController()
    const t = setTimeout(() => ctl.abort(), 10_000)
    try {
      const r = await f(base + path, { ...init, signal: ctl.signal })
      if (r.ok) return await r.json()
      last = new Error('HTTP ' + r.status)
    } catch (e) { last = e } finally { clearTimeout(t) }
  }
  throw last
}
