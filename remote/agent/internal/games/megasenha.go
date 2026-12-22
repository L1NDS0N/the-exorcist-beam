package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
)

// Megasenha Royale: so o dealer ve a palavra e da dicas de uma palavra so. Todos os
// outros chutam ao mesmo tempo; o primeiro acerto leva os pontos, e o dealer mais ainda.

const (
	msReveal  = 7 * time.Second // palavra no telao
	msSkips   = 3               // trocas de palavra por vez, antes da 1a dica
	msWait    = time.Second     // entre palpites da mesma pessoa
	msGuesses = 6               // palpites errados mostrados
)

type msOptions struct {
	Theme   string `json:"theme"`   // "" = todos; "meu" = so as palavras de Words
	Level   string `json:"level"`   // "" = misturado
	Laps    int    `json:"laps"`    // voltas: cada um e dealer uma vez por volta
	Seconds int    `json:"seconds"` // por dica; 0 = sem tempo
	Hints   int    `json:"hints"`   // dicas por palavra
	Words   string `json:"words"`   // baralho proprio, separado por linha ou virgula
	// Cards: palavras que o navegador de quem cria buscou nas APIs publicas (#90).
	// Ficam so no agente: nao voltam para os outros celulares.
	Cards []msCard `json:"cards,omitempty"`
}

type msCard struct {
	Word  string `json:"word"`
	Theme string `json:"theme"`
}

// msMaxCards limita o que o navegador pode mandar.
const msMaxCards = 800

type msGuess struct {
	Player string `json:"player"`
	Text   string `json:"text"`
}

type megasenha struct {
	opt     msOptions
	pool    []card
	phase   string // clue | reveal
	lap     int
	queue   []string // quem ainda sera dealer nesta volta
	dealer  string
	card    card
	hints   []string // "" = tempo da dica acabou sem dica
	guesses []msGuess
	last    map[string]time.Time
	skips   int
	winner  string
	gained  map[string]int
}

func megasenhaDef() Def {
	return Def{ID: "megasenha", Name: "Megasenha Royale", Min: 2,
		About: "Um vê a palavra e dá dicas de uma palavra só. O primeiro que acertar pontua.",
		New: func(raw json.RawMessage) (Game, error) {
			o := msOptions{Laps: 2, Seconds: 45, Hints: 5}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Laps, o.Hints = min(max(o.Laps, 1), 5), min(max(o.Hints, 3), 8)
			if o.Seconds != 0 {
				o.Seconds = min(max(o.Seconds, 15), 180)
			}
			g := &megasenha{opt: o}
			if o.Theme == "meu" {
				for w := range strings.FieldsFuncSeq(o.Words, func(r rune) bool { return r == '\n' || r == ',' || r == ';' }) {
					w = tidy(w, 30)
					if len(fold(w)) >= 2 && !slices.ContainsFunc(g.pool, func(c card) bool { return sameWord(c.Word, w) }) {
						g.pool = append(g.pool, card{w, ""})
					}
				}
				if len(g.pool) < 5 {
					return nil, errors.New("escreva pelo menos 5 palavras diferentes")
				}
			} else if g.pool = webCards(o.Cards); len(g.pool) < 5 {
				g.pool = cards(o.Theme, o.Level) // sem rede: baralho embutido
			}
			if len(g.pool) == 0 {
				return nil, errors.New("tema desconhecido")
			}
			return g, nil
		}}
}

// webCards limpa as palavras vindas do navegador (sem repetidas).
func webCards(in []msCard) []card {
	var out []card
	seen := map[string]bool{}
	for _, c := range in[:min(len(in), msMaxCards)] {
		w, t := tidy(c.Word, 30), tidy(c.Theme, 30)
		if k := fold(w); len(k) >= 2 && !seen[k] {
			seen[k] = true
			out = append(out, card{w, t})
		}
	}
	return out
}

func (g *megasenha) Start(r *Room) { g.nextDealer(r) }

// nextDealer passa a vez. Quem esta fora do ar perde a vez; quem chegou depois entra na proxima volta.
func (g *megasenha) nextDealer(r *Room) {
	for {
		for len(g.queue) > 0 {
			id := g.queue[0]
			g.queue = g.queue[1:]
			if slices.ContainsFunc(r.Players(), func(p *Player) bool { return p.ID == id && p.online() }) {
				g.dealer, g.skips = id, msSkips
				g.newWord(r)
				return
			}
		}
		if g.lap >= g.opt.Laps {
			r.Finish()
			return
		}
		g.lap++
		for _, p := range r.Players() {
			g.queue = append(g.queue, p.ID)
		}
	}
}

func (g *megasenha) newWord(r *Room) {
	g.card = r.Draw(g.pool)
	g.phase, g.hints, g.guesses, g.winner = "clue", nil, nil, ""
	g.last, g.gained = map[string]time.Time{}, nil
	g.clock(r)
}

func (g *megasenha) clock(r *Room) {
	if g.opt.Seconds > 0 {
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	}
}

