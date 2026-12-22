import { withRotation, type AIConfig } from './aikeys'
import { loadConfig } from './assistant'

/**
 * Três Pistas: banco de palavras com três pistas em frase (data/pistas no repositório,
 * servido pelo jsDelivr) e geração por IA no navegador do anfitrião. O projetor só
 * recebe a lista pronta, junto das opções da partida.
 */

export type Trio = { w: string; alt?: string[]; d: 1 | 2 | 3; cat: string; pistas: [string, string, string] }
export type Level = '' | 'facil' | 'medio' | 'dificil'

export const CDN = 'https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/pistas/'
const CACHE = 'hy300.pistas'

const fold = (s: string) => s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/[^a-z0-9]+/g, ' ').trim()

/** Palavras que entregam a categoria; proibidas em todas as pistas. */
export const categoryWords = ['fruta', 'animal', 'bicho', 'objeto', 'comida', 'profissao', 'lugar', 'cidade', 'pais', 'instrumento', 'esporte', 'doce', 'bebida', 'verdura', 'legume', 'planta', 'flor', 'ferramenta', 'roupa', 'veiculo', 'utensilio', 'eletrodomestico', 'movel']
/** Pronomes e artigos que denunciam gênero/número da resposta (proibidos na 1ª pista). */
const giveaway = /(?<![\p{L}])(ela|ele|elas|eles|nela|nele|dela|dele|nelas|neles|delas|deles|essa|esse|esta|este|aquela|aquele|um|uma|uns|umas)(?![\p{L}])/u

/** Raiz grosseira: as 4 primeiras letras (ou a palavra toda, se curta). */
const stem = (w: string) => (w.length <= 4 ? w : w.slice(0, 4))

/** Problemas de um trio (vazio = bom). Regras de qualidade valem para o banco e para a IA. */
export function problems(t: Partial<Trio>): string[] {
  const out: string[] = []
  const w = fold(String(t.w ?? ''))
  if (w.length < 2 || w.length > 30) out.push('palavra inválida')
  if (!Array.isArray(t.pistas) || t.pistas.length !== 3) return [...out, 'precisa de 3 pistas']
  const stems = [w, ...(t.alt ?? []).map(fold)].flatMap((x) => x.split(' ')).filter((x) => x.length >= 3).map(stem)
  t.pistas.forEach((raw, i) => {
    const p = fold(String(raw ?? ''))
    const words = p.split(' ').filter(Boolean)
    if (words.length < 2 || words.length > 12) out.push(`pista ${i + 1}: use de 2 a 12 palavras`)
    if (words.some((x) => stems.some((s) => x.startsWith(s)))) out.push(`pista ${i + 1}: entrega a palavra (mesma raiz)`)
    if (words.some((x) => categoryWords.includes(x.replace(/s$/, '')))) out.push(`pista ${i + 1}: diz a categoria`)
    if (i === 0 && giveaway.test(String(raw).toLowerCase())) out.push('pista 1: pronome ou artigo que denuncia a resposta')
  })
  if (new Set(t.pistas.map(fold)).size < 3) out.push('pistas repetidas')
  return out
}

export const valid = (t: Partial<Trio>) => problems(t).length === 0

