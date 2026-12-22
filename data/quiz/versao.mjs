// Recalcula totais e a versão (hash do conteúdo) do index.json depois de editar o repertório.
// Uso: node data/quiz/versao.mjs
import { createHash } from 'node:crypto'
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const dir = dirname(fileURLToPath(import.meta.url))
const read = (f) => readFileSync(join(dir, f), 'utf8').replace(/\r\n/g, '\n')
const idx = JSON.parse(read('index.json'))
idx.paises.total = JSON.parse(read(idx.paises.arquivo)).paises.length
for (const c of idx.perguntas) c.total = JSON.parse(read(c.arquivo)).perguntas.length
const h = createHash('sha256')
for (const f of [idx.paises.arquivo, ...idx.perguntas.map((c) => c.arquivo)]) h.update(read(f))
idx.versao = h.digest('hex').slice(0, 12)
writeFileSync(join(dir, 'index.json'), JSON.stringify(idx, null, 2) + '\n')
console.log(idx.versao, idx.paises.total, idx.perguntas.reduce((s, c) => s + c.total, 0))
