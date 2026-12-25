package games

import (
	"strconv"
)

// Configuracao dos jogos (#104): cada jogo declara aqui as opcoes (com padroes que
// deixam comecar em 1 toque), os modos de jogar sem celular, as regras e exemplos.
// O celular monta o formulario a partir disto; as opcoes "avancadas" ficam fechadas.
//
// As chaves e valores sao os mesmos JSON que cada jogo ja aceitava em New.

// Modos de jogar (podem se misturar na mesma partida).
const (
	ModeOwn    = "own"    // cada um no seu celular
	ModeShared = "shared" // celular revezando: um celular joga por varias pessoas
	ModeManual = "manual" // sem celular: o anfitriao marca quem acertou/pontuou
)

// Setup e a parte descritiva de um Def.
type Setup struct {
	Max      int      `json:"max,omitempty"` // 0 = cabe a sala toda
	Modes    []string `json:"modes,omitempty"`
	Rules    []string `json:"rules,omitempty"`
	Examples []string `json:"examples,omitempty"`
	Options  []Opt    `json:"options,omitempty"`
	// Judge: respostas digitadas; o anfitriao pode aceitar/recusar e dar o "mais perto".
	Judge bool `json:"judge,omitempty"`
}

// Opt e um parametro do jogo.
type Opt struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	// Type: choice (lista) | toggle (sim/nao) | multi (varios da lista) | list (itens livres) | text (texto longo) | line (uma linha)
	Type    string   `json:"type"`
	Default any      `json:"default"`
	Min     int      `json:"min,omitempty"` // list/multi: quantos itens; text: linhas
	Max     int      `json:"max,omitempty"`
	Choices []Choice `json:"choices,omitempty"`
	// Source: lista que o navegador completa (themes | levels | wordcats | quizcats | mestre | qsdecks | continents).
	Source   string `json:"source,omitempty"`
	Advanced bool   `json:"advanced,omitempty"`
	Help     string `json:"help,omitempty"`
	// When: so aparece (e so vale) se outra opcao tiver um destes valores.
	When map[string][]any `json:"when,omitempty"`
	// Unless: some se outra opcao tiver um destes valores.
	Unless map[string][]any `json:"unless,omitempty"`
}

// Choice e uma alternativa de uma Opt.
type Choice struct {
	Value any    `json:"value"`
	Label string `json:"label"`
}

// HasMode diz se o jogo aceita o modo.
func (s Setup) HasMode(m string) bool {
	for _, x := range s.Modes {
		if x == m {
			return true
		}
	}
	return false
}

// Phoneless: aceita jogadores sem celular (revezando ou marcados pelo anfitriao).
func (s Setup) Phoneless() bool { return s.HasMode(ModeShared) || s.HasMode(ModeManual) }

// Defaults sao as opcoes padrao (o que o "Comecar" manda sem mexer em nada).
func (s Setup) Defaults() map[string]any {
	out := map[string]any{}
	for _, o := range s.Options {
		out[o.Key] = o.Default
	}
	return out
}

// ---- atalhos para declarar opcoes ----

func ch(v any, label string) Choice { return Choice{v, label} }

func optChoice(key, label string, def any, cs ...Choice) Opt {
	return Opt{Key: key, Label: label, Type: "choice", Default: def, Choices: cs}
}

func optToggle(key, label string, def bool) Opt {
	return Opt{Key: key, Label: label, Type: "toggle", Default: def}
}

// nums: alternativas numericas com sufixo ("15 s", "3 voltas"); one = rotulo do 1.
func optNums(unit string, vs ...int) []Choice {
	out := make([]Choice, len(vs))
	for i, v := range vs {
		out[i] = ch(v, strconv.Itoa(v)+unit)
	}
	return out
}

func optSecs(vs ...int) []Choice {
	out := make([]Choice, len(vs))
	for i, v := range vs {
		switch {
		case v == 0:
			out[i] = ch(0, "Sem tempo")
		case v >= 120 && v%60 == 0:
			out[i] = ch(v, strconv.Itoa(v/60)+" min")
		default:
			out[i] = ch(v, strconv.Itoa(v)+" s")
		}
	}
	return out
}