/** Reserva embutida, para quando não houver rede nem cache. */
export const fallback: Trio[] = [
  {w: "Saudade",d: 1,cat: "sentimentos",pistas: ["Palavra que dizem não ter tradução.","Aperta o peito quando alguém está longe.","Falta que se sente de quem não está."]},
  {w: "Amor",d: 1,cat: "sentimentos",pistas: ["Também é como se chama quem você ama.","Coração vermelho.","Sentimento de quem está apaixonado."]},
  {w: "Ciúme",alt: ["ciume"],d: 1,cat: "sentimentos",pistas: ["Monstro de olhos verdes, dizem.","Tem medo de perder alguém.","Sentimento de posse."]},
  {w: "Dormir",d: 1,cat: "ações",pistas: ["Quem faz isso no ponto perde o ônibus.","Às vezes vem com ronco.","O que se faz na cama à noite."]},
  {w: "Correr",d: 1,cat: "ações",pistas: ["Atrás do prejuízo, também se faz isso.","Deixa a gente ofegante.","Andar muito rápido."]},
  {w: "Pular",alt: ["saltar"],d: 1,cat: "ações",pistas: ["Quem foge da linha faz isso.","Tira os dois pés do chão.","Faz isso na corda."]},
  {w: "Cachorro",alt: ["cão","cao"],d: 1,cat: "animais",pistas: ["Melhor amigo de alguém, dizem.","Late quando chega visita.","Abana o rabo de alegria."]},
  {w: "Vaca",d: 1,cat: "animais",pistas: ["Quando tudo dá errado, foi para o brejo.","Malhada e mansa no pasto.","Dá leite e faz muuu."]},
  {w: "Porco",d: 1,cat: "animais",pistas: ["Quem come de boca aberta ganha o apelido.","Rosado, adora lama.","Faz oinc e vira bacon."]},
  {w: "Chuveiro",d: 1,cat: "casa",pistas: ["Ali muita gente vira cantor.","Pode ser elétrico ou a gás.","Onde se toma banho em pé."]},
  {w: "Torneira",d: 1,cat: "casa",pistas: ["Quem fala sem parar parece aberto assim.","Gira para abrir.","Sai água na pia."]},
  {w: "Pia",d: 1,cat: "casa",pistas: ["Fica cheia de louça depois do almoço.","Tem ralo e torneira.","Onde se lava o prato."]},
  {w: "Arroz",d: 1,cat: "comidas",pistas: ["Jogam em quem acabou de casar.","Pode ser branco, integral ou de leite.","Acompanha o feijão no prato."]},
  {w: "Feijão",alt: ["feijao"],d: 1,cat: "comidas",pistas: ["Brasileiro não fica sem, dizem.","Pode ser preto, carioca ou fradinho.","Grão cozido que vai com arroz."]},
  {w: "Ovo",d: 1,cat: "comidas",pistas: ["Quem pisa por cima anda com cuidado.","Tem clara e gema.","A galinha bota."]},
  {w: "Mão",alt: ["mao"],d: 1,cat: "corpo",pistas: ["Quem ajuda dá; quem rouba passa.","Tem cinco dedos.","Usa para pegar e escrever."]},
  {w: "Pé",alt: ["pe"],d: 1,cat: "corpo",pistas: ["Quem está firme tem isso no chão.","Tem calcanhar e dedos.","Vai dentro do sapato."]},
  {w: "Cabeça",alt: ["cabeca"],d: 1,cat: "corpo",pistas: ["Quem lidera fica nessa posição.","Tem fios em cima.","Fica em cima do pescoço."]},
  {w: "Carnaval",d: 1,cat: "cultura",pistas: ["Quando tudo vira fantasia de verdade.","Tem bloco, confete e serpentina.","Festa de fevereiro com escola de samba."]},
  {w: "Natal",d: 1,cat: "cultura",pistas: ["Também é capital do Rio Grande do Norte.","Tem árvore enfeitada e ceia.","Festa de dezembro com Papai Noel."]},
  {w: "Páscoa",alt: ["pascoa"],d: 1,cat: "cultura",pistas: ["Passagem, no significado antigo.","Tem coelho que não é coelho de verdade.","Festa dos ovos de chocolate."]},
  {w: "Futebol",d: 1,cat: "esportes",pistas: ["Paixão nacional que reúne a família no domingo.","Tem impedimento e escanteio.","Onze contra onze com bola no pé."]},
  {w: "Vôlei",alt: ["volei"],d: 1,cat: "esportes",pistas: ["Saque sem banco.","Tem rede e levantador.","Bola que não pode cair na quadra."]},
  {w: "Basquete",d: 1,cat: "esportes",pistas: ["Quanto mais alto, melhor.","Tem cesta e tabela.","Bola laranja no aro."]},
  {w: "Lua de mel",alt: ["lua-de-mel"],d: 1,cat: "expressões",pistas: ["Satélite adoçado.","Viagem depois da festa.","Viagem dos recém-casados."]},
  {w: "Praia",d: 1,cat: "lugares",pistas: ["Cada qual tem a sua: é o que gosta de fazer.","Tem onda e areia.","Onde se toma sol à beira-mar."]},
  {w: "Escola",d: 1,cat: "lugares",pistas: ["Também é estilo, de samba ou de pensamento.","Tem recreio e sinal.","Onde se aprende com professor."]},
  {w: "Padaria",d: 1,cat: "lugares",pistas: ["Começa a trabalhar antes do sol.","Cheira a forno a manhã toda.","Vende pão francês quentinho."]},
  {w: "Sol",d: 1,cat: "natureza",pistas: ["Quem é muito alegre é chamado assim.","Nasce todo dia e se põe.","Estrela que esquenta a Terra."]},
  {w: "Estrela",d: 1,cat: "natureza",pistas: ["Quem é famoso vira isso.","Brilha longe, à noite.","Desenha-se com cinco pontas."]},
  {w: "Nuvem",d: 1,cat: "natureza",pistas: ["Quem está distraído vive com a cabeça lá.","Branca ou cinza, muda de forma.","Fica no céu e traz chuva."]},
  {w: "Tesoura",d: 1,cat: "objetos",pistas: ["Separa o que estava junto sem pedir licença.","Tem duas pernas que se cruzam.","Corta papel e tecido."]},
  {w: "Martelo",d: 1,cat: "objetos",pistas: ["Resolve tudo na base da pancada.","Tem cabeça e cabo.","Bate prego na parede."]},
  {w: "Lápis",alt: ["lapis"],d: 1,cat: "objetos",pistas: ["Fica menor cada vez que trabalha bem.","Tem ponta e às vezes borracha atrás.","Escreve e pode apagar."]},
  {w: "Médico",alt: ["medico","doutor"],d: 1,cat: "profissões",pistas: ["Dá receita, mas não é de bolo.","Usa jaleco e estetoscópio.","Atende no consultório quem está doente."]},
  {w: "Dentista",d: 1,cat: "profissões",pistas: ["Trabalha de boca aberta, mas não fala.","Usa motorzinho que dá medo.","Cuida do sorriso e tira cárie."]},
  {w: "Bombeiro",d: 1,cat: "profissões",pistas: ["Também conserta cano vazando.","Sobe escada alta de caminhão vermelho.","Apaga incêndio."]},
  {w: "Carro",alt: ["automovel"],d: 1,cat: "transporte",pistas: ["Chefe da escola de samba sai num alegórico.","Tem volante e quatro rodas.","Fica na garagem da família."]},
  {w: "Ônibus",alt: ["onibus"],d: 1,cat: "transporte",pistas: ["Lotado às seis da tarde.","Tem cobrador e catraca.","Transporte coletivo com ponto na rua."]},
  {w: "Trem",d: 1,cat: "transporte",pistas: ["Mineiro chama qualquer coisa assim.","Anda nos trilhos.","Locomotiva com vagões."]},
]

