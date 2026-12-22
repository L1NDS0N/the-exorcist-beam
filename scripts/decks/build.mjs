#!/usr/bin/env node
// Gera data/decks/ (repertório estático dos jogos, #90).
//
//   node scripts/decks/build.mjs            # curadoria local + Wikidata/IBGE
//   node scripts/decks/build.mjs --offline  # só a curadoria local (scripts/decks/curated)
//
// Curadoria: scripts/decks/curated/<id>.txt, linhas "1: a, b, c" (1 = fácil, 2 = médio,
// 3 = difícil). Variantes com "|": "homem-aranha|homem aranha|spiderman". Dica com "#":
// "saci#folclore". Linhas com "//" são comentário. Quiz: curated/quiz.txt, uma linha por
// enigma "emojis|tema|resposta;variante;variante".
// Fontes da internet complementam a curadoria (nunca a substituem), com filtro forte.
// Os JSON gerados são commitados; o navegador os busca pelo jsDelivr na hora da partida.
import { createHash } from 'node:crypto'
import { mkdirSync, readFileSync, writeFileSync, existsSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))
const OUT = join(HERE, '..', '..', 'data', 'decks')
const OFFLINE = process.argv.includes('--offline')
const UA = 'the-exorcist-beam-decks/1.0 (repertorio de jogos)'

// id, título, grupo (pasta), jogos, origem extra na internet (opcional).
const W = ['megasenha', 'duplas', 'infiltrado', 'rabisco', 'cadeia', 'quemsou']
const sub = (...c) => `VALUES ?c { ${c.map((x) => 'wd:' + x).join(' ')} } ?i wdt:P31|wdt:P279 ?c .`
export const DECKS = [
  { id: 'animais', title: 'Animais', games: W, web: { where: `?i wdt:P31 wd:Q16521 ; wdt:P1034|wdt:P2250|wdt:P3063 ?v .`, min: 40 } },
  { id: 'comida', title: 'Comida e bebida', games: W, web: { where: sub('Q746549', 'Q2095'), min: 20 } },
  { id: 'frutas', title: 'Frutas, verduras e legumes', games: W, web: { where: sub('Q1364', 'Q3314483', 'Q11004'), min: 12 } },
  { id: 'casa', title: 'Casa', games: W },
  { id: 'coisas', title: 'Coisas e objetos', games: W },
  { id: 'lugares', title: 'Lugares', games: W },
  { id: 'profissoes', title: 'Profissões', games: W },
  { id: 'natureza', title: 'Natureza', games: W },
  { id: 'corpo', title: 'Corpo e saúde', games: W },
  { id: 'festa', title: 'Festa e sentimentos', games: W },
  { id: 'acoes', title: 'Ações', games: ['megasenha', 'duplas', 'rabisco', 'cadeia'] },
  { id: 'esportes', title: 'Esportes e lazer', games: W, web: { where: sub('Q31629', 'Q349'), min: 25 } },
  { id: 'escola', title: 'Escola e escritório', games: W },
  { id: 'roupas', title: 'Roupas e acessórios', games: W },
  { id: 'transportes', title: 'Transportes', games: W },
  { id: 'musica', title: 'Música e instrumentos', games: W, web: { where: sub('Q34379'), min: 15 } },
  { id: 'tecnologia', title: 'Tecnologia', games: W },
  { id: 'fantasia', title: 'Fantasia e folclore', games: W },
  { id: 'brasil', title: 'Coisas do Brasil', games: W },
  { id: 'paises', title: 'Países', games: W, web: { where: `?i wdt:P31 wd:Q6256 .`, min: 0, keepCase: true, all: true } },
  { id: 'cidades', title: 'Cidades do Brasil', games: ['megasenha', 'duplas', 'infiltrado', 'adedanha'], ibge: true, keepCase: true },
  { id: 'famosos', title: 'Famosos', games: ['quemsou', 'megasenha', 'duplas'], keepCase: true, web: { where: `?i wdt:P27 wd:Q155 ; wdt:P31 wd:Q5 .`, min: 60, words: 3, keepCase: true } },
  { id: 'personagens', title: 'Personagens', games: ['quemsou', 'megasenha', 'duplas', 'rabisco'], keepCase: true },
  { id: 'filmes', title: 'Filmes e séries', games: ['quemsou', 'megasenha', 'duplas'], keepCase: true },
  { id: 'bomba', title: 'Palavras válidas (Bomba)', games: ['bomba'] },
  { id: 'quiz', title: 'Enigmas de emoji', games: ['quiz'], quiz: true },
]

