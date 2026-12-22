// Recalcula o total e a versão (hash do conteúdo) do index.json depois de editar as réguas.
// Uso: node data/termometro/versao.mjs
import { createHash } from 'node:crypto'
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const dir = dirname(fileURLToPath(import.meta.url))
const read = (f) => readFileSync(join(dir, f), 'utf8').replace(/\r\n/g, '\n')
const body = read('reguas.json')
const reguas = JSON.parse(body).reguas
for (const r of reguas) if (!Array.isArray(r) || r.length !== 2 || !r[0] || !r[1] || r.some((s) => [...s].length > 28)) throw new Error('régua inválida: ' + JSON.stringify(r))
const idx = { schema: 1, versao: createHash('sha256').update(body).digest('hex').slice(0, 12), arquivo: 'reguas.json', total: reguas.length }
writeFileSync(join(dir, 'index.json'), JSON.stringify(idx, null, 2) + '\n')
console.log(idx.versao, idx.total)