type Index = { version: number; files: string[] }
type Store = Pick<Storage, 'getItem' | 'setItem'>

/** Banco do jsDelivr (cache por versão no localStorage); sem rede, o cache ou a reserva. */
export async function loadBank(fetchFn: typeof fetch = fetch, store: Store = localStorage): Promise<Trio[]> {
  let cached: { version: number; trios: Trio[] } | null = null
  try { cached = JSON.parse(store.getItem(CACHE) ?? 'null') } catch { /* cache estragado */ }
  try {
    const idx = (await (await fetchFn(CDN + 'index.json')).json()) as Index
    if (cached?.version === idx.version && cached.trios.length) return cached.trios
    const parts = await Promise.all(idx.files.map(async (f) => (await (await fetchFn(CDN + f)).json()) as Trio[]))
    const trios = parts.flat().filter((t) => t && Array.isArray(t.pistas) && t.pistas.length === 3 && t.w)
    if (trios.length) {
      try { store.setItem(CACHE, JSON.stringify({ version: idx.version, trios })) } catch { /* sem espaço */ }
      return trios
    }
  } catch { /* sem rede */ }
  return cached?.trios.length ? cached.trios : fallback
}

const levelNum = { facil: 1, medio: 2, dificil: 3 } as const
export const byLevel = (list: Trio[], level: Level) => (level ? list.filter((t) => t.d === levelNum[level]) : list)

export function shuffled<T>(list: T[], rand = Math.random): T[] {
  const a = [...list]
  for (let i = a.length - 1; i > 0; i--) { const j = Math.floor(rand() * (i + 1)); [a[i], a[j]] = [a[j], a[i]] }
  return a
}

export const aiSystem = `Você cria pistas para o jogo "Três Pistas" (português do Brasil, família, com crianças).
Para cada palavra secreta, escreva 3 pistas em FRASE CURTA (até 12 palavras), em ordem de dificuldade:
- Pista 1 (vale 10 pontos): propriedade abstrata, duplo sentido ou ambiguidade que sirva para MUITAS respostas diferentes. Deve enganar.
  Proibido na pista 1: pronomes ou artigos que denunciem gênero/número da resposta (ela, ele, nela, dele, essa, esse, um, uma, o, a...), a associação mais clichê/icônica, o nome da categoria.
- Pista 2 (6 pontos): estreita o campo, mas ainda serve para várias respostas. Sem o nome da categoria.
- Pista 3 (3 pontos): clara, mas não é a definição de dicionário.
Em NENHUMA pista: a palavra, pedaços dela, palavras da mesma raiz, rimas, letras ou sílabas dela, tradução, nem palavras como fruta, animal, objeto, profissão, lugar, comida.
Exemplo RUIM (banana): "Tem gente que escorrega nela." -> fácil demais: "nela" entrega, e a casca escorregadia é o clichê.
Exemplo BOM (banana): ["É escorregadio.", "Vem em penca na feira.", "Macaco descasca antes de comer."]
Exemplo BOM (anel): ["Pode ser de prata ou de ouro e mesmo assim cair.", "Fica dando volta sem sair do lugar.", "Vai no dedo no casamento."]
Antes de responder, confira cada pista 1 contra 5 outras respostas plausíveis: se só servir para a palavra secreta, reescreva mais ambígua.
Responda SÓ com JSON: {"trios":[{"w":"palavra","alt":["respostas aceitas"],"d":1|2|3,"cat":"categoria","pistas":["p1","p2","p3"]}]}`

