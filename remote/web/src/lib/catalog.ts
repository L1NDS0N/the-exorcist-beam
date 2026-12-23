/**
 * Vitrine dos jogos (#cards): categoria, duração e dificuldade de cada jogo, e a arte do cartão.
 * A arte é o Noto Emoji parado (Google, CC BY 4.0), o mesmo do resto do painel;
 * se a imagem falhar, o cartão mostra o emoji em texto.
 */
import { lookOf, type GameDef } from './games'
import { notoStill } from './noto'
import { moveHints } from './aiplayer'

export type Category = 'palavras' | 'quiz' | 'desenho' | 'blefe' | 'tabuleiro' | 'cartas' | 'memoria' | 'festa'
export const categories: { id: Category; label: string; emoji: string }[] = [
  { id: 'palavras', label: 'Palavras', emoji: '🔤' },
  { id: 'quiz', label: 'Quiz e conhecimento', emoji: '🧠' },
  { id: 'desenho', label: 'Desenho e mímica', emoji: '🎨' },
  { id: 'blefe', label: 'Blefe e dedução', emoji: '🕵️' },
  { id: 'tabuleiro', label: 'Tabuleiro e estratégia', emoji: '♟️' },
  { id: 'cartas', label: 'Cartas', emoji: '🃏' },
  { id: 'memoria', label: 'Memória e reflexo', emoji: '⚡' },
  { id: 'festa', label: 'Festa e família', emoji: '🎉' },
]

export type Level = 1 | 2 | 3
export const levelLabel: Record<Level, string> = { 1: 'Fácil', 2: 'Médio', 3: 'Difícil' }
type Meta = { cat: Category; min: number; level: Level; net?: boolean }
/** [categoria, minutos, dificuldade, precisa de internet] */
const meta: Record<string, Meta> = {
  adedanha: { cat: 'palavras', min: 10, level: 2 },
  megasenha: { cat: 'palavras', min: 10, level: 2 },
  forca: { cat: 'palavras', min: 5, level: 1 },
  letra: { cat: 'palavras', min: 10, level: 2 },
  bomba: { cat: 'palavras', min: 5, level: 1 },
  cadeia: { cat: 'palavras', min: 10, level: 1 },
  pistas: { cat: 'palavras', min: 15, level: 2 },
  quiz: { cat: 'quiz', min: 10, level: 2 },
  bandeiras: { cat: 'quiz', min: 10, level: 2, net: true },
  escada: { cat: 'quiz', min: 15, level: 3 },
  royale: { cat: 'quiz', min: 10, level: 2 },
  termometro: { cat: 'quiz', min: 10, level: 2 },
  stopimg: { cat: 'quiz', min: 10, level: 2, net: true },
  rabisco: { cat: 'desenho', min: 15, level: 1 },
  mimica: { cat: 'desenho', min: 15, level: 1 },
  costas: { cat: 'desenho', min: 10, level: 1 },
  quemsou: { cat: 'blefe', min: 10, level: 1 },
  infiltrado: { cat: 'blefe', min: 10, level: 2 },
  detetive: { cat: 'blefe', min: 15, level: 3 },
  fuga: { cat: 'blefe', min: 15, level: 3 },
  mentira: { cat: 'blefe', min: 10, level: 1 },
  fantasma: { cat: 'blefe', min: 10, level: 2 },
  mestre: { cat: 'blefe', min: 20, level: 2 },
  naval: { cat: 'tabuleiro', min: 15, level: 2 },
  velha: { cat: 'tabuleiro', min: 5, level: 1 },
  grade: { cat: 'tabuleiro', min: 10, level: 3 },
  domino: { cat: 'tabuleiro', min: 15, level: 2 },
  quebracabeca: { cat: 'tabuleiro', min: 10, level: 2, net: true },
  oito: { cat: 'cartas', min: 15, level: 2 },
  descarta: { cat: 'cartas', min: 15, level: 1 },
  memoria: { cat: 'memoria', min: 10, level: 1 },
  sequencia: { cat: 'memoria', min: 5, level: 2 },
  duplas: { cat: 'memoria', min: 10, level: 1 },
  memes: { cat: 'festa', min: 15, level: 1, net: true },
  bingo: { cat: 'festa', min: 20, level: 1 },
  batata: { cat: 'festa', min: 5, level: 1 },
  quemfamilia: { cat: 'festa', min: 15, level: 1 },
}
const fallback: Meta = { cat: 'festa', min: 10, level: 1 }
export const metaOf = (id: string): Meta => meta[id] ?? fallback
/** A IA do anfitrião sabe jogar este jogo. */
export const aiPlays = (id: string) => id in moveHints

/** Codepoints de um emoji (sem o seletor fe0f), para a URL do Noto. */
export const codepoints = (emoji: string) => [...emoji].map((c) => c.codePointAt(0)!.toString(16)).filter((x) => x !== 'fe0f').join('_')
/** Arte do cartão: Noto parado de 128 px. */
export const artOf = (id: string) => notoStill(codepoints(lookOf(id).emoji))

const fold = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
/** Jogos agrupados por categoria (ordem da lista), filtrados por categoria e busca. */
export function grouped(games: GameDef[], cat: Category | '', q: string) {
  const t = fold(q.trim())
  const ok = games.filter((g) => (!cat || metaOf(g.id).cat === cat) && (!t || fold(`${g.name} ${g.about}`).includes(t)))
  return categories.map((c) => ({ ...c, games: ok.filter((g) => metaOf(g.id).cat === c.id) })).filter((c) => c.games.length)
}
