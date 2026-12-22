package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Forca Assombrada: a palavra aparece em tracinhos no telao e cada letra errada
// deixa o fantasma mais perto de sair da casa. Cooperativo (todos votam a letra,
// a maioria vence; a familia contra o fantasma) ou competitivo (cada um na sua vez:
// acertou, pontua e joga de novo; errou, passa a vez).

const (
	fcLives  = 7               // erros ate o fantasma escapar (um quadro do desenho por erro)
	fcReveal = 6 * time.Second // palavra no telao entre rodadas
	fcSolve  = 5               // bonus por adivinhar a palavra inteira
)

type fcOptions struct {
	Mode    string   `json:"mode"`    // coop | comp
	Theme   string   `json:"theme"`   // "" = todos; "meu" = Words
	Level   string   `json:"level"`   // "" = misto
	Rounds  int      `json:"rounds"`  // palavras na partida
	Seconds int      `json:"seconds"` // por vez/votacao
	Words   string   `json:"words"`
	Cards   []webCard `json:"cards,omitempty"` // do navegador de quem cria; nunca voltam aos celulares
}

type forca struct {
	opt    fcOptions
	pool   []card
	phase  string // play | reveal
	round  int
	card   card
	used   []string // letras ja tentadas (sem acento, minusculas)
	wrong  []string
	misses int
	order  []string // rodizio do competitivo
	turn   string
	votes  map[string]string // cooperativo: jogador -> letra
	solver string
	won    bool
	gained map[string]int
	event  string
}

func forcaDef() Def {
	return Def{ID: "forca", Name: "Forca Assombrada", Min: 1,
		About: "Descubra a palavra letra por letra antes que o fantasma escape. Em equipe ou cada um por si.",
		New: func(raw json.RawMessage) (Game, error) {
			o := fcOptions{Mode: "coop", Rounds: 5, Seconds: 25}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if o.Mode != "comp" {
				o.Mode = "coop"
			}
			o.Rounds = min(max(o.Rounds, 1), 15)
			if o.Seconds != 0 {
				o.Seconds = min(max(o.Seconds, 10), 120)
			}
			g := &forca{opt: o}
			var src []card
			switch {
			case o.Theme == "meu":
				for w := range strings.FieldsFuncSeq(o.Words, func(r rune) bool { return r == '\n' || r == ',' || r == ';' }) {
					src = append(src, card{Word: tidy(w, 30)})
				}
			case len(o.Cards) > 0:
				src = webPool(o.Cards, maxWebCards)
			}
			for _, c := range src {
				if fcGood(c.Word) && !slices.ContainsFunc(g.pool, func(x card) bool { return sameWord(x.Word, c.Word) }) {
					g.pool = append(g.pool, c)
				}
			}
			if o.Theme == "meu" && len(g.pool) < 3 {
				return nil, errors.New("escreva pelo menos 3 palavras (só letras, 3 ou mais)")
			}
			if len(g.pool) < 5 && o.Theme != "meu" {
				g.pool = slices.DeleteFunc(cards(o.Theme, o.Level), func(c card) bool { return !fcGood(c.Word) })
			}
			if len(g.pool) == 0 {
				return nil, errors.New("tema desconhecido")
			}
			return g, nil
		}}
}

// fcGood: so letras (com espaco ou hifen entre elas), pelo menos 3.
func fcGood(w string) bool {
	n := 0
	for _, r := range w {
		switch {
		case unicode.IsLetter(r):
			n++
		case r != ' ' && r != '-':
			return false
		}
	}
	return n >= 3
}

// fcLetter: a letra sem acento ("Ã" -> "a"); "" se nao for uma letra so.
func fcLetter(s string) string {
	f := fold(s)
	if len([]rune(f)) != 1 || !unicode.IsLetter([]rune(f)[0]) {
		return ""
	}
	return f
}

func (g *forca) Start(r *Room) {
	for _, p := range r.Players() {
		g.order = append(g.order, p.ID)
	}
	g.next(r)
}

