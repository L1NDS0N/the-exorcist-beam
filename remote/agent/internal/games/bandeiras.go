package games

import (
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Quiz de Bandeiras: o telao mostra uma bandeira (ou pergunta a capital) e todos
// respondem pelo celular. Modos: multipla escolha (4 opcoes, uma tentativa) ou
// digitar (aceita variacoes, sem acento). Filtros de continente e dificuldade ficam
// no navegador, que escolhe os paises em data/quiz/paises.json.

type bdOptions struct {
	Questions  int      `json:"questions"`
	Seconds    int      `json:"seconds"`
	Mode       string   `json:"mode"`       // escolha | digitar
	Kind       string   `json:"kind"`       // bandeira | capital
	Continents []string `json:"continents"` // vazio = todos
	Level      int      `json:"level"`      // 1 facil, 2 medio, 3 tudo
}

type bdHit struct {
	Who    string `json:"who"`
	Points int    `json:"points"`
	Pick   int    `json:"pick"` // opcao escolhida (-1 no modo digitar)
	OK     bool   `json:"ok"`
}

type bandeiras struct {
	opt   bdOptions
	phase string // load | ask | reveal
	n     int
	q     fedQ
	hits  []bdHit
	start time.Time
}

func bandeirasDef() Def {
	return Def{ID: "bandeiras", Name: "Quiz de Bandeiras", Min: 1,
		About: "O telão mostra uma bandeira (ou pede a capital) e todos respondem pelo celular. Quem acerta mais rápido leva mais pontos.",
		New: func(raw json.RawMessage) (Game, error) {
			o := bdOptions{Questions: 10, Seconds: 20, Mode: "escolha", Kind: "bandeira", Level: 3}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if o.Mode != "digitar" {
				o.Mode = "escolha"
			}
			if o.Kind != "capital" {
				o.Kind = "bandeira"
			}
			ok := []string{"af", "amn", "ams", "as", "eu", "oc"}
			o.Continents = slices.DeleteFunc(o.Continents, func(c string) bool { return !slices.Contains(ok, c) })
			o.Questions, o.Seconds, o.Level = min(max(o.Questions, 3), 30), min(max(o.Seconds, 8), 60), min(max(o.Level, 1), 3)
			return &bandeiras{opt: o}, nil
		}}
}

func (g *bandeiras) Start(r *Room) { g.next(r) }

func (g *bandeiras) next(r *Room) {
	if g.n >= g.opt.Questions {
		r.Finish()
		return
	}
	g.n++
	g.phase, g.q, g.hits = "load", fedQ{}, nil
	r.Timer(feedWait)
}

func (g *bandeiras) Timeout(r *Room) {
	switch g.phase {
	case "load":
		r.Finish() // ninguem conseguiu baixar o banco
	case "ask":
		g.phase = "reveal"
		r.Timer(feedReveal)
	default:
		g.next(r)
	}
}

func (g *bandeiras) hit(id string) *bdHit {
	for i := range g.hits {
		if g.hits[i].Who == id {
			return &g.hits[i]
		}
	}
	return nil
}

func (g *bandeiras) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	switch {
	case kind == "feed" && g.phase == "load":
		in, q, err := parseFeed(data, g.opt.Mode == "escolha")
		if err != nil || in.N != g.n || !r.fresh(q.ID) {
			return nil // atrasada, repetida ou invalida: o celular manda outra
		}
		g.q, g.phase, g.start = q, "ask", r.m.now()
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
		return nil
	case g.phase != "ask":
		return nil
	case kind == "pick" && g.opt.Mode == "escolha":
		if g.hit(p.ID) != nil {
			return errors.New("você já respondeu")
		}
		var i int
		if json.Unmarshal(data, &i) != nil || i < 0 || i >= len(g.q.Opts) {
			return nil
		}
		h := bdHit{Who: p.ID, Pick: i, OK: i == g.q.Right}
		if h.OK {
			h.Points = speedPoints(r, g.start, time.Duration(g.opt.Seconds)*time.Second)
			if g.firstOK() {
				h.Points += 3
			}
		}
		p.Score += h.Points
		g.hits = append(g.hits, h)
	case kind == "guess" && g.opt.Mode == "digitar":
		if h := g.hit(p.ID); h != nil && h.OK {
			return errors.New("você já acertou esta!")
		}
		var s string
		_ = json.Unmarshal(data, &s)
		if !g.q.typedOK(s) {
			return errors.New("não é isso… tente de novo")
		}
		h := bdHit{Who: p.ID, Pick: -1, OK: true, Points: speedPoints(r, g.start, time.Duration(g.opt.Seconds)*time.Second)}
		if g.firstOK() {
			h.Points += 3
		}
		p.Score += h.Points
		g.hits = append(g.hits, h)
	default:
		return nil
	}
	if len(g.hits) >= len(r.Players()) {
		g.phase = "reveal"
		r.Timer(feedReveal)
	}
	return nil
}

func (g *bandeiras) firstOK() bool {
	return !slices.ContainsFunc(g.hits, func(h bdHit) bool { return h.OK })
}

func (g *bandeiras) Left(r *Room, _ *Player) {
	if len(r.Players()) < 1 {
		r.Finish()
	}
}

type bdView struct {
	Phase  string    `json:"phase"`
	N      int       `json:"n"`
	Total  int       `json:"total"`
	Opt    bdOptions `json:"opt"` // o celular que alimenta usa os mesmos filtros
	Q      *fedView  `json:"q,omitempty"`
	Answer string    `json:"answer,omitempty"` // so na revelacao
	Right  int       `json:"right"`            // -1 ate a revelacao
	Hits   []bdHit   `json:"hits"`
	Mine   *bdHit    `json:"mine,omitempty"`
}

func (g *bandeiras) View(_ *Room, p *Player) any {
	v := bdView{Phase: g.phase, N: g.n, Total: g.opt.Questions, Opt: g.opt, Q: g.q.view(), Right: -1, Hits: []bdHit{}}
	reveal := g.phase == "reveal"
	for _, h := range g.hits {
		if !reveal && g.opt.Mode == "escolha" {
			h.Pick, h.OK, h.Points = -1, false, 0 // ninguem ve o voto dos outros antes da hora
		}
		v.Hits = append(v.Hits, h)
	}
	if reveal {
		v.Answer, v.Right = g.q.Label, g.q.Right
		if len(g.q.Opts) == 0 {
			v.Right = -1
		}
	}
	if p != nil {
		if h := g.hit(p.ID); h != nil {
			c := *h
			if !reveal && g.opt.Mode == "escolha" {
				c.OK, c.Points = false, 0
			}
			v.Mine = &c
		}
	}
	return v
}