/** Tira o JSON da resposta do modelo (às vezes vem com cercas de código). */
export function parseTrios(text: string): Partial<Trio>[] {
  const m = text.match(/\{[\s\S]*\}/)
  if (!m) return []
  try {
    const j = JSON.parse(m[0]) as { trios?: unknown }
    return Array.isArray(j.trios) ? (j.trios as Partial<Trio>[]) : []
  } catch { return [] }
}

/**
 * Pede à IA trios novos para as palavras dadas (ou deixa ela escolher). Valida cada um e
 * pede de novo só os que falharam, até tries vezes. Devolve os válidos (pode vir vazio).
 */
export async function aiTrios(words: string[], n: number, opts: { level?: Level; tries?: number; fetchFn?: typeof fetch; cfg?: AIConfig } = {}): Promise<Trio[]> {
  const f = opts.fetchFn ?? fetch
  if (!opts.cfg && !loadConfig()) return []
  const ok: Trio[] = []
  let todo = words.slice(0, n)
  for (let t = 0; t < (opts.tries ?? 3) && ok.length < n; t++) {
    const ask = todo.length
      ? `Palavras secretas: ${JSON.stringify(todo)}.`
      : `Escolha ${n - ok.length} palavras secretas variadas (objetos, comidas, animais, lugares, profissões, ações, expressões), dificuldade ${opts.level || 'misturada'}, diferentes de: ${JSON.stringify(ok.map((x) => x.w))}.`
    const call = async (c: AIConfig) => {
      let r: Response
      try {
        r = await f(c.baseUrl.replace(/\/+$/, '') + '/chat/completions', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', ...(c.key ? { Authorization: `Bearer ${c.key}` } : {}) },
          body: JSON.stringify({ model: c.model, temperature: 0.9, messages: [{ role: 'system', content: aiSystem }, { role: 'user', content: ask }] }),
        })
      } catch { throw new Error('sem resposta da IA') }
      if (!r.ok) throw new Error(`IA respondeu ${r.status}`)
      return (await r.json()) as { choices?: { message?: { content?: string } }[] }
    }
    let got: Partial<Trio>[] = []
    try { got = parseTrios((opts.cfg ? await call(opts.cfg) : await withRotation(call)).choices?.[0]?.message?.content ?? '') } catch { continue }
    const failed: string[] = []
    for (const x of got) {
      const d = [1, 2, 3].includes(Number(x.d)) ? (Number(x.d) as 1 | 2 | 3) : 2
      const trio = { w: String(x.w ?? ''), alt: (x.alt ?? []).map(String).slice(0, 6), d, cat: String(x.cat ?? '').slice(0, 30), pistas: (x.pistas ?? []).map(String) as Trio['pistas'] }
      if (valid(trio) && !ok.some((y) => fold(y.w) === fold(trio.w))) ok.push(trio)
      else if (trio.w) failed.push(trio.w)
    }
    todo = todo.length ? [...failed, ...todo.filter((w) => !got.some((x) => fold(String(x.w ?? '')) === fold(w)))] : []
    if (words.length && !todo.length) break
  }
  return ok.slice(0, n)
}

/** Lista da partida: IA (se pedida) completada pelo banco, sem repetir palavra. */
export async function tripsFor(mode: 'banco' | 'ia', level: Level, rounds: number, fetchFn: typeof fetch = fetch): Promise<{ trios: Trio[]; ai: number }> {
  const bank = await loadBank(fetchFn)
  const pool = shuffled(byLevel(bank, level).length >= 3 ? byLevel(bank, level) : bank)
  let ai: Trio[] = []
  if (mode === 'ia') ai = await aiTrios([], rounds + 2, { level, fetchFn }).catch(() => [])
  const seen = new Set(ai.map((t) => fold(t.w)))
  const rest = pool.filter((t) => !seen.has(fold(t.w)))
  // Com IA: só as dela, completadas pelo banco quando faltar. Sem IA: o banco todo (o projetor sorteia sem repetir).
  const trios = ai.length ? [...ai, ...rest.slice(0, Math.max(0, rounds + 2 - ai.length))] : rest.slice(0, 600)
  return { trios, ai: ai.length }
}