func optMany(one, many string, vs ...int) []Choice {
	out := make([]Choice, len(vs))
	for i, v := range vs {
		if v == 1 {
			out[i] = ch(1, "1 "+one)
		} else {
			out[i] = ch(v, strconv.Itoa(v)+" "+many)
		}
	}
	return out
}

func (o Opt) adv() Opt                      { o.Advanced = true; return o }
func (o Opt) src(s string) Opt              { o.Source = s; return o }
func (o Opt) help(h string) Opt             { o.Help = h; return o }
func (o Opt) when(k string, v ...any) Opt   { o.When = map[string][]any{k: v}; return o }
func (o Opt) unless(k string, v ...any) Opt { o.Unless = map[string][]any{k: v}; return o }

func optTheme(def string, extra ...Choice) Opt {
	return optChoice("theme", "Tema", def, extra...).src("themes")
}
func optLevel(def string) Opt { return optChoice("level", "Dificuldade", def).src("levels") }
func optCats(def ...string) Opt {
	return Opt{Key: "cats", Label: "Categorias da internet", Type: "multi", Default: def, Min: 1, Source: "wordcats",
		Help: "Wikidata e IBGE; sem internet, usa o baralho do projetor."}
}

var (
	allModes   = []string{ModeOwn, ModeShared, ModeManual}
	sharedOwn  = []string{ModeOwn, ModeShared}
	manualOwn  = []string{ModeOwn, ModeManual}
	ownOnly    = []string{ModeOwn}
	wordsEmpty = []any{}
)

