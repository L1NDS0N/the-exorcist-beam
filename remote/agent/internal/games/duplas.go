package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Senha em Dupla: duplas sorteadas. Na vez da dupla, um ve a palavra e da dicas de
// uma palavra so; o parceiro tem um chute por dica. Quanto menos dicas, mais pontos
// para os dois. As duplas se alternam e os papeis trocam a cada volta.

const dpReveal = 6 * time.Second

type dpOptions struct {
	Theme   string `json:"theme"`
	Level   string `json:"level"`
	Laps    int    `json:"laps"`
	Seconds int    `json:"seconds"` // por dica e por chute; 0 = sem tempo
	Hints   int    `json:"hints"`
	// Cards: sorteio do repertorio estatico feito pelo navegador do anfitriao (#90).
	Cards []webCard `json:"cards,omitempty"`
}

type dpTurn struct {
	Team  int
	Giver string
}

type duplas struct {
	opt    dpOptions
	pool   []card
	teams  [][]string
	turns  []dpTurn // o que falta nesta volta
	lap    int
	team   int
	giver  string
	phase  string // hint | guess | reveal
	card   card
	hints  []string // "" = tempo da dica acabou
	misses []string // chutes errados ("" = tempo do chute acabou)
	won    bool
	gained map[string]int
}

func duplasDef() Def {
	return Def{ID: "duplas", Name: "Senha em Dupla", Min: 2,
		About: "Em duplas: um dá dicas de uma palavra, o parceiro chuta. Menos dicas, mais pontos.",
		New: func(raw json.RawMessage) (Game, error) {
			o := dpOptions{Laps: 2, Seconds: 40, Hints: 5}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Laps, o.Hints = min(max(o.Laps, 1), 5), min(max(o.Hints, 3), 8)
			if o.Seconds != 0 {
				o.Seconds = min(max(o.Seconds, 15), 120)
			}
			g := &duplas{opt: o, pool: cards(o.Theme, o.Level)}
			if p := webPool(o.Cards, 30); p != nil {
				g.pool = p
			}
			if len(g.pool) == 0 {
				return nil, errors.New("tema desconhecido")
			}
			return g, nil
		}}
}

// Start sorteia as duplas; com numero impar, a ultima vira trio.
func (g *duplas) Start(r *Room) {
	var ids []string
	for _, p := range r.Players() {
		ids = append(ids, p.ID)
	}
	shuffle(ids)
	for i := 0; i+1 < len(ids); i += 2 {
		g.teams = append(g.teams, []string{ids[i], ids[i+1]})
	}
	if len(ids)%2 == 1 {
		g.teams[len(g.teams)-1] = append(g.teams[len(g.teams)-1], ids[len(ids)-1])
	}
	g.nextTurn(r)
}

func (g *duplas) online(r *Room, id string) bool {
	return slices.ContainsFunc(r.Players(), func(p *Player) bool { return p.ID == id && p.online() })
}

// ready: o dealer esta no ar e tem parceiro no ar para chutar.
func (g *duplas) ready(r *Room, t dpTurn) bool {
	return g.online(r, t.Giver) && slices.ContainsFunc(g.teams[t.Team], func(id string) bool { return id != t.Giver && g.online(r, id) })
}

// nextTurn alterna as duplas: 1o de cada dupla, depois o 2o de cada, e assim por diante.
func (g *duplas) nextTurn(r *Room) {
	for {
		for len(g.turns) > 0 {
			t := g.turns[0]
			g.turns = g.turns[1:]
			if g.ready(r, t) {
				g.team, g.giver = t.Team, t.Giver
				g.newWord(r)
				return
			}
		}
		if g.lap >= g.opt.Laps {
			r.Finish()
			return
		}
		g.lap++
		for k := range 3 {
			for i, team := range g.teams {
				if k < len(team) {
					g.turns = append(g.turns, dpTurn{i, team[k]})
				}
			}
		}
	}
}

func (g *duplas) newWord(r *Room) {
	g.card = r.DrawUpTo(g.pool, rampLevel(g.opt.Level, g.lap-1, g.opt.Laps))
	g.phase, g.hints, g.misses, g.won, g.gained = "hint", nil, nil, false, nil
	g.clock(r)
}

