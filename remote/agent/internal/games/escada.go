package games

import (
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Escada Assombrada: perguntas de 4 opcoes numa escada de premios (em "mil
// ectoplasmas"). Cada degrau e mais dificil. Errou, caiu: fica com o ultimo patamar
// seguro. Da para parar e levar o que ja ganhou. Ajudas (uma vez cada): pular,
// eliminar 2 e consultar a sala (quem nao esta respondendo vota). Modos: "todos"
// (todo mundo responde junto) e "vez" (um de cada vez na cadeira; o resto palpita).

var (
	escPrize = []int{1, 2, 3, 5, 10, 20, 50, 100, 200, 300, 500, 1000}
	escLevel = []int{1, 1, 2, 2, 3, 3, 3, 4, 4, 4, 5, 5}
	escSafe  = []int{4, 8} // degraus que viram patamar seguro
)

const escLives = "pular,eliminar,sala"

type escOptions struct {
	Seconds    int      `json:"seconds"`
	Mode       string   `json:"mode"`       // todos | vez
	Categories []string `json:"categories"` // vazio = todas (filtro do celular)
}

type escPlayer struct {
	Out     bool            `json:"out"`
	Prize   int             `json:"prize"`
	Used    map[string]bool `json:"used"`
	Pick    int             `json:"-"` // -1 = ainda nao
	Skip    bool            `json:"-"`
	Cut     []int           `json:"-"` // opcoes eliminadas para ele
	Sala    bool            `json:"-"`
	Done    bool            `json:"done"` // chegou ao topo
	Climbed int             `json:"climbed"`
}

type escada struct {
	opt    escOptions
	phase  string // load | ask | reveal
	n      int
	step   int // degraus ja subidos (0..12) por quem esta respondendo
	q      fedQ
	seat   int // modo vez: indice em order
	order  []string
	ps     map[string]*escPlayer
	votes  map[string]int // palpites de quem nao responde
	result map[string]string
}

func escadaDef() Def {
	return Def{ID: "escada", Name: "Escada Assombrada", Min: 1,
		About: "Suba a escada de prêmios respondendo perguntas de 4 opções. Errou, caiu! Ajudas: pular, eliminar 2 e consultar a sala.",
		New: func(raw json.RawMessage) (Game, error) {
			o := escOptions{Seconds: 30, Mode: "todos"}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if o.Mode != "vez" {
				o.Mode = "todos"
			}
			if len(o.Categories) > 20 {
				o.Categories = o.Categories[:20]
			}
			o.Seconds = min(max(o.Seconds, 10), 90)
			return &escada{opt: o}, nil
		}}
}

func (g *escada) Start(r *Room) {
	g.ps = map[string]*escPlayer{}
	for _, p := range r.Players() {
		g.ps[p.ID] = &escPlayer{Used: map[string]bool{}, Pick: -1}
		g.order = append(g.order, p.ID)
	}
	g.next(r)
}

func (g *escada) player(id string) *escPlayer {
	if e, ok := g.ps[id]; ok {
		return e
	}
	e := &escPlayer{Used: map[string]bool{}, Pick: -1, Out: true} // entrou no meio: so palpita
	g.ps[id] = e
	return e
}

// playing diz se id esta respondendo esta pergunta.
func (g *escada) playing(id string) bool {
	e := g.ps[id]
	if e == nil || e.Out || e.Done {
		return false
	}
	return g.opt.Mode == "todos" || (g.seat < len(g.order) && g.order[g.seat] == id)
}

func (g *escada) contestants(r *Room) []*Player {
	return slices.DeleteFunc(slices.Clone(r.Players()), func(p *Player) bool { return !g.playing(p.ID) })
}

func (g *escada) next(r *Room) {
	if len(g.contestants(r)) == 0 {
		if g.opt.Mode == "vez" {
			for g.seat++; g.seat < len(g.order); g.seat++ {
				if e := g.ps[g.order[g.seat]]; e != nil && r.byID(g.order[g.seat]) != nil {
					g.step = 0
					break
				}
			}
		}
		if len(g.contestants(r)) == 0 {
			r.Finish()
			return
		}
	}
	g.n++
	g.phase, g.q, g.votes, g.result = "load", fedQ{}, map[string]int{}, map[string]string{}
	for _, e := range g.ps {
		e.Pick, e.Skip, e.Cut, e.Sala = -1, false, nil, false
	}
	r.Timer(feedWait)
}

func safePrize(step int) int {
	best := 0
	for _, s := range escSafe {
		if step >= s {
			best = escPrize[s-1]
		}
	}
	return best
}

func (g *escada) out(p *Player, e *escPlayer, prize int, why string) {
	e.Out, e.Prize = true, prize
	p.Score = prize
	g.result[p.ID] = why
}

// reveal fecha a pergunta: quem acertou (ou pulou) sobe, quem errou cai.
func (g *escada) reveal(r *Room) {
	g.phase = "reveal"
	climbed := false
	for _, p := range g.contestants(r) {
		e := g.ps[p.ID]
		switch {
		case e.Skip || e.Pick == g.q.Right:
			climbed = true
			g.result[p.ID] = "sobe"
			if e.Skip {
				g.result[p.ID] = "pulou"
			}
		default:
			why := "errou"
			if e.Pick < 0 {
				why = "tempo"
			}
			g.out(p, e, safePrize(g.step), why)
		}
	}
	if climbed {
		g.step++
		for _, p := range g.contestants(r) {
			e := g.ps[p.ID]
			e.Climbed, e.Prize = g.step, escPrize[g.step-1]
			p.Score = e.Prize
			if g.step == len(escPrize) {
				e.Done = true
				g.result[p.ID] = "topo"
			}
		}
	}
	r.Timer(feedReveal)
}

func (g *escada) Timeout(r *Room) {
	switch g.phase {
	case "load":
		r.Finish()
	case "ask":
		g.reveal(r)
	default:
		g.next(r)
	}
}

func (g *escada) allIn(r *Room) bool {
	for _, p := range g.contestants(r) {
		if e := g.ps[p.ID]; e.Pick < 0 && !e.Skip {
			return false
		}
	}
	return true
}

func (g *escada) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if kind == "feed" && g.phase == "load" {
		in, q, err := parseFeed(data, true)
		if err != nil || in.N != g.n || !r.fresh(q.ID) {
			return nil
		}
		g.q, g.phase = q, "ask"
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
		return nil
	}
	if g.phase != "ask" {
		return nil
	}
	e := g.player(p.ID)
	if !g.playing(p.ID) {
		if kind == "vote" {
			var i int
			if json.Unmarshal(data, &i) == nil && i >= 0 && i < 4 {
				g.votes[p.ID] = i
			}
		}
		return nil
	}
	if e.Pick >= 0 || e.Skip {
		return errors.New("você já respondeu")
	}
	switch kind {
	case "pick":
		var i int
		if json.Unmarshal(data, &i) != nil || i < 0 || i > 3 || slices.Contains(e.Cut, i) {
			return nil
		}
		e.Pick = i
	case "stop": // para e leva o que ja ganhou
		prize := 0
		if g.step > 0 {
			prize = escPrize[g.step-1]
		}
		g.out(p, e, prize, "parou")
	case "life":
		var l string
		_ = json.Unmarshal(data, &l)
		if e.Used[l] {
			return errors.New("essa ajuda já foi usada")
		}
		switch l {
		case "pular":
			e.Skip = true
		case "eliminar":
			for _, i := range []int{0, 1, 2, 3} {
				if i != g.q.Right && len(e.Cut) < 2 && pick(2) == 0 {
					e.Cut = append(e.Cut, i)
				}
			}
			for i := 3; len(e.Cut) < 2; i-- { // completa se o sorteio deixou faltando
				if i != g.q.Right && !slices.Contains(e.Cut, i) {
					e.Cut = append(e.Cut, i)
				}
			}
		case "sala":
			e.Sala = true
		default:
			return nil
		}
		e.Used[l] = true
		if !e.Skip {
			return nil
		}
	default:
		return nil
	}
	if g.allIn(r) {
		g.reveal(r)
	}
	return nil
}

func (g *escada) Left(r *Room, _ *Player) {
	if g.phase == "ask" && g.allIn(r) {
		g.reveal(r)
	}
}

// tally conta os palpites da sala (e as respostas dos outros, no modo todos).
func (g *escada) tally(except string) [4]int {
	var t [4]int
	for id, v := range g.votes {
		if id != except {
			t[v]++
		}
	}
	for id, e := range g.ps {
		if id != except && e.Pick >= 0 && g.playing(id) {
			t[e.Pick]++
		}
	}
	return t
}

type escRow struct {
	ID       string `json:"id"`
	Playing  bool   `json:"playing"`
	Answered bool   `json:"answered"`
	*escPlayer
	Result string `json:"result,omitempty"`
}

type escView struct {
	Phase  string     `json:"phase"`
	N      int        `json:"n"`
	Step   int        `json:"step"`
	Level  int        `json:"level"` // dificuldade pedida ao banco (1-5)
	Prizes []int      `json:"prizes"`
	Safe   []int      `json:"safe"`
	Opt    escOptions `json:"opt"`
	Seat   string     `json:"seat,omitempty"`
	Q      *fedView   `json:"q,omitempty"`
	Right  int        `json:"right"`
	Answer string     `json:"answer,omitempty"`
	Rows   []escRow   `json:"rows"`
	Votes  *[4]int    `json:"votes,omitempty"` // revelacao (telao) ou quem pediu a sala
	// Do celular de quem ve:
	Playing bool            `json:"playing"`
	Pick    int             `json:"pick"`
	Skip    bool            `json:"skip"`
	Cut     []int           `json:"cut"`
	Used    map[string]bool `json:"used"`
	Vote    int             `json:"vote"`
}

func (g *escada) View(r *Room, p *Player) any {
	v := escView{Phase: g.phase, N: g.n, Step: g.step, Level: escLevel[min(g.step, len(escLevel)-1)], Prizes: escPrize, Safe: escSafe,
		Opt: g.opt, Q: g.q.view(), Right: -1, Pick: -1, Vote: -1, Cut: []int{}, Used: map[string]bool{}}
	if g.opt.Mode == "vez" && g.seat < len(g.order) {
		v.Seat = g.order[g.seat]
	}
	for _, pl := range r.Players() {
		e := g.player(pl.ID)
		v.Rows = append(v.Rows, escRow{pl.ID, g.playing(pl.ID), e.Pick >= 0 || e.Skip, e, g.result[pl.ID]})
	}
	if g.phase == "reveal" {
		v.Right, v.Answer = g.q.Right, g.q.Label
		t := g.tally("")
		v.Votes = &t
	}
	if p != nil {
		e := g.player(p.ID)
		v.Playing, v.Pick, v.Skip, v.Used = g.playing(p.ID), e.Pick, e.Skip, e.Used
		if e.Cut != nil {
			v.Cut = e.Cut
		}
		if x, ok := g.votes[p.ID]; ok {
			v.Vote = x
		}
		if e.Sala && g.phase == "ask" {
			t := g.tally(p.ID)
			v.Votes = &t
		}
	}
	return v
}
