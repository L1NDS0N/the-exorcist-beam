package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Quiz Relampago (issue #17): o telao mostra um enigma de emojis e todos respondem
// pelo celular ao mesmo tempo. Quanto mais rapido, mais pontos. A resposta aceita
// variacoes (sem acento, maiusculas, apelidos). A resposta so aparece no fim da rodada.

const (
	qzReady  = 3 * time.Second
	qzReveal = 5 * time.Second
)

// qzBank: "emojis|tema|resposta;variacao;variacao".
var qzBank = strings.Split(""+
	"🦁👑|Filme|rei leao;o rei leao\n"+
	"🕷️🧑|Herói|homem aranha;homem-aranha;spiderman;spider man\n"+
	"❄️👸|Filme|frozen\n"+
	"🧜‍♀️🐚|Filme|a pequena sereia;pequena sereia;ariel\n"+
	"🐠🔍|Filme|procurando nemo;nemo\n"+
	"🚗⚡|Filme|carros;relampago mcqueen;mcqueen\n"+
	"🧸🤠🚀|Filme|toy story\n"+
	"🦇🧑|Herói|batman\n"+
	"🟢👹🏰|Filme|shrek\n"+
	"🍫🏭|Filme|a fantastica fabrica de chocolate;fantastica fabrica de chocolate;fabrica de chocolate\n"+
	"🧙‍♂️💍|Filme|senhor dos aneis;o senhor dos aneis\n"+
	"⚡🧙‍♂️👓|Filme|harry potter\n"+
	"🚢🧊💔|Filme|titanic\n"+
	"🦖🏝️|Filme|jurassic park;parque dos dinossauros\n"+
	"👻🚫|Filme|caca fantasmas;os caca fantasmas;ghostbusters\n"+
	"🐭🏰|Personagem|mickey;mickey mouse\n"+
	"🧽🍍|Desenho|bob esponja\n"+
	"🐷👧🏻|Desenho|peppa;peppa pig\n"+
	"⚽👑|Famoso|pele;rei pele\n"+
	"🏎️🇧🇷🏆|Famoso|ayrton senna;senna\n"+
	"🌽🔥|Comida|pipoca\n"+
	"🧀🍞|Comida|pao de queijo\n"+
	"🫘🍚|Comida|arroz e feijao;feijao com arroz;arroz com feijao\n"+
	"🍫🟫⚪|Comida|brigadeiro\n"+
	"🥥💧|Bebida|agua de coco\n"+
	"🍊🥤|Bebida|suco de laranja\n"+
	"🌧️🏹|Natureza|arco iris;arco-iris\n"+
	"🌙🍯|Expressão|lua de mel\n"+
	"🐔🥚|Expressão|ovo ou galinha;o ovo ou a galinha\n"+
	"🏠🐶|Lugar|casinha de cachorro;casinha;canil\n"+
	"⭐🌊|Animal|estrela do mar\n"+
	"🐴🦓|Animal|zebra\n"+
	"🌻☀️|Planta|girassol\n"+
	"🎅🎄|Data|natal\n"+
	"🐰🥚🍫|Data|pascoa\n"+
	"🎃👻|Data|halloween;dia das bruxas\n"+
	"🎆🥂|Data|ano novo;reveillon\n"+
	"🔥🎉🌽|Festa|festa junina;sao joao\n"+
	"🎭🥁🎉|Festa|carnaval\n"+
	"⚽🏆🌍|Evento|copa do mundo;copa\n"+
	"🗽🍎|Lugar|nova york;nova iorque;new york\n"+
	"🗼🥐|Lugar|paris\n"+
	"🏖️🌊🎶|Música|garota de ipanema\n"+
	"☕🥛|Bebida|cafe com leite;pingado\n"+
	"🦷🧚|Personagem|fada do dente\n"+
	"👨‍🚀🌕|Profissão|astronauta\n"+
	"🚒🔥👨|Profissão|bombeiro\n"+
	"💤👸🍎|Filme|branca de neve\n"+
	"👠🕛🎃|Filme|cinderela\n"+
	"🐉🔥🛡️|Coisa|dragao", "\n")

type qzItem struct {
	Emoji, Theme string
	Answers      []string
}

func qzParse(s string) qzItem {
	f := strings.SplitN(s, "|", 3)
	var ans []string
	for a := range strings.SplitSeq(f[2], ";") {
		ans = append(ans, strings.ReplaceAll(fold(a), " ", ""))
	}
	return qzItem{f[0], f[1], ans}
}

type qzOptions struct {
	Questions int `json:"questions"`
	Seconds   int `json:"seconds"`
	// Cards: sorteio do repertorio estatico feito pelo navegador do anfitriao (#90).
	Cards []webCard `json:"cards,omitempty"`
}

type qzHit struct {
	Who    string `json:"who"`
	Points int    `json:"points"`
}

type quiz struct {
	opt   qzOptions
	pool  []card // Word = linha do banco
	phase string // ready | ask | reveal
	n     int
	item  qzItem
	label string // a resposta "bonita" (primeira)
	hits  []qzHit
	tries map[string]int
	start time.Time
}

func quizDef() Def {
	return Def{ID: "quiz", Name: "Quiz Relâmpago", Min: 2,
		About: "Adivinhe o enigma de emojis do telão. Quem responde primeiro leva mais pontos.",
		New: func(raw json.RawMessage) (Game, error) {
			o := qzOptions{Questions: 10, Seconds: 25}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Questions, o.Seconds = min(max(o.Questions, 3), 30), min(max(o.Seconds, 10), 60)
			g := &quiz{opt: o}
			if g.pool = qzWebPool(o.Cards); len(g.pool) < 5 {
				g.pool = nil // sem rede: enigmas embutidos
				for _, l := range qzBank {
					g.pool = append(g.pool, qzCard(l))
				}
			}
			return g, nil
		}}
}

func (g *quiz) Start(r *Room) { g.next(r) }

func (g *quiz) next(r *Room) {
	if g.n >= g.opt.Questions {
		r.Finish()
		return
	}
	g.n++
	c := r.Draw(g.pool)
	g.item = qzParse(c.Word)
	g.label = strings.SplitN(strings.SplitN(c.Word, "|", 3)[2], ";", 2)[0]
	g.phase, g.hits, g.tries = "ready", nil, map[string]int{}
	r.Timer(qzReady)
}

func (g *quiz) Timeout(r *Room) {
	switch g.phase {
	case "ready":
		g.phase, g.start = "ask", r.m.now()
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	case "ask":
		g.phase = "reveal"
		r.Timer(qzReveal)
	default:
		g.next(r)
	}
}

func (g *quiz) answered(id string) bool {
	for _, h := range g.hits {
		if h.Who == id {
			return true
		}
	}
	return false
}

func (g *quiz) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if kind != "guess" || g.phase != "ask" {
		return nil
	}
	if g.answered(p.ID) {
		return errors.New("você já acertou esta!")
	}
	var s string
	_ = json.Unmarshal(data, &s)
	w := strings.ReplaceAll(fold(s), " ", "")
	if w == "" {
		return nil
	}
	g.tries[p.ID]++
	ok := false
	for _, a := range g.item.Answers {
		if w == a {
			ok = true
		}
	}
	if !ok {
		return errors.New("não é isso… tente de novo")
	}
	// rapidez: ate 10 pontos pelo tempo restante, mais 3 para quem acertou primeiro
	total := time.Duration(g.opt.Seconds) * time.Second
	left := max(total-r.m.now().Sub(g.start), 0)
	pts := 2 + int(8*left/total)
	if len(g.hits) == 0 {
		pts += 3
	}
	p.Score += pts
	g.hits = append(g.hits, qzHit{p.ID, pts})
	if len(g.hits) == len(r.Players()) { // todos acertaram: revela ja
		g.phase = "reveal"
		r.Timer(qzReveal)
	}
	return nil
}

