package games

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Palavra Proibida (#108, formato repensado): quem proibe e a sala, nao uma carta
// pronta. Um explica a palavra em voz alta; parte da sala ve a palavra e arma, em
// segredo, as proibidas que acha que ele vai dizer; o resto adivinha. Quem explica
// so descobre a armadilha quando cai nela, entao a mesma palavra nunca joga igual.
// Os papeis rodam: quem armou menos vezes arma primeiro. Sem celular, a pessoa adivinha.

const (
	ppReadTime = 5 * time.Second // sem ninguem para armar, so da tempo de ler
	ppEnd      = 9 * time.Second
	ppHit      = 2 // quem adivinhou
	ppClean    = 2 // quem explicou sem cair em nenhuma armadilha
	ppDirty    = 1 // quem explicou, mas caiu em alguma
	ppFell     = 1 // dono da armadilha que pegou
	ppHeld     = 1 // cada um que armou, se ninguem adivinhou
	ppSwaps    = 2
)

type ppOptions struct {
	Theme   string    `json:"theme"`
	Level   string    `json:"level"`
	Seconds int       `json:"seconds"` // 45 | 60 | 90
	Arm     int       `json:"arm"`     // 30 | 45 | 60
	Traps   int       `json:"traps"`   // por pessoa, 1 a 3
	Laps    int       `json:"laps"`
	Cards   []webCard `json:"cards,omitempty"`
}

type ppTrap struct {
	Word string `json:"word,omitempty"`
	By   string `json:"by,omitempty"`
	Fell bool   `json:"fell,omitempty"`
}

type proibida struct {
	opt     ppOptions
	pool    []card
	phase   string // arm | talk | end
	lap     int
	queue   []string
	giver   string
	trapper []string
	armed   map[string]int  // quantas vezes cada um ja armou, para rodar os papeis
	ready   map[string]bool // terminou de armar
	card    card
	traps   []ppTrap
	swaps   int
	winner  string
	gained  map[string]int
}

func proibidaDef() Def {
	return Def{ID: "proibida", Name: "Palavra Proibida", Min: 3,
		About: "Explique a palavra sem cair nas armadilhas: quem escolhe o que é proibido é a sala, em segredo!",
		New: func(raw json.RawMessage) (Game, error) {
			o := ppOptions{Seconds: 60, Arm: 45, Traps: 2, Laps: 1}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if !slices.Contains([]int{45, 60, 90}, o.Seconds) {
				o.Seconds = 60
			}
			if !slices.Contains([]int{30, 45, 60}, o.Arm) {
				o.Arm = 45
			}
			o.Traps, o.Laps = min(max(o.Traps, 1), 3), min(max(o.Laps, 1), 4)
			g := &proibida{opt: o, armed: map[string]int{}}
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

func (g *proibida) Start(r *Room) { g.next(r) }

// next passa a vez de explicar; so explica quem tem celular, porque precisa ler a palavra.
func (g *proibida) next(r *Room) {
	for {
		for len(g.queue) > 0 {
			id := g.queue[0]
			g.queue = g.queue[1:]
			if p := r.byID(id); p != nil && !p.AI && !p.Manual {
				g.turn(r, id)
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

func (g *proibida) turn(r *Room, giver string) {
	g.giver, g.swaps, g.winner, g.gained = giver, ppSwaps, "", map[string]int{}
	var can []string
	others := 0
	for _, p := range r.Players() {
		if p.ID == giver || p.AI {
			continue
		}
		others++
		if !p.Manual {
			can = append(can, p.ID)
		}
	}
	shuffle(can)
	slices.SortStableFunc(can, func(a, b string) int { return cmp.Compare(g.armed[a], g.armed[b]) })
	g.trapper = can[:min(len(can), others/2)] // sempre sobra alguem para adivinhar
	for _, id := range g.trapper {
		g.armed[id]++
	}
	g.deal(r)
}

// deal sorteia a palavra e abre o tempo de armar.
func (g *proibida) deal(r *Room) {
	g.card, g.traps, g.ready, g.phase = r.Draw(g.pool), nil, map[string]bool{}, "arm"
	if len(g.trapper) == 0 {
		r.Timer(ppReadTime)
		return
	}
	r.Timer(time.Duration(g.opt.Arm) * time.Second)
}

func (g *proibida) Timeout(r *Room) {
	switch g.phase {
	case "arm":
		g.talk(r)
	case "talk":
		g.finish(r, "")
	case "end":
		g.next(r)
	}
}

func (g *proibida) talk(r *Room) {
	g.phase = "talk"
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *proibida) score(r *Room, id string, n int) {
	if p := r.byID(id); p != nil {
		p.Score += n
		g.gained[id] += n
	}
}

func (g *proibida) finish(r *Room, winner string) {
	g.phase, g.winner = "end", winner
	if winner != "" {
		g.score(r, winner, ppHit)
		if g.fell() == 0 {
			g.score(r, g.giver, ppClean)
		} else {
			g.score(r, g.giver, ppDirty)
		}
	} else {
		for _, id := range g.trapper {
			g.score(r, id, ppHeld)
		}
	}
	r.Timer(ppEnd)
}

func (g *proibida) fell() (n int) {
	for _, t := range g.traps {
		if t.Fell {
			n++
		}
	}
	return
}

func (g *proibida) mine(id string) (n int) {
	for _, t := range g.traps {
		if t.By == id {
			n++
		}
	}
	return
}

// ppCommon: palavras que qualquer explicacao usa; armar com elas acabaria com a graca.
var ppCommon = strings.Fields("que uma uns umas com para pra por pelo pela nao sim ele ela eles elas isso esse essa este esta aquele aquela mas tem ser era foi sao como quando onde porque muito mais menos voce gente algo coisa tipo dos das nos nas num numa seu sua meu minha")

func (g *proibida) checkTrap(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	f := fold(s)
	switch {
	case len([]rune(f)) < 3 || len([]rune(s)) > 24 || len(strings.Fields(s)) > 2:
		return "", errors.New("a armadilha é uma palavra de 3 a 24 letras")
	case slices.Contains(ppCommon, f):
		return "", errors.New("essa todo mundo usa: escolha uma que tenha a ver com a palavra")
	case sameWord(s, g.card.Word):
		return "", errors.New("a própria palavra já é proibida")
	case slices.ContainsFunc(g.traps, func(t ppTrap) bool { return sameWord(s, t.Word) }):
		return "", errors.New("essa armadilha já foi armada")
	}
	return s, nil
}

func (g *proibida) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	traps := slices.Contains(g.trapper, p.ID)
	switch kind {
	case "trap":
		if g.phase != "arm" {
			return nil
		}
		if !traps {
			return errors.New("nesta vez você não arma")
		}
		if g.mine(p.ID) >= g.opt.Traps {
			return errors.New("suas armadilhas acabaram")
		}
		var s string
		_ = json.Unmarshal(data, &s)
		s, err := g.checkTrap(s)
		if err != nil {
			return err
		}
		g.traps = append(g.traps, ppTrap{Word: s, By: p.ID})
		if g.mine(p.ID) == g.opt.Traps {
			g.ready[p.ID] = true
			g.allReady(r)
		}
	case "ready":
		if g.phase != "arm" {
			return nil
		}
		if traps {
			g.ready[p.ID] = true
			g.allReady(r)
		} else if r.controls(p) {
			g.talk(r)
		}
	case "swap":
		if g.phase != "arm" {
			return nil
		}
		if p.ID != g.giver {
			return errors.New("só quem explica troca a palavra")
		}
		if g.swaps == 0 || len(g.traps) > 0 {
			return errors.New("agora não dá mais para trocar")
		}
		g.swaps--
		g.deal(r)
	case "fell": // o dono acusa a propria armadilha; o anfitriao pode acusar qualquer uma e desfazer
		var i int
		if g.phase != "talk" || json.Unmarshal(data, &i) != nil || i < 0 || i >= len(g.traps) {
			return nil
		}
		t := &g.traps[i]
		switch {
		case t.By != p.ID && !(r.controls(p) && p.ID != g.giver):
			return errors.New("só quem armou acusa")
		case !t.Fell:
			t.Fell = true
			g.score(r, t.By, ppFell)
		case r.controls(p):
			t.Fell = false
			g.score(r, t.By, -ppFell)
		}
	case "hit":
		if g.phase != "talk" {
			return nil
		}
		if p.ID != g.giver && !r.controls(p) {
			return errors.New("quem explica diz quem acertou")
		}
		var id string
		_ = json.Unmarshal(data, &id)
		if x := r.byID(id); x == nil || x.AI || id == g.giver || slices.Contains(g.trapper, id) {
			return errors.New("escolha alguém que estava adivinhando")
		}
		g.finish(r, id)
	case "pass":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "end" {
			g.next(r)
		}
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *proibida) allReady(r *Room) {
	for _, id := range g.trapper {
		if !g.ready[id] {
			return
		}
	}
	g.talk(r)
}

func (g *proibida) Left(r *Room, p *Player) {
	if len(r.Players()) < 3 {
		r.Finish()
		return
	}
	if g.phase == "end" {
		return
	}
	if p.ID == g.giver {
		g.next(r)
		return
	}
	if i := slices.Index(g.trapper, p.ID); i >= 0 {
		g.trapper = slices.Delete(g.trapper, i, i+1)
		if g.phase == "arm" {
			g.allReady(r)
		}
		return
	}
	for _, x := range r.Players() { // saiu quem adivinhava: sem mais ninguem, a vez passa
		if x.ID != g.giver && !x.AI && !slices.Contains(g.trapper, x.ID) {
			return
		}
	}
	g.next(r)
}

type ppView struct {
	Phase    string         `json:"phase"`
	Giver    string         `json:"giver"`
	Trappers []string       `json:"trappers"`
	Ready    []string       `json:"ready"`
	Theme    string         `json:"theme"`
	Word     string         `json:"word,omitempty"` // quem explica e quem arma; todos no fim
	Traps    []ppTrap       `json:"traps"`          // so quem armou le; para os outros, so as que cairam
	PerHead  int            `json:"perHead"`
	Swaps    int            `json:"swaps"`
	Winner   string         `json:"winner,omitempty"`
	Lap      int            `json:"lap"`
	Laps     int            `json:"laps"`
	Gained   map[string]int `json:"gained,omitempty"`
}

func (g *proibida) View(_ *Room, p *Player) any {
	v := ppView{Phase: g.phase, Giver: g.giver, Trappers: g.trapper, Ready: []string{}, Theme: g.card.Theme,
		Traps: []ppTrap{}, PerHead: g.opt.Traps, Winner: g.winner, Lap: g.lap, Laps: g.opt.Laps}
	if v.Trappers == nil {
		v.Trappers = []string{}
	}
	for id := range g.ready {
		v.Ready = append(v.Ready, id)
	}
	slices.Sort(v.Ready)
	arms := p != nil && slices.Contains(g.trapper, p.ID)
	if g.phase == "end" || arms || (p != nil && p.ID == g.giver) {
		v.Word = strings.ToUpper(g.card.Word)
	}
	if p != nil && p.ID == g.giver && len(g.traps) == 0 {
		v.Swaps = g.swaps
	}
	if g.phase == "end" {
		v.Gained = g.gained
	}
	for _, t := range g.traps {
		if g.phase != "end" && !arms && !t.Fell {
			t = ppTrap{}
		}
		v.Traps = append(v.Traps, t)
	}
	return v
}
