// Comprime o painel no build: o agente embute só o .gz (binário menor) e o manda pronto, sem gastar CPU.
import { readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { gzipSync } from 'node:zlib'
const dir = new URL('../../agent/internal/webui/dist/', import.meta.url)
for (const f of readdirSync(dir, { recursive: true })) {
  if (!/\.(js|css|html|svg|json|webmanifest)$/.test(f)) continue
  const u = new URL(f.replaceAll('\\', '/'), dir)
  writeFileSync(new URL(u.href + '.gz'), gzipSync(readFileSync(u), { level: 9 }))
  rmSync(u)
}