func (g *forca) next(r *Room) {
	if g.round >= g.opt.Rounds {
		r.Finish()
		return
	}
	g.round++
	g.card = r.Draw(g.pool)
	g.phase, g.used, g.wrong, g.misses = "play", nil, nil, 0
	g.votes, g.solver, g.won, g.gained, g.event = map[string]string{}, "", false, map[string]int{}, ""
	if g.opt.Mode == "comp" {
		g.turn = ""
		g.pass(r, g.round-1) // quem comeca roda a cada palavra
		return
	}
	g.clock(r)
}

func (g *forca) clock(r *Room) {
	if g.opt.Seconds > 0 {
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	} else {
		r.StopTimer()
	}
}

// pass da a vez ao proximo online do rodizio (start = indice inicial quando turn == "").
func (g *forca) pass(r *Room, start int) {
	for _, p := range r.Players() {
		if !slices.Contains(g.order, p.ID) {
			g.order = append(g.order, p.ID)
		}
	}
	i := slices.Index(g.order, g.turn) + 1
	if g.turn == "" {
		i = start
	}
	for k := range len(g.order) {
		id := g.order[(i+k)%len(g.order)]
		if slices.ContainsFunc(r.Players(), func(p *Player) bool { return p.ID == id && p.online() }) {
			g.turn = id
			break
		}
	}
	g.clock(r)
}

