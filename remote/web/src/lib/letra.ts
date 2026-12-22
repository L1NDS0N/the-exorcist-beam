// Uma Letra Por Vez (#108): o agente não tem dicionário; quem confere é o navegador do
// anfitrião, com a lista da Bomba (data/decks) e o Dicionário Aberto como reserva.
import { deckEntries } from './decks'
import { wordExists } from './wordsource'

/** Maiúsculas sem acento e só letras (como o agente guarda o pedaço). */
export const plain = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toUpperCase().replace(/[^A-Z]/g, '')

let words: Promise<Set<string>> | null = null

/** Lista de palavras conhecidas (uma vez por página). */
export function knownWords(o: { fetch?: typeof fetch } = {}): Promise<Set<string>> {
  words ??= deckEntries('bomba', o).then((list) => new Set(list.map((e) => plain(e.w)).filter((w) => w.length >= 3))).catch(() => new Set<string>())
  return words
}

/** A palavra existe? true/false; null = não deu para saber (o anfitrião decide). */
export async function isWord(w: string, o: { fetch?: typeof fetch; online?: boolean } = {}): Promise<boolean | null> {
  const k = plain(w)
  if (k.length < 2) return false
  if ((await knownWords(o)).has(k)) return true
  if (o.online === false) return null
  return wordExists(w, o)
}
