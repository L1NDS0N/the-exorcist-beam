package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Oito maluco: baralho de 52 cartas. Cada um recebe 5 (7 se forem 2). Na sua vez,
// jogue uma carta do mesmo naipe ou do mesmo valor da carta da mesa; o 8 vale
// sempre e quem joga escolhe o naipe. Sem jogada, compre uma: se servir, pode
// jogar; senao, passa. Quem esvaziar a mao primeiro vence a rodada e ganha os
// pontos das cartas que sobraram com os outros (8 = 50, figuras = 10, A = 1).
// A mao so vai ao celular do dono; o telao ve a mesa e quantas cartas cada um tem.

const (
	oitoTurnFor   = 30 * time.Second
	oitoRevealFor = 6 * time.Second
	oitoSuits     = "♠♥♦♣"
)

var oitoRanks = []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}

// Carta: valor + naipe, ex. "10♥", "Q♠".
func oitoSplit(c string) (rank, suit string) {
	for _, s := range oitoSuits {
		if strings.HasSuffix(c, string(s)) {
			return strings.TrimSuffix(c, string(s)), string(s)
		}
	}
	return c, ""
}

func oitoPoints(c string) int {
	switch r, _ := oitoSplit(c); r {
	case "8":
		return 50
	case "J", "Q", "K", "10":
		return 10
	case "A":
		return 1
	default:
		return int(r[0] - '0')
	}
}

func oitoDeck() []string {
	var d []string
	for _, s := range oitoSuits {
		for _, r := range oitoRanks {
			d = append(d, r+string(s))
		}
	}
	return d
}

func shuffle(d []string) {
	for i := len(d) - 1; i > 0; i-- {
		j := pick(i + 1)
		d[i], d[j] = d[j], d[i]
	}
}

type oitoOptions struct {
	Rounds int `json:"rounds"`
}

type oito struct {
	opt    oitoOptions
	phase  string // play | reveal
	round  int
	stock  []string
	pile   []string // descarte; o ultimo e o da mesa
	suit   string   // naipe valendo (muda com o 8)
	hands  map[string][]string
	order  []string // ordem do rodizio
	turn   int
	drew   bool // quem esta na vez ja comprou
	winner string
	gained int
	last   string // ultima acao, para o telao
}

func oitoDef() Def {
	return Def{ID: "oito", Name: "Oito maluco", Min: 2,
		About: "Jogo de cartas: a mão fica no seu celular e a mesa no telão. O 8 troca o naipe.",
		New: func(raw json.RawMessage) (Game, error) {
			o := oitoOptions{Rounds: 1}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Rounds = min(max(o.Rounds, 1), 5)
			return &oito{opt: o}, nil
		}}
}

func (g *oito) Check(players int) error {
	if players > 8 {
		return errors.New("Oito maluco vai até 8 jogadores")
	}
	return nil
}

func (g *oito) Start(r *Room) { g.deal(r) }

func (g *oito) deal(r *Room) {
	if g.round >= g.opt.Rounds {
		r.Finish()
		return
	}
	g.round++
	g.stock = oitoDeck()
	shuffle(g.stock)
	g.hands, g.order, g.winner, g.gained, g.last = map[string][]string{}, nil, "", 0, ""
	n := 5
	if len(r.Players()) == 2 {
		n = 7
	}
	for _, p := range r.Players() {
		g.order = append(g.order, p.ID)
		g.hands[p.ID] = slices.Clone(g.stock[:n])
		g.stock = g.stock[n:]
	}
	// a carta da mesa nunca comeca sendo um 8
	i := slices.IndexFunc(g.stock, func(c string) bool { r, _ := oitoSplit(c); return r != "8" })
	g.pile = []string{g.stock[i]}
	g.stock = slices.Delete(g.stock, i, i+1)
	_, g.suit = oitoSplit(g.pile[0])
	g.phase = "play"
	g.turn = (g.round - 1) % len(g.order) // quem comeca roda a cada rodada
	g.startTurn(r)
}

func (g *oito) current() string { return g.order[g.turn] }

func (g *oito) startTurn(r *Room) {
	g.drew = false
	r.Timer(oitoTurnFor)
}

func (g *oito) advance(r *Room) {
	g.turn = (g.turn + 1) % len(g.order)
	g.startTurn(r)
}

func (g *oito) top() string { return g.pile[len(g.pile)-1] }