// Categorias naturalmente menores (meta de 500 não se aplica).
const SMALL = {
  paises: 'categoria pequena por natureza: todos os países reconhecidos',
  frutas: 'categoria pequena por natureza: frutas, verduras e temperos conhecidos',
  roupas: 'categoria pequena por natureza: peças e acessórios conhecidos',
  transportes: 'categoria pequena por natureza: veículos conhecidos',
  musica: 'categoria pequena por natureza: instrumentos, gêneros e termos conhecidos',
  quiz: 'enigmas de emoji escritos à mão',
}

export const fold = (w) => w.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/[-\s]+/g, ' ').trim()

export function goodWord(w, words = 1) {
  w = w.trim()
  if (w.length < 2 || w.length > 26) return false
  if (/[\d()[\]{}:/,;"_.!?&+@#]/.test(w)) return false
  if (w.split(/\s+/).length > words) return false
  if (words === 1 && w === w.toUpperCase()) return false
  return /^[\p{L}][\p{L}\p{M}' -]*$/u.test(w)
}

/** Lê um arquivo de curadoria. */
export function parseCurated(text) {
  const out = []
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.replace(/\/\/.*$/, '').trim()
    const m = /^([123])\s*:\s*(.*)$/.exec(line)
    if (!m) continue
    for (const item of m[2].split(',')) {
      const [body, hint] = item.split('#').map((s) => s.trim())
      const [w, ...alt] = body.split('|').map((s) => s.trim()).filter(Boolean)
      if (!w) continue
      const e = { w, d: Number(m[1]) }
      if (alt.length) e.alt = alt
      if (hint) e.hint = hint
      out.push(e)
    }
  }
  return out
}

/** Junta entradas sem repetir (nem variante de outra). */
export function merge(lists) {
  const seen = new Set()
  const out = []
  for (const e of lists.flat()) {
    const keys = [e.w, ...(e.alt ?? [])].map(fold)
    if (keys.some((k) => seen.has(k))) continue
    keys.forEach((k) => seen.add(k))
    out.push(e)
  }
  return out
}

async function getJSON(url) {
  for (let i = 0; i < 3; i++) {
    try {
      const r = await fetch(url, { headers: { Accept: 'application/sparql-results+json, application/json', 'User-Agent': UA } })
      if (r.ok) return await r.json()
      console.warn('  HTTP', r.status)
    } catch (e) { console.warn('  ', e.message) }
    await new Promise((s) => setTimeout(s, 3000 * (i + 1)))
  }
  return null
}

async function wikidata(src) {
  const label = `OPTIONAL { ?i rdfs:label ?b . FILTER(lang(?b) = "pt-br") } ?i rdfs:label ?p . FILTER(lang(?p) = "pt") BIND(COALESCE(?b, ?p) AS ?l)`
  const q = `SELECT ?l (MAX(?s) AS ?n) WHERE { ${src.where} ?i wikibase:sitelinks ?s . FILTER(?s >= ${src.min}) ${label} } GROUP BY ?l ORDER BY DESC(?n) LIMIT 1200`
  const j = await getJSON('https://query.wikidata.org/sparql?format=json&query=' + encodeURIComponent(q))
  if (!j) return []
  // Só os 60% mais populares (o resto é obscuro demais); a curadoria já cobre o fácil,
  // então da internet vem médio (metade de cima) e difícil.
  const rows = j.results.bindings.map((b) => ({ w: b.l.value, n: Number(b.n.value) }))
    .filter((x) => goodWord(x.w, src.words ?? 1) && (x.w.match(/-/g) ?? []).length < 2 && !/[kwy]/i.test(src.keepCase ? '' : x.w))
  const keep = src.all ? rows : rows.slice(0, Math.ceil(rows.length * 0.6))
  return keep.map((x, i) => ({ w: src.keepCase ? x.w : x.w.toLowerCase(), d: src.all ? Math.min(3, 1 + Math.floor(3 * i / keep.length)) : i < keep.length / 2 ? 2 : 3 }))
}

const CAPITAIS = new Set(['Rio Branco', 'Maceió', 'Macapá', 'Manaus', 'Salvador', 'Fortaleza', 'Brasília', 'Vitória', 'Goiânia', 'São Luís', 'Cuiabá',
  'Campo Grande', 'Belo Horizonte', 'Belém', 'João Pessoa', 'Curitiba', 'Recife', 'Teresina', 'Rio de Janeiro', 'Natal', 'Porto Alegre', 'Porto Velho',
  'Boa Vista', 'Florianópolis', 'São Paulo', 'Aracaju', 'Palmas'])

async function ibge() {
  // Municípios com mais de ~100 mil habitantes ficam de fora da API simples; usamos
  // nome curto como proxy de "conhecido": capitais fáceis, nomes curtos médios.
  const rows = await getJSON('https://servicodados.ibge.gov.br/api/v1/localidades/municipios?view=nivelado')
  if (!rows) return []
  const names = [...new Set(rows.map((r) => r['municipio-nome']))].filter((n) => goodWord(n, 3))
  return names.filter((n) => CAPITAIS.has(n) || n.length <= 9).slice(0, 900)
    .map((w) => ({ w, d: CAPITAIS.has(w) ? 1 : w.length <= 6 ? 2 : 3 }))
}

function parseQuiz(text) {
  const out = []
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.trim()
    if (!line || line.startsWith('//')) continue
    const [e, t, a] = line.split('|')
    if (!e || !t || !a) continue
    const [w, ...alt] = a.split(';').map((s) => s.trim()).filter(Boolean)
    const x = { w, d: 2, hint: t.trim(), emoji: e.trim() }
    if (alt.length) x.alt = alt
    out.push(x)
  }
  return out
}

const sha = (s) => createHash('sha256').update(s).digest('hex').slice(0, 16)

async function main() {
  mkdirSync(OUT, { recursive: true })
  const index = { schema: 1, generated: new Date().toISOString().slice(0, 10), decks: [] }
  for (const d of DECKS) {
    const file = join(HERE, 'curated', d.id + '.txt')
    const text = existsSync(file) ? readFileSync(file, 'utf8') : ''
    let entries
    if (d.quiz) entries = merge([parseQuiz(text)])
    else if (d.id === 'bomba') {
      // Palavras simples (uma só, sem hífen) das listas de substantivos: base da Bomba.
      entries = merge(index.decks.filter((x) => !['famosos', 'personagens', 'filmes', 'cidades', 'paises'].includes(x.id))
        .flatMap((x) => JSON.parse(readFileSync(join(OUT, x.path), 'utf8')).entries)
        .filter((e) => /^\p{Ll}+$/u.test(e.w)).map((e) => ({ w: e.w, d: e.d })))
    }
    else {
      const extra = []
      if (!OFFLINE && d.web) { console.log('wikidata', d.id); extra.push(await wikidata(d.web)) }
      if (!OFFLINE && d.ibge) { console.log('ibge', d.id); extra.push(await ibge()) }
      entries = merge([parseCurated(text), ...extra])
    }
    // Ordem estável (o hash só muda quando o conteúdo muda).
    entries.sort((a, b) => a.d - b.d || fold(a.w).localeCompare(fold(b.w)))
    const body = JSON.stringify({ id: d.id, title: d.title, entries })
    const path = `${d.id}.json`
    writeFileSync(join(OUT, path), body + '\n')
    const levels = [1, 2, 3].map((n) => entries.filter((e) => e.d === n).length)
    const x = { id: d.id, title: d.title, games: d.games, path, count: entries.length, levels, hash: sha(body) }
    if (SMALL[d.id]) x.note = SMALL[d.id]
    else if (entries.length < 500 && !d.quiz) x.note = 'abaixo da meta de 500: curadoria em andamento'
    index.decks.push(x)
    console.log(`${d.id.padEnd(12)} ${entries.length}`)
  }
  index.version = sha(JSON.stringify(index.decks.map((x) => x.hash)))
  writeFileSync(join(OUT, 'index.json'), JSON.stringify(index, null, 1) + '\n')
  console.log('total', index.decks.reduce((s, x) => s + x.count, 0))
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) await main()
