package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Adivinha de Costas (#108, "imagem e acao ao contrario"): um fica de costas para o
// telao, que mostra a palavra para a sala. A sala so pode fazer sons e gestos (nada
// de falar a palavra) e quem esta de costas tenta adivinhar em voz alta. Qualquer um
// da sala (ou o anfitriao) marca o acerto; relogio correndo, acertou puxa a proxima.
// Em times, so o time de quem adivinha ajuda e pontua. Funciona com um celular so
// (o anfitriao comeca e marca) ou cada um com o seu.

const (
	csReady  = 25 * time.Second // para virar de costas
	csHide   = 3 * time.Second
	csEnd    = 6 * time.Second
	csHitPts = 2 // quem adivinhou, por acerto (individual)
	csHelper = 1 // quem marcou o acerto (individual): a sala que ajudou
)

type csOptions struct {
	Theme   string    `json:"theme"`
	Level   string    `json:"level"`
	Seconds int       `json:"seconds"` // 45 | 60 | 90
	Mode    string    `json:"mode"`    // solo | times
	Laps    int       `json:"laps"`
	Skips   int       `json:"skips"`
	Cards   []webCard `json:"cards,omitempty"`
}

type costas struct {
	opt     csOptions
	pool    []card
	teams   [][]string
	tscore  [2]int
	phase   string // ready | hide | act | end
	lap     int
	queue   []string
	guesser string
	card    card
	skips   int
	words   []mmWord
	gained  map[string]int
}

func costasDef() Def {
	return Def{ID: "costas", Name: "Adivinha de Costas", Min: 2,
		About: "Um fica de costas, o telão mostra a palavra e a sala só pode fazer sons e gestos!",
		New: func(raw json.RawMessage) (Game, error) {
			o := csOptions{Seconds: 60, Mode: "solo", Laps: 1, Skips: 3}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if !slices.Contains([]int{45, 60, 90}, o.Seconds) {
				o.Seconds = 60
			}
			if o.Mode != "times" {
				o.Mode = "solo"
			}
			o.Laps, o.Skips = min(max(o.Laps, 1), 4), min(max(o.Skips, 0), 9)
			g := &costas{opt: o}
			if g.pool = webPool(o.Cards, maxWebCards); len(g.pool) < 5 {
				g.pool = cards(o.Theme, o.Level)
			}
			g.opt.Cards = nil
			if len(g.pool) == 0 {
				return nil, errors.New("tema desconhecido")
			}
			return g, nil
		}}
}

func (g *costas) Start(r *Room) {
	if g.opt.Mode == "times" {
		var ids []string
		for _, p := range r.Players() {
			ids = append(ids, p.ID)
		}
		shuffle(ids)
		g.teams = [][]string{{}, {}}
		for i, id := range ids {
			g.teams[i%2] = append(g.teams[i%2], id)
		}
	}
	g.next(r)
}

func (g *costas) teamOf(id string) int {
	for i, t := range g.teams {
		if slices.Contains(t, id) {
			return i
		}
	}
	return -1
}

// next passa a vez (em times, alternando os times). Quem esta sem celular tambem
// joga: o anfitriao comeca a vez por ele.
func (g *costas) next(r *Room) {
	for {
		for len(g.queue) > 0 {
			id := g.queue[0]
			g.queue = g.queue[1:]
			if p := r.byID(id); p != nil && !p.AI {
				g.guesser, g.skips, g.words, g.gained, g.card = id, g.opt.Skips, nil, nil, card{}
				g.phase = "ready"
				r.Timer(csReady)
				return
			}
		}
		if g.lap >= g.opt.Laps {
			r.Finish()
			return
		}
		g.lap++
		if g.teams == nil {
			for _, p := range r.Players() {
				g.queue = append(g.queue, p.ID)
			}
			continue
		}
		for k := range max(len(g.teams[0]), len(g.teams[1])) {
			for _, t := range g.teams {
				if k < len(t) {
					g.queue = append(g.queue, t[k])
				}
			}
		}
	}
}

func (g *costas) Timeout(r *Room) {
	switch g.phase {
	case "ready":
		g.phase = "hide"
		r.Timer(csHide)
	case "hide":
		g.phase = "act"
		g.card = r.Draw(g.pool)
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	case "act":
		g.words = append(g.words, mmWord{Word: g.card.Word})
		g.phase = "end"
		r.Timer(csEnd)
	case "end":
		g.next(r)
	}
}

func (g *costas) score(r *Room, id string, n int) {
	if p := r.byID(id); p != nil {
		p.Score += n
		if g.gained == nil {
			g.gained = map[string]int{}
		}
		g.gained[id] += n
	}
}

// helper: pode marcar acerto/pulo (nao e quem adivinha; em times, e do mesmo time).
func (g *costas) helper(r *Room, p *Player) bool {
	if r.controls(p) {
		return true
	}
	if p.ID == g.guesser {
		return false
	}
	t := g.teamOf(g.guesser)
	return t < 0 || g.teamOf(p.ID) == t
}

func (g *costas) Act(r *Room, p *Player, kind string, _ json.RawMessage) error {
	switch kind {
	case "go":
		if g.phase != "ready" {
			return nil
		}
		if p.ID != g.guesser && !r.controls(p) {
			return errors.New("quem vai adivinhar (ou o anfitrião) começa")
		}
		g.phase = "hide"
		r.Timer(csHide)
	case "pass":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "end" {
			g.next(r)
		}
	case "hit", "skip":
		if g.phase != "act" {
			return nil
		}
		if !g.helper(r, p) {
			return errors.New("quem está de costas não marca: a sala marca")
		}
		if kind == "skip" {
			if g.skips == 0 {
				return errors.New("acabaram os pulos desta vez")
			}
			g.skips--
			g.words = append(g.words, mmWord{Word: g.card.Word})
		} else {
			g.words = append(g.words, mmWord{Word: g.card.Word, Hit: true, By: g.guesser})
			if t := g.teamOf(g.guesser); t >= 0 {
				g.tscore[t]++
				for _, id := range g.teams[t] {
					g.score(r, id, 1)
				}
			} else {
				g.score(r, g.guesser, csHitPts)
				if p.ID != g.guesser && !p.AI {
					g.score(r, p.ID, csHelper)
				}
			}
		}
		g.card = r.Draw(g.pool)
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *costas) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	for i := range g.teams {
		g.teams[i] = slices.DeleteFunc(g.teams[i], func(id string) bool { return id == p.ID })
	}
	if p.ID == g.guesser && g.phase != "end" {
		g.next(r)
	}
}

type csView struct {
	Phase   string         `json:"phase"`
	Guesser string         `json:"guesser"`
	Theme   string         `json:"theme,omitempty"`
	Word    string         `json:"word,omitempty"` // telao e sala; nunca para quem adivinha
	Lap     int            `json:"lap"`
	Laps    int            `json:"laps"`
	Mode    string         `json:"mode"`
	Seconds int            `json:"seconds"`
	Skips   int            `json:"skips"`
	Words   []mmWord       `json:"words"`
	Teams   [][]string     `json:"teams,omitempty"`
	TScore  [2]int         `json:"tscore"`
	Gained  map[string]int `json:"gained,omitempty"`
}

func (g *costas) View(_ *Room, p *Player) any {
	v := csView{Phase: g.phase, Guesser: g.guesser, Lap: g.lap, Laps: g.opt.Laps, Mode: g.opt.Mode,
		Seconds: g.opt.Seconds, Skips: g.skips, Teams: g.teams, TScore: g.tscore, Gained: g.gained, Words: []mmWord{}}
	me := p != nil && p.ID == g.guesser
	if g.phase == "act" || g.phase == "end" {
		v.Theme = g.card.Theme
	}
	if g.phase == "act" && !me {
		v.Word = strings.ToUpper(g.card.Word)
	}
	for _, w := range g.words {
		if g.phase == "act" && me { // quem adivinha so ve a lista no fim da vez
			w.Word = ""
		}
		w.Word = strings.ToUpper(w.Word)
		v.Words = append(v.Words, w)
	}
	return v
}