// hidden: letras (sem acento) da palavra que ainda nao sairam.
func (g *forca) hidden() []string {
	var out []string
	for _, c := range g.card.Word {
		if l := fcLetter(string(c)); l != "" && !slices.Contains(g.used, l) && !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out
}

// try tenta uma letra; devolve quantas casas abriu (0 = errou).
func (g *forca) try(l string) int {
	g.used = append(g.used, l)
	n := 0
	for _, c := range g.card.Word {
		if fcLetter(string(c)) == l {
			n++
		}
	}
	if n == 0 {
		g.wrong = append(g.wrong, strings.ToUpper(l))
		g.misses++
	}
	return n
}

// after confere se a rodada acabou depois de uma jogada.
func (g *forca) after(r *Room) bool {
	switch {
	case len(g.hidden()) == 0:
		g.end(r, true)
	case g.misses >= fcLives:
		g.end(r, false)
	default:
		return false
	}
	return true
}

func (g *forca) end(r *Room, won bool) {
	g.phase, g.won = "reveal", won
	if won && g.opt.Mode == "coop" {
		for _, p := range r.Players() { // a familia toda pontua: mais vidas sobrando, mais pontos
			g.gained[p.ID] += 1 + fcLives - g.misses
		}
	}
	for _, p := range r.Players() {
		p.Score += g.gained[p.ID]
	}
	r.Timer(fcReveal)
}

func (g *forca) Timeout(r *Room) {
	switch {
	case g.phase == "reveal":
		g.next(r)
	case g.opt.Mode == "comp":
		g.event = "tempo esgotado"
		g.pass(r, 0)
	case len(g.votes) > 0:
		g.resolve(r)
	default: // ninguem votou: o fantasma avanca
		g.misses++
		g.event = "ninguém votou: o fantasma avançou"
		if !g.after(r) {
			g.clock(r)
		}
	}
}

// resolve aplica a letra mais votada (empate: a que chegou primeiro em ordem alfabetica).
func (g *forca) resolve(r *Room) {
	count := map[string]int{}
	best := ""
	for _, l := range g.votes {
		count[l]++
	}
	for l, n := range count {
		if best == "" || n > count[best] || n == count[best] && l < best {
			best = l
		}
	}
	g.votes = map[string]string{}
	if n := g.try(best); n > 0 {
		g.event = strings.ToUpper(best) + " abriu " + plural(n, "casa", "casas")
	} else {
		g.event = strings.ToUpper(best) + " não tem"
	}
	if !g.after(r) {
		g.clock(r)
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func (g *forca) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if g.phase != "play" {
		return nil
	}
	var text string
	_ = json.Unmarshal(data, &text)
	if g.opt.Mode == "comp" && p.ID != g.turn {
		return errors.New("espere a sua vez")
	}
	switch kind {
	case "letter":
		l := fcLetter(text)
		switch {
		case l == "":
			return errors.New("escolha uma letra")
		case slices.Contains(g.used, l):
			return errors.New("essa letra já foi")
		}
		if g.opt.Mode == "coop" {
			g.votes[p.ID] = l
			online := 0
			for _, x := range r.Players() {
				if x.online() {
					online++
				}
			}
			if len(g.votes) >= online {
				g.resolve(r)
			}
			return nil
		}
		if n := g.try(l); n > 0 {
			g.gained[p.ID] += n
			g.event = shown(r, p) + ": " + strings.ToUpper(l) + " abriu " + plural(n, "casa", "casas")
			if !g.after(r) {
				g.clock(r) // acertou: joga de novo
			}
			return nil
		}
		g.event = shown(r, p) + ": " + strings.ToUpper(l) + " não tem"
		if !g.after(r) {
			g.pass(r, 0)
		}
	case "solve":
		text = tidy(text, 40)
		if fold(text) == "" {
			return errors.New("escreva a palavra")
		}
		if sameWord(text, g.card.Word) {
			g.solver = p.ID
			if g.opt.Mode == "comp" {
				g.gained[p.ID] += fcSolve + len(g.hidden())
			}
			g.end(r, true)
			return nil
		}
		g.misses++
		g.event = shown(r, p) + " chutou \"" + strings.ToUpper(text) + "\" e errou"
		if !g.after(r) {
			if g.opt.Mode == "comp" {
				g.pass(r, 0)
			} else {
				g.clock(r)
			}
		}
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func shown(_ *Room, p *Player) string { return p.Shown() }

func (g *forca) Left(r *Room, p *Player) {
	if len(r.Players()) == 0 {
		r.Finish()
		return
	}
	delete(g.votes, p.ID)
	if g.phase != "play" {
		return
	}
	if g.opt.Mode == "comp" && p.ID == g.turn {
		g.pass(r, 0)
	} else if g.opt.Mode == "coop" && len(g.votes) > 0 {
		online := 0
		for _, x := range r.Players() {
			if x.online() {
				online++
			}
		}
		if len(g.votes) >= online {
			g.resolve(r)
		}
	}
}

type fcView struct {
	Mode   string         `json:"mode"`
	Phase  string         `json:"phase"`
	Round  int            `json:"round"`
	Rounds int            `json:"rounds"`
	Theme  string         `json:"theme,omitempty"`
	Mask   []string       `json:"mask"` // uma casa por caractere: letra aberta, "_" ou separador
	Used   []string       `json:"used"`
	Wrong  []string       `json:"wrong"`
	Misses int            `json:"misses"`
	Lives  int            `json:"lives"`
	Turn   string         `json:"turn,omitempty"`
	Voted  []string       `json:"voted,omitempty"` // quem ja votou (a letra so aparece depois)
	Mine   string         `json:"mine,omitempty"`  // o seu voto
	Word   string         `json:"word,omitempty"`  // so na revelacao
	Solver string         `json:"solver,omitempty"`
	Won    bool           `json:"won,omitempty"`
	Gained map[string]int `json:"gained,omitempty"`
	Event  string         `json:"event,omitempty"`
}

func (g *forca) View(_ *Room, p *Player) any {
	v := fcView{Mode: g.opt.Mode, Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Theme: g.card.Theme,
		Used: append([]string{}, g.used...), Wrong: append([]string{}, g.wrong...), Misses: g.misses, Lives: fcLives,
		Turn: g.turn, Solver: g.solver, Won: g.won, Gained: g.gained, Event: g.event, Mask: []string{}}
	open := g.phase == "reveal"
	for _, c := range g.card.Word {
		l := fcLetter(string(c))
		switch {
		case l == "":
			v.Mask = append(v.Mask, string(c))
		case open || slices.Contains(g.used, l):
			v.Mask = append(v.Mask, strings.ToUpper(string(c)))
		default:
			v.Mask = append(v.Mask, "_")
		}
	}
	for id := range g.votes {
		v.Voted = append(v.Voted, id)
	}
	slices.Sort(v.Voted)
	if p != nil {
		v.Mine = g.votes[p.ID]
	}
	if open {
		v.Word = strings.ToUpper(g.card.Word)
	}
	return v
}
