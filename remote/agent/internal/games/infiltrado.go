package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// O Infiltrado: todos recebem a mesma palavra secreta, menos o infiltrado, que so
// sabe o tema. Cada um da uma dica de uma palavra, na vez dele, e todos votam em quem
// acham que e o infiltrado. Ele vence se escapar ou, pego, se adivinhar a palavra.

const (
	ifVote   = 60 * time.Second // votacao
	ifGuess  = 30 * time.Second // chute do infiltrado pego
	ifReveal = 9 * time.Second
	ifMin    = 3
)

type ifOptions struct {
	Theme   string `json:"theme"`
	Level   string `json:"level"`
	Rounds  int    `json:"rounds"`
	Seconds int    `json:"seconds"` // por dica
	// Cards: sorteio do repertorio estatico feito pelo navegador do anfitriao (#90).
	Cards []webCard `json:"cards,omitempty"`
}

type ifClue struct {
	Player string `json:"player"`
	Text   string `json:"text"` // "" = passou a vez (tempo)
}

type infiltrado struct {
	opt    ifOptions
	pool   []card
	round  int
	phase  string // clue | vote | guess | reveal
	card   card
	spy    string
	order  []string // quem joga esta rodada, na ordem das dicas
	turn   int
	clues  []ifClue
	votes  map[string]string
	caught bool
	guess  string
	spyWon bool
	why    string
	gained map[string]int
}

func infiltradoDef() Def {
	return Def{ID: "infiltrado", Name: "O Infiltrado", Min: ifMin,
		About: "Todos sabem a palavra secreta, menos o infiltrado. Dê uma dica e descubra quem está blefando.",
		New: func(raw json.RawMessage) (Game, error) {
			o := ifOptions{Rounds: 3, Seconds: 40}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Rounds, o.Seconds = min(max(o.Rounds, 1), 8), min(max(o.Seconds, 15), 120)
			g := &infiltrado{opt: o, pool: cards(o.Theme, o.Level)}
			if p := webPool(o.Cards, 30); p != nil {
				g.pool = p
			}
			if len(g.pool) == 0 {
				return nil, errors.New("tema desconhecido")
			}
			return g, nil
		}}
}

func (g *infiltrado) Start(r *Room) { g.newRound(r) }

func (g *infiltrado) newRound(r *Room) {
	var ids []string
	for _, p := range r.Players() {
		if p.online() {
			ids = append(ids, p.ID)
		}
	}
	if g.round >= g.opt.Rounds || len(ids) < ifMin {
		r.Finish()
		return
	}
	g.round++
	shuffle(ids)
	g.order, g.spy, g.card = ids, ids[pick(len(ids))], r.DrawUpTo(g.pool, rampLevel(g.opt.Level, g.round-1, g.opt.Rounds))
	g.phase, g.turn, g.clues, g.votes = "clue", 0, nil, map[string]string{}
	g.caught, g.guess, g.spyWon, g.why, g.gained = false, "", false, "", nil
	g.skipGone(r)
}

func (g *infiltrado) online(r *Room, id string) bool {
	return slices.ContainsFunc(r.Players(), func(p *Player) bool { return p.ID == id && p.online() })
}

// skipGone pula quem caiu; depois da ultima dica, abre a votacao.
func (g *infiltrado) skipGone(r *Room) {
	for g.turn < len(g.order) && !g.online(r, g.order[g.turn]) {
		g.clues = append(g.clues, ifClue{g.order[g.turn], ""})
		g.turn++
	}
	if g.turn < len(g.order) {
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
		return
	}
	g.phase = "vote"
	r.Timer(ifVote)
}

func (g *infiltrado) next(r *Room) { g.turn++; g.skipGone(r) }

func (g *infiltrado) Timeout(r *Room) {
	switch g.phase {
	case "clue":
		g.clues = append(g.clues, ifClue{g.order[g.turn], ""})
		g.next(r)
	case "vote":
		g.tally(r)
	case "guess":
		g.end(r, false, "foi pego e não adivinhou a tempo")
	case "reveal":
		g.newRound(r)
	}
}

// tally: o mais votado (sem empate) e acusado; se for o infiltrado, ele ainda pode chutar.
func (g *infiltrado) tally(r *Room) {
	count := map[string]int{}
	for _, t := range g.votes {
		count[t]++
	}
	top, n, tie := "", 0, false
	for id, c := range count {
		switch {
		case c > n:
			top, n, tie = id, c, false
		case c == n:
			tie = true
		}
	}
	switch {
	case top == "" || tie:
		g.end(r, true, "escapou: a votação empatou")
	case top != g.spy:
		g.end(r, true, "escapou: acusaram a pessoa errada")
	default:
		g.caught, g.phase = true, "guess"
		r.Timer(ifGuess)
	}
}