func (g *quiz) Left(r *Room, _ *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
	}
}

type qzView struct {
	Phase  string  `json:"phase"`
	N      int     `json:"n"`
	Total  int     `json:"total"`
	Emoji  string  `json:"emoji,omitempty"`
	Theme  string  `json:"theme,omitempty"`
	Answer string  `json:"answer,omitempty"` // so na revelacao
	Hits   []qzHit `json:"hits"`
	Mine   bool    `json:"mine"` // este celular ja acertou
}

func (g *quiz) View(_ *Room, p *Player) any {
	v := qzView{Phase: g.phase, N: g.n, Total: g.opt.Questions, Theme: g.item.Theme, Hits: g.hits}
	if v.Hits == nil {
		v.Hits = []qzHit{}
	}
	if g.phase != "ready" {
		v.Emoji = g.item.Emoji
	}
	if g.phase == "reveal" {
		v.Answer = g.label
	}
	if p != nil {
		v.Mine = g.answered(p.ID)
	}
	return v
}

// qzCard: linha do banco como carta; as respostas viram variantes (nao repete
// enigma de mesma resposta).
func qzCard(line string) card {
	f := strings.SplitN(line, "|", 3)
	return card{Word: line, Theme: "quiz", Alt: strings.Split(f[2], ";")}
}

// qzWebPool monta linhas do banco a partir dos enigmas que o navegador mandou.
func qzWebPool(in []webCard) []card {
	var out []card
	seen := map[string]bool{}
	for _, c := range in[:min(len(in), maxWebCards)] {
		e, t := tidy(c.Emoji, 40), tidy(c.Hint, 30)
		ans := []string{tidy(c.Word, 60)}
		for _, a := range c.Alt[:min(len(c.Alt), 8)] {
			ans = append(ans, tidy(a, 60))
		}
		ans = slices.DeleteFunc(ans, func(a string) bool { return fold(a) == "" || strings.ContainsAny(a, "|;") })
		if e == "" || t == "" || len(ans) == 0 || strings.ContainsAny(e+t, "|;") {
			continue
		}
		x := qzCard(e + "|" + t + "|" + strings.Join(ans, ";"))
		if slices.ContainsFunc(x.Alt, func(a string) bool { return seen[fold(a)] }) {
			continue
		}
		for _, a := range x.Alt {
			seen[fold(a)] = true
		}
		out = append(out, x)
	}
	return out
}