// setups: a configuracao de cada jogo do catalogo, pelo id.
var setups = map[string]Setup{
	"adedanha": {Modes: manualOwn, Judge: true,
		Rules:    []string{"Sai uma letra; todos preenchem as categorias com palavras que começam com ela.", "Quem terminar aperta STOP e o tempo acaba para todos.", "Na votação, a sala derruba respostas inválidas; resposta repetida vale menos.", "Sem celular? Fale as respostas em voz alta e o anfitrião marca os pontos."},
		Examples: []string{"Letra B: Bruno, Bauru, Baleia, Bolo, Bola, Barbeiro."},
		Options: []Opt{
			{Key: "categories", Label: "Categorias", Type: "list", Default: []any{"Nome", "CEP", "Animal", "Comida", "Objeto", "Profissão"}, Min: 1, Max: 10, Help: "Toque para tirar; as últimas ficam lembradas neste aparelho."},
			optChoice("rounds", "Rodadas", 5, optNums("", 1, 3, 5, 7, 10)...),
			optChoice("seconds", "Tempo por rodada", 90, optSecs(60, 90, 120, 180)...).adv(),
		}},
	"megasenha": {Modes: allModes, Judge: true,
		Rules:    []string{"O dealer vê a palavra secreta e dá dicas de uma palavra só.", "Os outros chutam; quem acertar primeiro pontua (menos dicas, mais pontos).", "Em cada volta, todos são dealer uma vez.", "Celular revezando: cadastre todos e passe o celular para quem for o dealer — é o modo 1x1 tradicional."},
		Examples: []string{"Palavra: PRAIA. Dicas: areia… sol… mar. Chute: praia!"},
		Options: []Opt{
			optTheme("", ch("web", "Da internet (Wikidata/IBGE)"), ch("meu", "Minhas palavras")),
			optLevel("").unless("theme", "meu"),
			optChoice("laps", "Voltas", 2, optMany("volta", "voltas", 1, 2, 3, 4, 5)...),
			optChoice("hints", "Dicas por palavra", 5, optNums(" dicas", 3, 5, 7)...).adv(),
			optChoice("seconds", "Tempo por dica", 45, optSecs(0, 30, 45, 60, 90)...).adv(),
			{Key: "words", Label: "Palavras (uma por linha, pelo menos 5)", Type: "text", Default: "", Max: 1500, When: map[string][]any{"theme": {"meu"}}},
			optCats("animais", "objetos", "profissoes").when("theme", "web"),
		}},
	"naval": {Modes: ownOnly,
		Rules:    []string{"Cada um esconde a frota no próprio celular.", "Duelo: os dois primeiros da sala atiram alternado; os outros assistem.", "Todos contra todos: cada um defende um setor e todos atiram juntos. Último de pé vence."},
		Examples: []string{"Tiro em C4: água! Tiro em D4: fogo!"},
		Options: []Opt{
			optChoice("mode", "Modo", "duelo", ch("duelo", "Duelo 1x1"), ch("todos", "Todos contra todos")),
			optChoice("size", "Tamanho", "medio", ch("rapido", "Rápido (6x6, 3 navios)"), ch("medio", "Médio (8x8, 4 navios)"), ch("classico", "Clássico (10x10, 5 navios)")).when("mode", "duelo"),
			optChoice("seconds", "Tempo por vez", 30, optSecs(15, 30, 45, 60)...).adv(),
		}},
	"royale": {Modes: ownOnly,
		Rules:   []string{"De 3 a 12 num mar só; cada um recebe uma frota escondida.", "Todos atiram ao mesmo tempo e a tempestade fecha o mar pelas bordas.", "O último barco de pé vence."},
		Options: []Opt{optChoice("seconds", "Tempo por rodada", 20, optSecs(10, 20, 30, 45)...).adv()}},
	"fantasma": {Modes: ownOnly,
		Rules:   []string{"De 4 a 12. Cada papel aparece só no seu celular.", "O líder monta a equipe, todos votam e, na casa, os fantasmas podem assombrar em segredo.", "Casa limpa dá ao próximo líder uma lanterna para espiar alguém. Três casas decidem."},
		Options: []Opt{optToggle("medium", "Com Médium (sabe um fantasma; se a equipe vencer, os fantasmas tentam possuí-lo)", true).adv()}},
	"mestre": {Modes: allModes,
		Rules: []string{"A IA configurada no navegador do anfitrião narra; a chave não sai de lá.", "Cada um escolhe ou escreve a ação; a IA dá até 3 pontos às mais criativas.", "Sem IA, o anfitrião narra à mão. Sem celular? Diga a ação e o anfitrião marca."},
		Options: []Opt{
			optChoice("theme", "Aventura", "castelo").src("mestre"),
			optChoice("chapters", "Capítulos", 4, optNums("", 2, 3, 4, 5, 6)...),
			optChoice("seconds", "Tempo para agir", 60, optSecs(30, 60, 90, 120)...).adv(),
		}},
	"velha": {Max: 0, Modes: sharedOwn,
		Rules: []string{"Os dois primeiros da sala jogam; os outros assistem.", "Quem começa alterna a cada partida.", "Difícil: 9 tabuleiros num só; a casa jogada decide onde o outro joga."},
		Options: []Opt{
			optChoice("mode", "Dificuldade", "facil", ch("facil", "Fácil (3x3)"), ch("dificil", "Difícil (9 tabuleiros)")),
			optChoice("rounds", "Partidas", 1, ch(1, "1 partida"), ch(3, "Melhor de 3"), ch(5, "Melhor de 5")),
		}},
	"quemsou": {Modes: allModes,
		Rules:    []string{"Na sua vez, fique de costas para o telão e faça perguntas de sim ou não.", "Acertou ou passou, vem o próximo até o tempo acabar.", "Sem celular? O anfitrião marca os acertos."},
		Examples: []string{"“Sou um animal?” Sim. “Tenho listras?” Sim. “Sou a zebra?” Acertou!"},
		Options: []Opt{
			optChoice("deck", "Categoria", "").src("qsdecks"),
			optLevel(""),
			optChoice("seconds", "Tempo por vez", 60, optSecs(30, 60, 90, 120)...).adv(),
			optChoice("laps", "Voltas", 1, optMany("volta", "voltas", 1, 2, 3)...).adv(),
		}},
	"bomba": {Modes: allModes, Judge: true,
		Rules:    []string{"Na sua vez, digite uma palavra com a sílaba do telão e passe a bomba.", "Palavra repetida não vale. O anfitrião pode anular palavra inventada.", "Estourou na sua mão, perde uma vida."},
		Examples: []string{"Sílaba CA: casa, cavalo, maca."},
		Options: []Opt{
			optChoice("seconds", "Pavio", 10, ch(6, "6 s (rápido)"), ch(10, "10 s"), ch(15, "15 s"), ch(20, "20 s (calmo)")),
			optChoice("lives", "Vidas", 2, optMany("vida", "vidas", 1, 2, 3)...).adv(),
		}},
	"quiz": {Modes: manualOwn, Judge: true,
		Rules:    []string{"O telão mostra um enigma de emojis.", "Todos digitam ao mesmo tempo: quem acerta mais rápido leva mais pontos.", "Sem celular? Grite a resposta e o anfitrião marca."},
		Examples: []string{"🦁👑 → O Rei Leão"},
		Options: []Opt{
			optChoice("questions", "Perguntas", 10, optNums("", 5, 10, 15, 20)...),
			optChoice("seconds", "Tempo", 25, optSecs(15, 25, 40)...).adv(),
		}},
	"bandeiras": {Modes: manualOwn, Judge: true,
		Rules: []string{"O telão mostra uma bandeira (ou pede a capital).", "Todos respondem pelo celular; quem acerta mais rápido leva mais pontos."},
		Options: []Opt{
			optChoice("kind", "Pergunta", "bandeira", ch("bandeira", "De que país é a bandeira?"), ch("capital", "Qual é a capital?")),
			optChoice("level", "Dificuldade", 2, ch(1, "Fácil (países famosos)"), ch(2, "Médio"), ch(3, "Difícil (todos)")),
			optChoice("questions", "Perguntas", 10, optNums("", 5, 10, 15, 20, 30)...),
			optChoice("mode", "Resposta", "escolha", ch("escolha", "Múltipla escolha (4 opções)"), ch("digitar", "Digitar")).adv(),
			optChoice("seconds", "Tempo", 20, optSecs(10, 20, 30)...).adv(),
			Opt{Key: "continents", Label: "Continentes (nenhum = todos)", Type: "multi", Default: wordsEmpty, Source: "continents"}.adv(),
		}},
	"escada": {Modes: allModes,
		Rules: []string{"12 degraus, do fácil ao cabeludo, com 4 opções por pergunta.", "Errou, caiu: fica com o último patamar seguro.", "Ajudas: pular, eliminar 2 e consultar a sala.", "No modo “um de cada vez”, dá para revezar um celular só."},
		Options: []Opt{
			optChoice("mode", "Modo", "todos", ch("todos", "Todos respondem juntos"), ch("vez", "Um de cada vez na cadeira")),
			optChoice("seconds", "Tempo por pergunta", 30, optSecs(20, 30, 45, 60)...).adv(),
			Opt{Key: "categories", Label: "Categorias (nenhuma = todas)", Type: "multi", Default: wordsEmpty, Source: "quizcats"}.adv(),
		}},
	"memes": {Modes: ownOnly,
		Rules: []string{"Todo mundo legenda o mesmo meme no celular.", "As legendas aparecem no telão sem o nome; vote na melhor.", "A mais votada ganha o ponto."},
		Options: []Opt{
			optChoice("rounds", "Rodadas", 5, optMany("rodada", "rodadas", 1, 3, 5, 8)...),
			optChoice("seconds", "Tempo para escrever", 60, optSecs(30, 60, 90, 120)...).adv(),
		}},
	"oito": {Modes: sharedOwn,
		Rules:   []string{"Jogue uma carta do mesmo naipe ou do mesmo valor da mesa.", "O 8 vale sempre e você escolhe o naipe. Sem jogada, compre uma.", "Quem esvaziar a mão primeiro ganha os pontos das cartas dos outros.", "Celular revezando: a mão só aparece depois de tocar em “sou eu”."},
		Options: []Opt{optChoice("rounds", "Rodadas", 1, optMany("rodada", "rodadas", 1, 2, 3, 5)...)}},
	"detetive": {Modes: ownOnly,
		Rules:   []string{"De 4 a 12. Cada papel aparece só no seu celular.", "De noite o assassino escolhe a vítima e o detetive investiga alguém.", "De dia, todos discutem e votam quem expulsar. Com 8 ou mais, são 2 assassinos."},
		Options: []Opt{optChoice("seconds", "Tempo de discussão de dia", 120, ch(60, "1 min"), ch(120, "2 min"), ch(180, "3 min"), ch(300, "5 min")).adv()}},
	"fuga": {Modes: sharedOwn,
		Rules: []string{"Um ladrão (dois com 5 ou mais) anda 1 casa por turno em segredo e só aparece de tempos em tempos.", "A polícia anda até 2 casas às claras e prende pisando na casa dele.", "Se o ladrão escapar até o último turno, vence."},
		Options: []Opt{
			optChoice("turns", "Turnos", 15, optNums("", 10, 15, 20)...),
			optChoice("reveal", "Ladrão aparece a cada", 3, optNums(" turnos", 2, 3, 4)...).adv(),
		}},
	"infiltrado": {Modes: sharedOwn,
		Rules: []string{"Todos recebem a palavra secreta, menos o infiltrado.", "Cada um dá uma dica; depois a sala vota em quem está blefando.", "Cada rodada sorteia um infiltrado novo. Celular revezando: a palavra só aparece depois de tocar em “sou eu”."},
		Options: []Opt{
			optTheme(""), optLevel("facil"),
			optChoice("rounds", "Rodadas", 3, optMany("rodada", "rodadas", 1, 2, 3, 4, 5, 6)...),
			optChoice("seconds", "Tempo por dica", 40, optSecs(20, 40, 60, 90)...).adv(),
		}},
	"duplas": {Modes: allModes, Judge: true,
		Rules: []string{"As duplas são sorteadas; com número ímpar, uma vira trio.", "Um dá dicas de uma palavra, o parceiro chuta. Menos dicas, mais pontos.", "Celular revezando: um celular por dupla, alternando."},
		Options: []Opt{
			optTheme(""), optLevel(""),
			optChoice("laps", "Voltas", 2, optMany("volta", "voltas", 1, 2, 3, 4, 5)...),
			optChoice("hints", "Dicas por palavra", 5, optNums(" dicas", 3, 5, 7)...).adv(),
			optChoice("seconds", "Tempo por dica e chute", 40, optSecs(0, 20, 40, 60)...).adv(),
		}},
	"rabisco": {Modes: manualOwn, Judge: true,
		Rules: []string{"Na sua vez, desenhe a palavra no celular: o rabisco aparece ao vivo no telão.", "Os outros chutam digitando; quanto mais cedo, mais pontos.", "Quem desenha ganha 1 ponto por acerto. Sem celular? Grite o chute e o anfitrião marca."},
		Options: []Opt{
			optChoice("laps", "Voltas", 1, optMany("volta", "voltas", 1, 2, 3)...),
			optChoice("level", "Palavras", "facil").src("levels"),
			optChoice("seconds", "Tempo para desenhar", 80, optSecs(60, 80, 100, 120)...).adv(),
		}},
	"cadeia": {Modes: ownOnly,
		Rules: []string{"Cada um escreve uma frase; o vizinho desenha, o próximo descreve o desenho, e assim por diante.", "No fim, o telão revela cada corrente.", "Cada um dá uma estrela ao melhor momento (1 ponto para o autor)."},
		Options: []Opt{
			optChoice("write", "Tempo para escrever", 45, optSecs(30, 45, 60, 90)...).adv(),
			optChoice("draw", "Tempo para desenhar", 90, optSecs(60, 90, 120, 180)...).adv(),
		}},
	"mimica": {Modes: allModes,
		Rules: []string{"Só quem faz a mímica vê a palavra, no próprio celular.", "Nada de falar nem apontar! Acertou, pontua.", "Celular revezando: passe o celular para quem vai fazer a mímica."},
		Options: []Opt{
			optChoice("mode", "Modo", "solo", ch("solo", "Cada um por si"), ch("times", "Dois times")),
			optTheme("").when("web", false), optLevel(""),
			optChoice("seconds", "Tempo por vez", 60, optSecs(45, 60, 90)...).adv(),
			optChoice("laps", "Voltas", 1, optMany("volta", "voltas", 1, 2, 3, 4)...).adv(),
			optChoice("skips", "Pulos por vez", 2, ch(0, "Sem pulo"), ch(1, "1"), ch(2, "2"), ch(3, "3"), ch(5, "5")).adv(),
			optToggle("rapid", "Relâmpago: acertou, já vem a próxima até o tempo acabar", true).adv(),
			optToggle("web", "Palavras da internet", false).adv(),
			optCats("animais", "objetos", "profissoes").adv().when("web", true),
		}},
	"grade": {Modes: sharedOwn,
		Rules: []string{"Dois times, 25 palavras e um mestre por time que sabe tudo.", "O mestre dá pistas de uma palavra; o time vota nas casas.", "Cuidado com a maldita 💀. Os times e os mestres são sorteados."},
		Options: []Opt{
			optTheme("").when("web", false), optLevel("facil"),
			optChoice("clue", "Tempo do mestre", 0, optSecs(0, 60, 120)...).adv(),
			optChoice("vote", "Tempo de votação", 60, optSecs(0, 30, 60, 90)...).adv(),
			optToggle("aiMaster", "A IA pode ser mestre", false).adv(),
			optToggle("web", "Palavras da internet", false).adv(),
			optCats("animais", "objetos", "comidas").adv().when("web", true),
		}},
	"forca": {Modes: allModes,
		Rules: []string{"Cooperativo: todos votam uma letra; a mais votada é jogada. Sete erros e o fantasma escapa!", "Competitivo: letra certa vale 1 ponto por casa e você joga de novo; errou, passa a vez.", "Sem celular? Diga a letra e quem segura o celular joga por você."},
		Options: []Opt{
			optChoice("mode", "Modo", "coop", ch("coop", "Cooperativo"), ch("comp", "Competitivo")),
			optChoice("theme", "Tema", "", ch("", "Todos"), ch("animais", "Animais"), ch("comida", "Comida e bebida"), ch("casa", "Casa"), ch("lugares", "Lugares"), ch("profissoes", "Profissões"),
				ch("coisas", "Coisas"), ch("natureza", "Natureza e corpo"), ch("festa", "Festa e sentimentos"), ch("web", "Da internet (escolher categorias)"), ch("meu", "Minhas palavras")),
			optLevel("").unless("theme", "meu"),
			optChoice("rounds", "Palavras", 5, optNums(" palavras", 3, 5, 8, 10)...),
			optChoice("seconds", "Tempo por vez/votação", 25, optSecs(0, 15, 25, 40, 60)...).adv(),
			{Key: "words", Label: "Palavras (uma por linha, só letras)", Type: "text", Default: "", Max: 1500, When: map[string][]any{"theme": {"meu"}}},
			optCats("animais", "objetos", "frutas").when("theme", "web"),
		}},
	"bingo": {Modes: sharedOwn,
		Rules: []string{"Cada celular recebe uma cartela diferente; o globo gira no telão.", "Fechou a linha (ou a cartela)? Grite BINGO!", "BINGO falso deixa a pessoa 3 bolas de castigo e tira 2 pontos."},
		Options: []Opt{
			optChoice("mode", "Vale", "linha", ch("linha", "Linha, coluna ou diagonal"), ch("cheia", "Cartela cheia")),
			optChoice("theme", "Bolas", "", ch("", "Números (1 a 75)"), ch("emoji", "Emoji"), ch("web", "Palavras da internet"), ch("meu", "Minha lista")),
			optChoice("seconds", "Sorteio", 8, ch(0, "Manual (anfitrião)"), ch(5, "A cada 5 s"), ch(8, "A cada 8 s"), ch(12, "A cada 12 s"), ch(20, "A cada 20 s")).adv(),
			optChoice("mark", "Marcar", "auto", ch("auto", "Automático"), ch("manual", "Na mão (mais emoção)")).adv(),
			{Key: "words", Label: "Itens (um por linha, pelo menos 30)", Type: "text", Default: "", Max: 3000, When: map[string][]any{"theme": {"meu"}}},
			optCats("animais", "frutas").when("theme", "web"),
		}},
	// Formulário próprio no celular (buscam conteúdo no navegador): só modos e regras.
	"pistas": {Modes: manualOwn, Judge: true,
		Rules: []string{"Times contra times: três pistas em frase, da mais enganosa à mais clara.", "Quem acerta cedo leva mais pontos.", "Sem celular? Grite o chute e o anfitrião marca."}},
	"mentira": {Modes: ownOnly,
		Rules: []string{"Cada um inventa, em segredo, uma definição falsa e convincente.", "Depois, todos tentam achar a verdadeira entre as mentiras.", "Enganou alguém, ganha ponto; achou a verdadeira, também."}},
	"sequencia": {Modes: allModes,
		Rules: []string{"Os botões do telão acendem numa sequência que cresce e acelera a cada rodada.", "Repita no celular. Todos juntos: errou, está fora; o último de pé ganha.", "Um de cada vez: dá para revezar um celular só."},
		Options: []Opt{
			optChoice("mode", "Modo", "all", ch("all", "Todos juntos"), ch("turn", "Um de cada vez")),
			optChoice("start", "Começa com", 3, ch(1, "1 cor"), ch(3, "3 cores"), ch(5, "5 cores")).adv(),
			optChoice("lives", "Vidas", 2, optMany("vida", "vidas", 1, 2, 3)...).adv().when("mode", "turn"),
		}},
	"letra": {Modes: sharedOwn, Judge: true,
		Rules: []string{"Na sua vez, ponha uma letra no fim.", "Quem fechar uma palavra de 4 letras ou mais, ou travar, perde uma vida.", "Acha que o anterior está blefando? Desafie: ele tem de mostrar a palavra."},
		Options: []Opt{
			optChoice("lives", "Vidas", 2, optMany("vida", "vidas", 1, 2, 3)...),
			optChoice("seconds", "Tempo por vez", 20, optSecs(12, 20, 30, 45)...).adv(),
		}},
	"domino": {Modes: sharedOwn, Judge: true,
		Rules: []string{"Cada palavra começa com a última sílaba da anterior: casa → sapato → tomate.", "Travou, repetiu ou o anfitrião disse “não vale”, sai.", "Palavra fora da lista aparece com “?” para a sala julgar."},
		Options: []Opt{
			optChoice("seconds", "Tempo por vez", 15, ch(8, "8 s (rápido)"), ch(15, "15 s"), ch(25, "25 s"), ch(40, "40 s (calmo)")),
			{Key: "start", Label: "Primeira palavra (vazio = sorteada)", Type: "line", Default: "", Max: 24, Advanced: true},
		}},
	"descarta": {Modes: sharedOwn,
		Rules: []string{"Jogue uma carta do mesmo naipe (Sol, Onda, Folha, Raio) ou do mesmo símbolo da mesa.", "Pula: o próximo perde a vez. Inverte: o sentido muda. +2: o próximo compra 2 e perde a vez.", "Coringa vale sempre e troca o naipe; o Coringa +4 ainda faz o próximo comprar 4.", "Sem jogada, compre; se a comprada servir, pode jogar, senão passe.", "Ficou com 1 carta? Toque em “Última!”. Quem for pego em 5 s sem avisar compra 2.", "Quem descartar tudo leva os pontos das mãos dos outros: números valem o número, ações 20, coringas 50.", "Celular revezando: a mão só aparece depois de tocar em “sou eu”."},
		Examples: []string{"Mesa: 7 de Onda. Vale qualquer Onda, qualquer 7 ou um Coringa."},
		Options: []Opt{
			optChoice("target", "Partida", 0, ch(0, "Uma rodada"), ch(200, "Até 200 pontos"), ch(500, "Até 500 pontos")),
			optChoice("hand", "Cartas na mão", 7, optNums(" cartas", 5, 7, 10)...).adv(),
			optToggle("stack", "Empilhar: +2 sobre +2 (e +4 sobre +4) passa a conta adiante", false).adv(),
			optToggle("untilOk", "Comprar até sair uma carta que sirva", false).adv(),
		}},
	"costas": {Modes: allModes,
		Rules: []string{"Quem adivinha fica de costas para o telão.", "A sala vê a palavra e só pode fazer sons e gestos: nada de falar a palavra!", "Quem está de frente marca o acerto. Dá para jogar com um celular só."},
		Options: []Opt{
			optChoice("mode", "Modo", "solo", ch("solo", "Cada um por si"), ch("times", "Dois times")),
			optTheme(""), optLevel(""),
			optChoice("seconds", "Tempo por vez", 60, optSecs(45, 60, 90)...).adv(),
			optChoice("laps", "Voltas", 1, optMany("volta", "voltas", 1, 2, 3, 4)...).adv(),
			optChoice("skips", "Pulos por vez", 3, ch(0, "Sem pulo"), ch(1, "1"), ch(3, "3"), ch(5, "5"), ch(9, "9")).adv(),
		}},
	"proibida": {Modes: manualOwn,
		Rules: []string{"Um explica a palavra em voz alta; só não pode dizer a palavra.", "Quem arma vê a palavra e escreve, em segredo, o que acha que vai ser dito.", "Caiu numa armadilha? Quem armou toca nela e ganha 1 ponto.", "Acertaram a palavra: 2 pontos para quem adivinhou e 2 para quem explicou (1 se caiu em armadilha).", "O tempo acabou sem acerto: 1 ponto para cada um que armou.", "Os papéis rodam. Quem está sem celular só adivinha."},
		Examples: []string{"Palavra: PRAIA. Armadilhas: areia, mar. Quem explica diz “lugar com muita areia” e cai na primeira."},
		Options: []Opt{
			optTheme(""), optLevel(""),
			optChoice("traps", "Armadilhas por pessoa", 2, ch(1, "1"), ch(2, "2"), ch(3, "3")),
			optChoice("seconds", "Tempo para explicar", 60, optSecs(45, 60, 90)...).adv(),
			optChoice("arm", "Tempo para armar", 45, optSecs(30, 45, 60)...).adv(),
			optChoice("laps", "Voltas", 1, optMany("volta", "voltas", 1, 2, 3, 4)...).adv(),
		}},
	"termometro": {Modes: sharedOwn,
		Rules: []string{"Uma régua entre dois extremos e um ponto secreto que só quem dá a dica vê.", "A dica ajuda a sala a marcar onde fica o ponto; quem chega mais perto pontua.", "Modo equipe: um marcador só, bom com um celular revezando."}},
	"batata": {Modes: sharedOwn, Judge: true,
		Rules: []string{"O telão sorteia categoria e letra (“Fruta com M”).", "Quem está com a batata responde para passar adiante; ninguém sabe quando ela estoura.", "Resposta fora da lista passa com “?” e o anfitrião pode anular."}},
	"stopimg": {Modes: manualOwn, Judge: true,
		Rules: []string{"Uma foto e algumas letras: escreva o que você vê começando com cada letra.", "Resposta repetida vale menos; o anfitrião pode aceitar ou recusar na hora."}},
	"memoria": {Modes: allModes,
		Rules: []string{"Cartas viradas no telão: na sua vez, vire duas.", "Achou o par, pontua e joga de novo; errou, passa a vez.", "Em equipe, todos contra o relógio. Celular revezando: passe o celular a cada vez."}},
	"quebracabeca": {Modes: manualOwn, Judge: true,
		Rules: []string{"Uma imagem escondida atrás de peças que somem aos poucos.", "Adivinhe antes de todo mundo: quanto menos peças abertas, mais pontos.", "Ninguém acertou em cheio? O anfitrião escolhe quem chegou mais perto."}},
	"quemfamilia": {Modes: manualOwn,
		Rules: []string{"Sai uma pergunta bem-humorada sobre a família.", "Todo mundo vota em alguém da sala e o telão revela quem levou.", "Quem está sem celular pode ser votado e o anfitrião marca os pontos."}},
}

// withSetup junta a configuracao (setups) a cada jogo do catalogo. Jogo sem
// configuracao continua funcionando: cada um no seu celular, opcoes pelo celular.
func withSetup(defs []Def) []Def {
	for i := range defs {
		if s, ok := setups[defs[i].ID]; ok && len(defs[i].Modes) == 0 {
			defs[i].Setup = s
		}
		if len(defs[i].Modes) == 0 {
			defs[i].Modes = ownOnly
		}
	}
	return defs
}
