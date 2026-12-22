package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Mimica Relampago: um por vez ve a palavra so no proprio celular e faz mimica. O
// telao mostra o relogio grande, a categoria e o placar. No modo relampago, cada
// acerto puxa a proxima palavra ate o tempo acabar. Em times, o time todo adivinha
// e pontua junto.

const (
	mmReady    = 20 * time.Second // para o ator pegar o celular e apertar "Comecar"
	mmHide     = 3 * time.Second  // "esconda a tela" 3-2-1
	mmEnd      = 6 * time.Second  // resumo da vez
	mmGuesser  = 2                // quem acertou (modo individual)
	mmActorPts = 1                // o ator, por acerto
)

type mmOptions struct {
	Theme   string   `json:"theme"`
	Level   string   `json:"level"`   // "" = misto
	Seconds int      `json:"seconds"` // 45 | 60 | 90
	Mode    string   `json:"mode"`    // solo | times
	Rapid   bool     `json:"rapid"`   // proxima palavra logo apos o acerto
	Laps    int      `json:"laps"`
	Skips   int      `json:"skips"` // pulos por vez
	Cards   []webCard `json:"cards,omitempty"`
}

type mmWord struct {
	Word string `json:"word"`
	Hit  bool   `json:"hit"`
	By   string `json:"by,omitempty"` // quem acertou (individual)
}

type mimica struct {
	opt    mmOptions
	pool   []card
	teams  [][]string // so no modo times
	tscore [2]int
	phase  string // ready | hide | act | end
	lap    int
	queue  []string
	actor  string
	card   card
	skips  int
	words  []mmWord
	gained map[string]int
}

func mimicaDef() Def {
	return Def{ID: "mimica", Name: "Mímica Relâmpago", Min: 2,
		About: "Só quem faz a mímica vê a palavra. Relógio correndo no telão: acertou, pontua!",
		New: func(raw json.RawMessage) (Game, error) {
			o := mmOptions{Seconds: 60, Mode: "solo", Laps: 1, Skips: 2}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if !slices.Contains([]int{45, 60, 90}, o.Seconds) {
				o.Seconds = 60
			}
			if o.Mode != "times" {
				o.Mode = "solo"
			}
			o.Laps, o.Skips = min(max(o.Laps, 1), 4), min(max(o.Skips, 0), 5)
			g := &mimica{opt: o}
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

func (g *mimica) Start(r *Room) {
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

func (g *mimica) teamOf(id string) int {
	for i, t := range g.teams {
		if slices.Contains(t, id) {
			return i
		}
	}
	return -1
}

// canAct: no ar e nao e a IA (ela nao faz mimica).
func canAct(r *Room, id string) bool {
	return slices.ContainsFunc(r.Players(), func(p *Player) bool { return p.ID == id && p.online() && !p.AI })
}

// next passa a vez. Em times, alterna: 1o do time A, 1o do time B, 2o do A...
func (g *mimica) next(r *Room) {
	for {
		for len(g.queue) > 0 {
			id := g.queue[0]
			g.queue = g.queue[1:]
			if canAct(r, id) {
				g.actor, g.skips, g.words, g.gained = id, g.opt.Skips, nil, nil
				g.card = card{}
				g.phase = "ready"
				r.Timer(mmReady)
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

func (g *mimica) Timeout(r *Room) {
	switch g.phase {
	case "ready":
		g.hide(r)
	case "hide":
		g.phase = "act"
		g.card = r.Draw(g.pool)
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	case "act":
		g.words = append(g.words, mmWord{Word: g.card.Word})
		g.end(r)
	case "end":
		g.next(r)
	}
}

func (g *mimica) hide(r *Room) {
	g.phase = "hide"
	r.Timer(mmHide)
}

func (g *mimica) end(r *Room) {
	g.phase = "end"
	r.Timer(mmEnd)
}

func (g *mimica) score(r *Room, id string, n int) {
	if p := r.byID(id); p != nil {
		p.Score += n
		if g.gained == nil {
			g.gained = map[string]int{}
		}
		g.gained[id] += n
	}
}

func (g *mimica) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	actor := p.ID == g.actor
	switch kind {
	case "go":
		if g.phase != "ready" {
			return nil
		}
		if !actor && !r.controls(p) {
			return errors.New("só quem vai fazer a mímica começa")
		}
		g.hide(r)
	case "pass": // o ator caiu: o anfitriao pula a vez
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "end" {
			g.next(r)
		}
	case "hit":
		if g.phase != "act" {
			return nil
		}
		if !actor {
			return errors.New("só quem faz a mímica marca o acerto")
		}
		w := mmWord{Word: g.card.Word, Hit: true}
		if t := g.teamOf(g.actor); t >= 0 {
			g.tscore[t]++
			for _, id := range g.teams[t] {
				g.score(r, id, 1)
			}
		} else {
			var by string
			_ = json.Unmarshal(data, &by)
			if by == g.actor || r.byID(by) == nil {
				return errors.New("escolha quem acertou")
			}
			w.By = by
			g.score(r, by, mmGuesser)
			g.score(r, g.actor, mmActorPts)
		}
		g.words = append(g.words, w)
		if !g.opt.Rapid {
			g.end(r)
			return nil
		}
		g.card = r.Draw(g.pool)
	case "skip":
		if g.phase != "act" {
			return nil
		}
		if !actor {
			return errors.New("só quem faz a mímica pula")
		}
		if g.skips == 0 {
			return errors.New("acabaram os pulos desta vez")
		}
		g.skips--
		g.words = append(g.words, mmWord{Word: g.card.Word})
		g.card = r.Draw(g.pool)
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *mimica) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	for i := range g.teams {
		g.teams[i] = slices.DeleteFunc(g.teams[i], func(id string) bool { return id == p.ID })
	}
	if p.ID == g.actor && g.phase != "end" {
		g.next(r)
	}
}

type mmView struct {
	Phase   string         `json:"phase"`
	Actor   string         `json:"actor"`
	Theme   string         `json:"theme,omitempty"`
	Word    string         `json:"word,omitempty"` // so para o ator, durante a mimica
	Lap     int            `json:"lap"`
	Laps    int            `json:"laps"`
	Mode    string         `json:"mode"`
	Rapid   bool           `json:"rapid"`
	Seconds int            `json:"seconds"`
	Skips   int            `json:"skips"`
	Words   []mmWord       `json:"words"`
	Teams   [][]string     `json:"teams,omitempty"`
	TScore  [2]int         `json:"tscore"`
	Gained  map[string]int `json:"gained,omitempty"`
}

func (g *mimica) View(_ *Room, p *Player) any {
	v := mmView{Phase: g.phase, Actor: g.actor, Lap: g.lap, Laps: g.opt.Laps, Mode: g.opt.Mode, Rapid: g.opt.Rapid,
		Seconds: g.opt.Seconds, Skips: g.skips, Teams: g.teams, TScore: g.tscore, Gained: g.gained, Words: []mmWord{}}
	actor := p != nil && p.ID == g.actor
	if g.phase == "act" || g.phase == "end" {
		v.Theme = g.card.Theme
	}
	if g.phase == "act" && actor {
		v.Word = strings.ToUpper(g.card.Word)
	}
	for _, w := range g.words {
		// palavra pulada so aparece para os outros no fim da vez
		if !w.Hit && g.phase == "act" && !actor {
			w.Word = ""
		}
		w.Word = strings.ToUpper(w.Word)
		v.Words = append(v.Words, w)
	}
	return v
}
