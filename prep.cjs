const fs=require('fs');
const P={
Megasenha:[`/** Minhas palavras vão como estão; internet: o navegador busca; senão, monte do repertório. */
async function prepare(o: Record<string, unknown>) {
  const { cats, ...rest } = o as { cats: string[]; theme: string; level: string }
  if (rest.theme === 'meu') return rest
  if (rest.theme !== 'web') return withDeck('megasenha', rest)
  const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
  return { ...rest, theme: '', cards }
}`],
Bingo:[`async function prepare(o: Record<string, unknown>) {
  const { cats, ...rest } = o as { cats: string[]; theme: string }
  if (rest.theme !== 'web') return rest
  const cards = (await fetchWords(cats, '')).map((w) => ({ word: w.word, theme: w.theme }))
  return { ...rest, cards }
}`],
Forca:[`/** Mesmo caminho da Megasenha: o navegador busca e manda o baralho; só o agente guarda. */
async function prepare(o: Record<string, unknown>) {
  const { cats, ...rest } = o as { cats: string[]; theme: string; level: string }
  if (rest.theme !== 'web') return rest
  const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
  return { ...rest, theme: '', cards }
}`],
Grade:[`async function prepare(o: Record<string, unknown>) {
  const { cats, web, ...rest } = o as { cats: string[]; web: boolean; level: string }
  if (!web) return rest
  const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
  return { ...rest, cards }
}`],
Mimica:[`/** Palavras das fontes públicas (só o navegador busca); sem rede, o projetor usa o baralho dele. */
async function prepare(o: Record<string, unknown>) {
  const { cats, web, ...rest } = o as { cats: string[]; web: boolean; level: string }
  if (!web) return rest
  const cards = (await fetchWords(cats, rest.level)).map((w) => ({ word: w.word, theme: w.theme }))
  return { ...rest, cards }
}`],
Duplas:[`const prepare = (o: Record<string, unknown>) => withDeck('duplas', o)`],
Infiltrado:[`/** Monte do repertório estático (data/decks); sem rede, o agente usa o embutido. */
const prepare = (o: Record<string, unknown>) => withDeck('infiltrado', o)`],
QuemSou:[`async function prepare(o: Record<string, unknown>) {
  const deck = o.deck === 'objetos' ? 'coisas' : String(o.deck ?? '')
  // 'filmes' nao existe no baralho embutido do agente: sem rede, cai em todos.
  return { ...o, deck: deck === 'filmes' ? '' : o.deck, cards: await drawCards('quemsou', deck ? [deck] : [], String(o.level ?? '')) }
}`],
Quiz:[`/** Enigmas do repertório estático (300+); sem rede, o agente usa os embutidos. */
const prepare = async (o: Record<string, unknown>) => ({ ...o, cards: await drawCards('quiz', ['quiz'], '', { max: 200 }) })`],
Rabisco:[`/** Só baralhos bons de desenhar (tag rabisco no índice). */
const prepare = async (o: Record<string, unknown>) => ({ ...o, cards: await drawCards('rabisco', [], String(o.level ?? '')) })`],
};
for (const [f,[code]] of Object.entries(P)) {
  const p=f+'.tsx';let s=fs.readFileSync(p,'utf8');const crlf=s.includes('\r\n');s=s.replace(/\r\n/g,'\n');
  s=s.replace(/(export const \w+: GameUI = \{ Phone, Tv) \}/, code+'\n\n$1, prepare }');
  fs.writeFileSync(p,crlf?s.replace(/\n/g,'\r\n'):s);
}