// end fecha a rodada. Infiltrado vence: 3 pontos para ele. Senao, 1 para cada um e +1 para quem votou nele.
func (g *infiltrado) end(r *Room, spyWon bool, why string) {
	g.phase, g.spyWon, g.why, g.gained = "reveal", spyWon, why, map[string]int{}
	if spyWon {
		g.gained[g.spy] = 3
	} else {
		for _, id := range g.order {
			if id != g.spy {
				g.gained[id] = 1
				if g.votes[id] == g.spy {
					g.gained[id]++
				}
			}
		}
	}
	for _, p := range r.Players() {
		p.Score += g.gained[p.ID]
	}
	r.Timer(ifReveal)
}

func (g *infiltrado) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	var text string
	_ = json.Unmarshal(data, &text)
	in := slices.Contains(g.order, p.ID)
	switch kind {
	case "clue":
		if g.phase != "clue" {
			return nil
		}
		if g.order[g.turn] != p.ID {
			return errors.New("espere a sua vez")
		}
		text = strings.TrimSpace(text)
		used := make([]string, len(g.clues))
		for i, c := range g.clues {
			used[i] = c.Text
		}
		err := checkClue(text, g.card.Word, used)
		if errors.Is(err, errDerived) && p.ID == g.spy {
			g.guess = strings.ToUpper(text)
			g.end(r, true, "disse a palavra secreta sem saber qual era")
			return nil
		}
		if err != nil {
			return err
		}
		g.clues = append(g.clues, ifClue{p.ID, strings.ToUpper(text)})
		g.next(r)
	case "vote":
		if g.phase != "vote" {
			return nil
		}
		if !in {
			return errors.New("você entra na próxima rodada")
		}
		if text == p.ID || !slices.Contains(g.order, text) {
			return errors.New("vote em outra pessoa da rodada")
		}
		g.votes[p.ID] = text
		if !slices.ContainsFunc(g.order, func(id string) bool { return g.votes[id] == "" && g.online(r, id) }) {
			g.tally(r)
		}
	case "guess":
		if g.phase != "guess" {
			return nil
		}
		if p.ID != g.spy {
			return errors.New("só o infiltrado chuta a palavra")
		}
		text = tidy(text, 30)
		if text == "" {
			return nil
		}
		g.guess = strings.ToUpper(text)
		if sameWord(text, g.card.Word) {
			g.end(r, true, "foi pego, mas adivinhou a palavra")
		} else {
			g.end(r, false, "foi pego e errou a palavra")
		}
	}
	return nil
}

func (g *infiltrado) Left(r *Room, p *Player) {
	if len(r.Players()) < ifMin {
		r.Finish()
		return
	}
	if !slices.Contains(g.order, p.ID) || g.phase == "reveal" {
		return
	}
	switch {
	case p.ID == g.spy:
		g.phase, g.why, g.gained = "reveal", "saiu da sala", nil
		r.Timer(ifReveal)
	case g.phase == "clue" && g.order[g.turn] == p.ID:
		g.clues = append(g.clues, ifClue{p.ID, ""})
		g.next(r)
	case g.phase == "vote" && !slices.ContainsFunc(g.order, func(id string) bool { return g.votes[id] == "" && g.online(r, id) }):
		g.tally(r)
	}
}

type ifView struct {
	Phase  string            `json:"phase"`
	Round  int               `json:"round"`
	Rounds int               `json:"rounds"`
	Theme  string            `json:"theme"`
	Word   string            `json:"word,omitempty"` // so para quem nao e o infiltrado, ate revelar
	You    bool              `json:"spyYou,omitempty"`
	Order  []string          `json:"order"`
	Turn   string            `json:"turn,omitempty"`
	Clues  []ifClue          `json:"clues"`
	Voted  []string          `json:"voted,omitempty"`
	MyVote string            `json:"myVote,omitempty"`
	Votes  map[string]string `json:"votes,omitempty"` // abertos depois da votacao
	Spy    string            `json:"spy,omitempty"`   // quando e pego ou no fim
	Guess  string            `json:"guess,omitempty"`
	SpyWon bool              `json:"spyWon,omitempty"`
	Why    string            `json:"why,omitempty"`
	Gained map[string]int    `json:"gained,omitempty"`
}

func (g *infiltrado) View(_ *Room, p *Player) any {
	v := ifView{Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Theme: g.card.Theme, Order: g.order, Clues: g.clues,
		Guess: g.guess, Why: g.why, Gained: g.gained}
	if v.Clues == nil {
		v.Clues = []ifClue{}
	}
	if g.phase == "clue" && g.turn < len(g.order) {
		v.Turn = g.order[g.turn]
	}
	for _, id := range g.order {
		if g.votes[id] != "" {
			v.Voted = append(v.Voted, id)
		}
	}
	open := g.phase == "guess" || g.phase == "reveal"
	if open {
		v.Votes, v.Spy, v.SpyWon = g.votes, g.spy, g.spyWon
	}
	if p != nil {
		v.MyVote = g.votes[p.ID]
		v.You = p.ID == g.spy
		if !v.You && slices.Contains(g.order, p.ID) {
			v.Word = strings.ToUpper(g.card.Word)
		}
	}
	if g.phase == "reveal" {
		v.Word = strings.ToUpper(g.card.Word)
	}
	return v
}