func (g *oito) playable(c string) bool {
	rank, suit := oitoSplit(c)
	tr, _ := oitoSplit(g.top())
	return rank == "8" || suit == g.suit || rank == tr
}

// draw tira uma carta; se o monte acabou, embaralha o descarte (menos a da mesa).
func (g *oito) draw() (string, bool) {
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

func (g *oito) name(r *Room, id string) string {
	if p := r.byID(id); p != nil {
		return p.Shown()
	}
	return ""
}

func (g *oito) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if g.phase != "play" {
		return nil
	}
	if p.ID != g.current() {
		return errors.New("espere a sua vez")
	}
	hand := g.hands[p.ID]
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
			return errors.New("tem que ser do mesmo naipe ou do mesmo valor (ou um 8)")
		}
		rank, suit := oitoSplit(m.Card)
		if rank == "8" {
			if len(m.Suit) == 0 || !strings.Contains(oitoSuits, m.Suit) || len([]rune(m.Suit)) != 1 {
				return errors.New("escolha o naipe")
			}
			suit = m.Suit
		}
		g.hands[p.ID] = slices.Delete(hand, i, i+1)
		g.pile = append(g.pile, m.Card)
		g.suit = suit
		g.last = g.name(r, p.ID) + " jogou " + m.Card
		if rank == "8" {
			g.last += " e pediu " + suit
		}
		if len(g.hands[p.ID]) == 0 {
			g.win(r, p)
			return nil
		}
		g.advance(r)
	case "draw":
		if g.drew {
			return errors.New("você já comprou; jogue ou passe")
		}
		c, ok := g.draw()
		g.drew = true
		if ok {
			g.hands[p.ID] = append(hand, c)
			g.last = g.name(r, p.ID) + " comprou"
		} else {
			g.last = g.name(r, p.ID) + " não tinha o que comprar"
		}
	case "pass":
		if !g.drew {
			return errors.New("compre uma carta antes de passar")
		}
		g.last = g.name(r, p.ID) + " passou"
		g.advance(r)
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *oito) win(r *Room, p *Player) {
	g.winner, g.phase = p.ID, "reveal"
	for id, h := range g.hands {
		if id != p.ID {
			for _, c := range h {
				g.gained += oitoPoints(c)
			}
		}
	}
	g.gained = max(g.gained, 1)
	p.Score += g.gained
	r.Timer(oitoRevealFor)
}

// Timeout: na vez, compra (se ainda nao comprou) e passa; no resultado, nova rodada.
func (g *oito) Timeout(r *Room) {
	if g.phase == "reveal" {
		g.deal(r)
		return
	}
	id := g.current()
	if !g.drew {
		if c, ok := g.draw(); ok {
			g.hands[id] = append(g.hands[id], c)
		}
	}
	g.last = g.name(r, id) + " perdeu a vez"
	g.advance(r)
}

func (g *oito) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	i := slices.Index(g.order, p.ID)
	if i < 0 {
		return
	}
	g.stock = append(g.stock, g.hands[p.ID]...) // as cartas voltam para o monte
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

type oitoSeat struct {
	ID    string `json:"id"`
	Cards int    `json:"cards"`
}

type oitoView struct {
	Phase    string     `json:"phase"`
	Round    int        `json:"round"`
	Rounds   int        `json:"rounds"`
	Top      string     `json:"top"`
	Suit     string     `json:"suit"`
	Stock    int        `json:"stock"`
	Turn     string     `json:"turn"`
	Drew     bool       `json:"drew"`
	Seats    []oitoSeat `json:"seats"`
	Last     string     `json:"last,omitempty"`
	Hand     []string   `json:"hand,omitempty"`     // so do proprio celular
	Playable []string   `json:"playable,omitempty"` // cartas da mao que servem agora
	Winner   string     `json:"winner,omitempty"`
	Gained   int        `json:"gained,omitempty"`
}

func (g *oito) View(_ *Room, p *Player) any {
	v := oitoView{Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Top: g.top(), Suit: g.suit, Stock: len(g.stock),
		Turn: g.current(), Drew: g.drew, Last: g.last, Winner: g.winner, Gained: g.gained}
	for _, id := range g.order {
		v.Seats = append(v.Seats, oitoSeat{id, len(g.hands[id])})
	}
	if p != nil {
		v.Hand = slices.Clone(g.hands[p.ID])
		if g.phase == "play" && p.ID == g.current() {
			for _, c := range v.Hand {
				if g.playable(c) {
					v.Playable = append(v.Playable, c)
				}
			}
		}
	}
	return v
}