// Timeout: acabou o tempo desta dica. Conta como dica usada; depois da ultima, revela.
func (g *megasenha) Timeout(r *Room) {
	switch {
	case g.phase == "reveal":
		g.nextDealer(r)
	case len(g.hints) >= g.opt.Hints:
		g.reveal(r, nil)
	default:
		g.hints = append(g.hints, "")
		g.clock(r)
	}
}

// worth: quanto vale o acerto agora. Menos dicas, mais pontos; o dealer ganha 50% a mais.
func (g *megasenha) worth() (guesser, dealer int) {
	left := g.opt.Hints - max(len(g.hints), 1) + 1
	return 2 * left, 3 * left
}

func (g *megasenha) reveal(r *Room, winner *Player) {
	g.phase = "reveal"
	if winner != nil {
		a, b := g.worth()
		g.winner, g.gained = winner.ID, map[string]int{winner.ID: a, g.dealer: b}
		for _, p := range r.Players() {
			p.Score += g.gained[p.ID]
		}
	}
	r.Timer(msReveal)
}

func (g *megasenha) given() int {
	return len(g.hints) - len(slices.DeleteFunc(slices.Clone(g.hints), func(h string) bool { return h != "" }))
}

func (g *megasenha) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if g.phase != "clue" {
		return nil // chegou tarde
	}
	var text string
	_ = json.Unmarshal(data, &text)
	dealer := p.ID == g.dealer
	switch kind {
	case "hint":
		if !dealer {
			return errors.New("só o dealer dá dicas")
		}
		text = strings.TrimSpace(text)
		if err := g.checkHint(text); err != nil {
			return err
		}
		g.hints = append(g.hints, strings.ToUpper(text))
		g.clock(r)
	case "guess":
		if dealer {
			return errors.New("o dealer não pode chutar")
		}
		if g.given() == 0 {
			return errors.New("espere a primeira dica")
		}
		text = tidy(text, 30)
		if text == "" {
			return nil
		}
		now := r.m.now()
		if now.Sub(g.last[p.ID]) < msWait {
			return errors.New("um palpite por segundo")
		}
		g.last[p.ID] = now
		if sameWord(text, g.card.Word) {
			g.reveal(r, p)
			return nil
		}
		g.guesses = append(g.guesses, msGuess{p.ID, text})
		g.guesses = g.guesses[max(0, len(g.guesses)-msGuesses):]
	case "skip": // antes da 1a dica troca a palavra; depois, desiste dela
		if !dealer && !r.controls(p) {
			return errors.New("só o dealer pula a palavra")
		}
		if g.given() > 0 || g.skips == 0 {
			g.reveal(r, nil)
			return nil
		}
		g.skips--
		g.newWord(r)
	}
	return nil
}

func (g *megasenha) checkHint(h string) error {
	if len(g.hints) >= g.opt.Hints {
		return errors.New("acabaram as dicas desta palavra")
	}
	return checkClue(h, g.card.Word, g.hints)
}

var errDerived = errors.New("essa dica entrega: é a palavra ou parente dela")

// checkClue: dica de uma palavra so, que nao entrega a palavra nem repete uma de used.
// Vale para todos os jogos de dica (Megasenha, Infiltrado, Senha em Dupla).
func checkClue(h, word string, used []string) error {
	switch {
	case fold(h) == "" || len([]rune(h)) > 30:
		return errors.New("escreva uma palavra")
	case strings.ContainsFunc(h, unicode.IsSpace) || strings.Count(h, "-") > 1 ||
		strings.ContainsFunc(h, func(r rune) bool { return r != '-' && !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) }):
		return errors.New("a dica é uma palavra só, sem números nem espaços")
	case derived(h, word):
		return errDerived
	case slices.ContainsFunc(used, func(x string) bool { return x != "" && fold(x) == fold(h) }):
		return errors.New("essa dica já foi")
	}
	return nil
}

func (g *megasenha) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	if p.ID == g.dealer && g.phase == "clue" {
		g.nextDealer(r)
	}
}

type msView struct {
	Phase   string         `json:"phase"`
	Lap     int            `json:"lap"`
	Laps    int            `json:"laps"`
	Dealer  string         `json:"dealer"`
	Theme   string         `json:"theme,omitempty"`
	Word    string         `json:"word,omitempty"` // so para o dealer, ate revelar
	Hints   []string       `json:"hints"`
	Max     int            `json:"max"`
	Guesses []msGuess      `json:"guesses,omitempty"`
	Worth   [2]int         `json:"worth"` // quem acerta, dealer
	Skips   int            `json:"skips"`
	Winner  string         `json:"winner,omitempty"`
	Gained  map[string]int `json:"gained,omitempty"`
}

func (g *megasenha) View(_ *Room, p *Player) any {
	a, b := g.worth()
	v := msView{Phase: g.phase, Lap: g.lap, Laps: g.opt.Laps, Dealer: g.dealer, Theme: g.card.Theme, Hints: g.hints, Max: g.opt.Hints,
		Guesses: g.guesses, Worth: [2]int{a, b}, Skips: g.skips, Winner: g.winner, Gained: g.gained}
	if v.Hints == nil {
		v.Hints = []string{}
	}
	if g.phase == "reveal" || p != nil && p.ID == g.dealer {
		v.Word = strings.ToUpper(g.card.Word)
	}
	return v
}