func (g *duplas) clock(r *Room) {
	if g.opt.Seconds > 0 {
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	} else {
		r.StopTimer()
	}
}

// worth: quanto vale acertar agora, para cada um da dupla. 1a dica vale 2x o total de dicas.
func (g *duplas) worth() int { return 2 * (g.opt.Hints - max(len(g.hints), 1) + 1) }

func (g *duplas) reveal(r *Room, won bool) {
	g.phase, g.won = "reveal", won
	if won {
		g.gained = map[string]int{}
		for _, id := range g.teams[g.team] {
			g.gained[id] = g.worth()
		}
		for _, p := range r.Players() {
			p.Score += g.gained[p.ID]
		}
	}
	r.Timer(dpReveal)
}

// miss: chute errado (ou sem chute); acabou a ultima dica, revela.
func (g *duplas) miss(r *Room, text string) {
	g.misses = append(g.misses, text)
	if len(g.hints) >= g.opt.Hints {
		g.reveal(r, false)
		return
	}
	g.phase = "hint"
	g.clock(r)
}

func (g *duplas) Timeout(r *Room) {
	switch g.phase {
	case "reveal":
		g.nextTurn(r)
	case "guess":
		g.miss(r, "")
	case "hint":
		g.hints = append(g.hints, "")
		if len(g.hints) >= g.opt.Hints {
			g.reveal(r, false)
		} else {
			g.clock(r)
		}
	}
}

func (g *duplas) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	var text string
	_ = json.Unmarshal(data, &text)
	mate := p.ID != g.giver && slices.Contains(g.teams[g.team], p.ID)
	switch kind {
	case "hint":
		if g.phase != "hint" {
			return nil
		}
		if p.ID != g.giver {
			return errors.New("só quem vê a palavra dá dicas")
		}
		text = strings.TrimSpace(text)
		if err := checkClue(text, g.card.Word, g.hints); err != nil {
			return err
		}
		g.hints = append(g.hints, strings.ToUpper(text))
		g.phase = "guess"
		g.clock(r)
	case "guess":
		if g.phase != "guess" {
			return nil
		}
		if !mate {
			return errors.New("só o parceiro de quem dá a dica chuta")
		}
		text = tidy(text, 30)
		if text == "" {
			return nil
		}
		if sameWord(text, g.card.Word) {
			g.reveal(r, true)
		} else {
			g.miss(r, strings.ToUpper(text))
		}
	case "skip":
		if g.phase == "reveal" {
			return nil
		}
		if p.ID != g.giver && !r.controls(p) {
			return errors.New("só quem dá as dicas pula a palavra")
		}
		g.reveal(r, false)
	}
	return nil
}

func (g *duplas) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	if g.phase != "reveal" && !g.ready(r, dpTurn{g.team, g.giver}) {
		g.nextTurn(r)
	}
}

type dpView struct {
	Phase  string         `json:"phase"`
	Lap    int            `json:"lap"`
	Laps   int            `json:"laps"`
	Teams  [][]string     `json:"teams"`
	Team   int            `json:"team"`
	Giver  string         `json:"giver"`
	Theme  string         `json:"theme,omitempty"`
	Word   string         `json:"word,omitempty"` // so para quem da as dicas, ate revelar
	Hints  []string       `json:"hints"`
	Misses []string       `json:"misses"`
	Max    int            `json:"max"`
	Worth  int            `json:"worth"`
	Won    bool           `json:"won,omitempty"`
	Gained map[string]int `json:"gained,omitempty"`
}

func (g *duplas) View(_ *Room, p *Player) any {
	v := dpView{Phase: g.phase, Lap: g.lap, Laps: g.opt.Laps, Teams: g.teams, Team: g.team, Giver: g.giver, Theme: g.card.Theme,
		Hints: g.hints, Misses: g.misses, Max: g.opt.Hints, Worth: g.worth(), Won: g.won, Gained: g.gained}
	if v.Hints == nil {
		v.Hints = []string{}
	}
	if v.Misses == nil {
		v.Misses = []string{}
	}
	if g.phase == "reveal" || p != nil && p.ID == g.giver {
		v.Word = strings.ToUpper(g.card.Word)
	}
	return v
}
