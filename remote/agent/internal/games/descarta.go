package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Descarta! (#108): jogo de descarte da familia do "oito maluco" (mecanica de
// dominio publico), com baralho e nomes proprios. Quatro naipes com forma e cor
// (Sol, Onda, Folha, Raio), numeros de 0 a 9 e cartas de acao: Pula, Inverte, +2,
// Coringa (troca o naipe) e Coringa +4. Jogue uma carta do mesmo naipe ou do mesmo
// simbolo; quem esvaziar a mao vence a rodada e leva os pontos das maos alheias.
// Com 1 carta, aperte "Ultima!": quem for pego sem avisar compra 2.
//
// Carta = naipe + simbolo: "s7", "oP" (Pula), "fI" (Inverte), "rD" (+2), "*W"
// (Coringa) e "*Q" (Coringa +4). A mao so vai ao celular do dono.

const (
	dsTurnFor   = 30 * time.Second
	dsRevealFor = 8 * time.Second
	dsCatchFor  = 5 * time.Second // janela para pegar quem nao disse "Ultima!"
	dsSuits     = "sofr"
	dsWild      = "*"
)

type dsOptions struct {
	Hand    int  `json:"hand"`
	Target  int  `json:"target"` // 0 = uma rodada so
	Stack   bool `json:"stack"`  // +2 sobre +2 (e +4 sobre +4)
	UntilOK bool `json:"untilOk"`
}

type descarta struct {
	opt     dsOptions
	phase   string // play | reveal
	round   int
	stock   []string
	pile    []string
	suit    string // naipe valendo
	hands   map[string][]string
	order   []string
	turn    int
	dir     int
	pending int  // cartas acumuladas de +2/+4 (com empilhar)
	drew    bool // quem esta na vez ja comprou
	called  map[string]bool
	exposed map[string]time.Time // com 1 carta sem avisar: pode ser pego ate este instante
	totals  map[string]int
	winner  string
	gained  int
	last    string
}

func dsSplit(c string) (suit, rank string) {
	if len(c) < 2 {
		return "", ""
	}
	return c[:1], c[1:]
}

func dsPoints(c string) int {
	switch _, r := dsSplit(c); r {
	case "W", "Q":
		return 50
	case "P", "I", "D":
		return 20
	default:
		return int(r[0] - '0')
	}
}

// dsDeck: por naipe um 0, dois de cada 1-9 e dois de cada acao; 4 coringas de cada tipo.
func dsDeck() []string {
	var d []string
	for _, s := range dsSuits {
		d = append(d, string(s)+"0")
		for _, r := range "123456789PID" {
			d = append(d, string(s)+string(r), string(s)+string(r))
		}
	}
	for range 4 {
		d = append(d, "*W", "*Q")
	}
	return d
}

func descartaDef() Def {
	return Def{ID: "descarta", Name: "Descarta!", Min: 2,
		About: "Jogo de cartas com baralho próprio: mesmo naipe ou mesmo símbolo, cartas de ação e “Última!”.",
		New: func(raw json.RawMessage) (Game, error) {
			o := dsOptions{Hand: 7, Target: 0}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Hand = min(max(o.Hand, 5), 10)
			if o.Target != 0 {
				o.Target = min(max(o.Target, 100), 1000)
			}
			return &descarta{opt: o, totals: map[string]int{}}, nil
		}}
}

func (g *descarta) Check(players int) error {
	if players > 10 {
		return errors.New("Descarta! vai até 10 jogadores")
	}
	return nil
}

func (g *descarta) Start(r *Room) { g.deal(r) }

func (g *descarta) deal(r *Room) {
	g.round++
	g.stock = dsDeck()
	shuffle(g.stock)
	g.hands, g.order, g.winner, g.gained, g.last = map[string][]string{}, nil, "", 0, ""
	g.called, g.exposed, g.pending, g.dir = map[string]bool{}, map[string]time.Time{}, 0, 1
	for _, p := range r.Players() {
		g.order = append(g.order, p.ID)
		g.hands[p.ID] = slices.Clone(g.stock[:g.opt.Hand])
		g.stock = g.stock[g.opt.Hand:]
	}
	// a primeira carta da mesa e sempre um numero
	i := slices.IndexFunc(g.stock, func(c string) bool { _, r := dsSplit(c); return r[0] >= '0' && r[0] <= '9' })
	g.pile = []string{g.stock[i]}
	g.stock = slices.Delete(g.stock, i, i+1)
	g.suit, _ = dsSplit(g.pile[0])
	g.phase = "play"
	g.turn = (g.round - 1) % len(g.order)
	g.startTurn(r)
}

func (g *descarta) current() string { return g.order[g.turn] }
func (g *descarta) top() string     { return g.pile[len(g.pile)-1] }

func (g *descarta) startTurn(r *Room) {
	g.drew = false
	r.Timer(dsTurnFor)
}

func (g *descarta) step(k int) {
	n := len(g.order)
	g.turn = ((g.turn+g.dir*k)%n + n) % n
}

func (g *descarta) playable(c string) bool {
	s, rk := dsSplit(c)
	_, tr := dsSplit(g.top())
	if g.pending > 0 { // so empilha o mesmo tipo
		return rk == tr && (rk == "D" || rk == "Q")
	}
	return s == dsWild || s == g.suit || rk == tr
}

func (g *descarta) draw() (string, bool) {
	if len(g.stock) == 0 && len(g.pile) > 1 {
		g.stock = slices.Clone(g.pile[:len(g.pile)-1])
		g.pile = g.pile[len(g.pile)-1:]
		shuffle(g.stock)
	}
	if len(g.stock) == 0 {
		return "", false
	}
	c := g.stock[0]
	g.stock = g.stock[1:]
	return c, true
}

func (g *descarta) give(id string, n int) {
	for range n {
		if c, ok := g.draw(); ok {
			g.hands[id] = append(g.hands[id], c)
		}
	}
	if len(g.hands[id]) > 1 {
		delete(g.called, id)
		delete(g.exposed, id)
	}
}

func (g *descarta) name(r *Room, id string) string {
	if p := r.byID(id); p != nil {
		return p.Shown()
	}
	return ""
}

var dsSuitName = map[string]string{"s": "Sol", "o": "Onda", "f": "Folha", "r": "Raio"}

func dsCardName(c string) string {
	s, rk := dsSplit(c)
	switch rk {
	case "W":
		return "Coringa"
	case "Q":
		return "Coringa +4"
	case "P":
		return "Pula " + dsSuitName[s]
	case "I":
		return "Inverte " + dsSuitName[s]
	case "D":
		return "+2 " + dsSuitName[s]
	}
	return rk + " " + dsSuitName[s]
}

// takePenalty: a pessoa da vez compra o acumulado e perde a vez.
func (g *descarta) takePenalty(r *Room, id string) {
	n := g.pending
	g.pending = 0
	g.give(id, n)
	g.last = g.name(r, id) + " comprou " + strconv.Itoa(n)
	g.step(1)
	g.startTurn(r)
}

func (g *descarta) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if g.phase != "play" {
		return nil
	}
	switch kind {
	case "ultima": // a qualquer hora, com 1 ou 2 cartas
		if len(g.hands[p.ID]) > 2 {
			return errors.New("só com 1 ou 2 cartas na mão")
		}
		g.called[p.ID] = true
		delete(g.exposed, p.ID)
		g.last = g.name(r, p.ID) + " gritou ÚLTIMA!"
		return nil
	case "catch": // pegar quem ficou com 1 carta sem avisar
		var id string
		if json.Unmarshal(data, &id) != nil || id == p.ID {
			return errors.New("escolha quem pegar")
		}
		until, ok := g.exposed[id]
		if !ok || len(g.hands[id]) != 1 || r.m.now().After(until) {
			return errors.New("não dá para pegar agora")
		}
		delete(g.exposed, id)
		g.give(id, 2)
		g.last = g.name(r, p.ID) + " pegou " + g.name(r, id) + ": +2!"
		return nil
	case "skip": // anfitriao: a pessoa da vez sumiu
		if !r.controls(p) {
			return errHostOnly
		}
		g.Timeout(r)
		return nil
	}
	id := g.current()
	if p.ID != id {
		return errors.New("espere a sua vez")
	}
	hand := g.hands[id]
	switch kind {
	case "play":
		var m struct{ Card, Suit string }
		if json.Unmarshal(data, &m) != nil {
			return errors.New("jogada inválida")
		}
		i := slices.Index(hand, m.Card)
		if i < 0 {
			return errors.New("essa carta não está na sua mão")
		}
		if !g.playable(m.Card) {
			if g.pending > 0 {
				return errors.New("compre as " + strconv.Itoa(g.pending) + " cartas ou empilhe")
			}
			return errors.New("tem que ser do mesmo naipe ou do mesmo símbolo")
		}
		s, rk := dsSplit(m.Card)
		if s == dsWild {
			if len(m.Suit) != 1 || !strings.Contains(dsSuits, m.Suit) {
				return errors.New("escolha o naipe")
			}
			s = m.Suit
		}
		g.hands[id] = slices.Delete(hand, i, i+1)
		g.pile = append(g.pile, m.Card)
		g.suit = s
		g.last = g.name(r, id) + " jogou " + dsCardName(m.Card)
		if rk == "W" || rk == "Q" {
			g.last += " e pediu " + dsSuitName[s]
		}
		left := len(g.hands[id])
		if left == 0 {
			g.win(r, p)
			return nil
		}
		if left == 1 && !g.called[id] {
			g.exposed[id] = r.m.now().Add(dsCatchFor)
		}
		if left > 1 {
			delete(g.called, id)
		}
		g.effect(r, rk)
	case "draw":
		if g.pending > 0 {
			g.takePenalty(r, id)
			return nil
		}
		if g.drew {
			return errors.New("você já comprou; jogue ou passe")
		}
		g.drew = true
		n := 0
		for {
			c, ok := g.draw()
			if !ok {
				break
			}
			g.hands[id] = append(g.hands[id], c)
			n++
			if !g.opt.UntilOK || g.playable(c) {
				break
			}
		}
		delete(g.called, id)
		delete(g.exposed, id)
		g.last = g.name(r, id) + " comprou " + strconv.Itoa(n)
	case "pass":
		if !g.drew {
			return errors.New("compre antes de passar")
		}
		g.last = g.name(r, id) + " passou"
		g.step(1)
		g.startTurn(r)
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

// effect aplica a carta jogada e passa a vez.
func (g *descarta) effect(r *Room, rk string) {
	switch rk {
	case "P":
		g.step(2)
	case "I":
		g.dir = -g.dir
		if len(g.order) == 2 {
			g.step(2)
		} else {
			g.step(1)
		}
	case "D", "Q":
		n := 2
		if rk == "Q" {
			n = 4
		}
		g.step(1)
		if g.opt.Stack {
			g.pending += n
			g.startTurn(r)
			return
		}
		g.pending = n
		g.takePenalty(r, g.current())
		return
	default:
		g.step(1)
	}
	g.startTurn(r)
}

func (g *descarta) win(r *Room, p *Player) {
	g.winner, g.phase = p.ID, "reveal"
	for id, h := range g.hands {
		if id != p.ID {
			for _, c := range h {
				g.gained += dsPoints(c)
			}
		}
	}
	g.gained = max(g.gained, 1)
	g.totals[p.ID] += g.gained
	p.Score += g.gained
	g.last = p.Shown() + " descartou tudo!"
	r.Timer(dsRevealFor)
}

func (g *descarta) Timeout(r *Room) {
	if g.phase == "reveal" {
		if g.opt.Target == 0 || g.totals[g.winner] >= g.opt.Target {
			r.Finish()
			return
		}
		g.deal(r)
		return
	}
	id := g.current()
	if g.pending > 0 {
		g.takePenalty(r, id)
		return
	}
	if !g.drew {
		g.give(id, 1)
	}
	g.last = g.name(r, id) + " perdeu a vez"
	g.step(1)
	g.startTurn(r)
}

func (g *descarta) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	i := slices.Index(g.order, p.ID)
	if i < 0 {
		return
	}
	g.stock = append(g.stock, g.hands[p.ID]...)
	shuffle(g.stock)
	delete(g.hands, p.ID)
	wasTurn := i == g.turn
	g.order = slices.Delete(g.order, i, i+1)
	if i < g.turn {
		g.turn--
	}
	g.turn %= len(g.order)
	if wasTurn && g.phase == "play" {
		g.startTurn(r)
	}
}

type dsSeat struct {
	ID     string `json:"id"`
	Cards  int    `json:"cards"`
	Called bool   `json:"called,omitempty"`
	Open   bool   `json:"open,omitempty"` // da para pegar agora
	Total  int    `json:"total"`
}

type dsView struct {
	Phase    string   `json:"phase"`
	Round    int      `json:"round"`
	Target   int      `json:"target"`
	Top      string   `json:"top"`
	Suit     string   `json:"suit"`
	Stock    int      `json:"stock"`
	Turn     string   `json:"turn"`
	Dir      int      `json:"dir"`
	Pending  int      `json:"pending,omitempty"`
	Drew     bool     `json:"drew"`
	Stack    bool     `json:"stack,omitempty"`
	Seats    []dsSeat `json:"seats"`
	Last     string   `json:"last,omitempty"`
	Hand     []string `json:"hand,omitempty"`
	Playable []string `json:"playable,omitempty"`
	Winner   string   `json:"winner,omitempty"`
	Gained   int      `json:"gained,omitempty"`
}

func (g *descarta) View(r *Room, p *Player) any {
	v := dsView{Phase: g.phase, Round: g.round, Target: g.opt.Target, Top: g.top(), Suit: g.suit, Stock: len(g.stock),
		Turn: g.current(), Dir: g.dir, Pending: g.pending, Drew: g.drew, Stack: g.opt.Stack, Last: g.last, Winner: g.winner, Gained: g.gained}
	now := r.m.now()
	for _, id := range g.order {
		t, ok := g.exposed[id]
		v.Seats = append(v.Seats, dsSeat{id, len(g.hands[id]), g.called[id], ok && !now.After(t) && len(g.hands[id]) == 1, g.totals[id]})
	}
	if p != nil {
		v.Hand = slices.Clone(g.hands[p.ID])
		if g.phase == "play" && p.ID == g.current() {
			for _, c := range v.Hand {
				if g.playable(c) && !slices.Contains(v.Playable, c) {
					v.Playable = append(v.Playable, c)
				}
			}
		}
	}
	return v
}
