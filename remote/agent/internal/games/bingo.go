package games

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Bingo: cada celular recebe uma cartela 5x5 so dele (B-I-N-G-O, 1 a 75, centro
// livre). O telao sorteia as bolas; quem fechar linha, coluna ou diagonal (ou a
// cartela cheia) aperta BINGO! e o agente confere. Bingo falso fica de castigo.
// Tematico: em vez de numeros, palavras ou emoji de uma lista.

const (
	bgFree    = -1
	bgPenalty = 3               // bolas de castigo depois de um bingo falso
	bgReveal  = 8 * time.Second // vencedor no telao antes do placar
	bgPoints  = 10              // quem faz o bingo
	bgMinPool = 30              // itens minimos no tematico
	bgMaxPool = 120
)

// bgEmoji e o baralho tematico embutido.
var bgEmoji = strings.Fields("🐶 🐱 🐭 🐰 🦊 🐻 🐼 🐨 🐯 🦁 🐮 🐷 🐸 🐵 🐔 🐧 🐦 🦆 🦉 🐴 🦄 🐝 🦋 🐌 🐞 🐢 🐍 🐙 🦀 🐠 🐳 🐘 🦒 🦓 🍎 🍌 🍇 🍓 🍉 🍍 🥕 🌽 🍕 🍔 🍟 🌭 🍿 🍩 🍪 🎂 🍫 ⚽ 🏀 🎸 🎈 🎁 🚗 🚀 ⛵ 🌈 ⭐ 🌙 ☀️ ⛄ 🔥 💎 👑 🎩 👻 🤖")

type bgOptions struct {
	Mode    string   `json:"mode"`    // linha | cheia
	Theme   string   `json:"theme"`   // "" = numeros; emoji | meu | web
	Seconds int      `json:"seconds"` // entre bolas; 0 = o anfitriao sorteia
	Mark    string   `json:"mark"`    // auto | manual
	Words   string   `json:"words"`
	Cards   []webCard `json:"cards,omitempty"`
}

type bgSheet struct {
	cells  [25]int // indice no baralho; bgFree = centro
	marked [25]bool
	block  int // bolas de castigo que faltam
}

type bingo struct {
	opt    bgOptions
	items  []string // "" = numeros (bola i vale i+1)
	order  []int    // ordem das bolas, ja embaralhada
	drawn  []int
	sheets map[string]*bgSheet
	phase  string // play | won
	winner string
	line   []int
	event  string
}

func bingoDef() Def {
	return Def{ID: "bingo", Name: "Bingo", Min: 1,
		About: "Cartela única no celular, globo no telão. Fechou a linha? Grite BINGO!",
		New: func(raw json.RawMessage) (Game, error) {
			o := bgOptions{Mode: "linha", Seconds: 8, Mark: "auto"}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if o.Mode != "cheia" {
				o.Mode = "linha"
			}
			if o.Mark != "manual" {
				o.Mark = "auto"
			}
			if o.Seconds != 0 {
				o.Seconds = min(max(o.Seconds, 3), 60)
			}
			g := &bingo{opt: o, sheets: map[string]*bgSheet{}}
			switch o.Theme {
			case "":
			case "emoji":
				g.items = slices.Clone(bgEmoji)
			case "meu", "web":
				var src []string
				if o.Theme == "meu" {
					src = strings.FieldsFunc(o.Words, func(r rune) bool { return r == '\n' || r == ',' || r == ';' })
				} else {
					for _, c := range webPool(o.Cards, maxWebCards) {
						src = append(src, c.Word)
					}
				}
				for _, w := range src {
					if w = tidy(w, 18); fold(w) != "" && !slices.ContainsFunc(g.items, func(x string) bool { return fold(x) == fold(w) }) {
						g.items = append(g.items, w)
					}
				}
				if len(g.items) > bgMaxPool {
					shuffleOf(g.items)
					g.items = g.items[:bgMaxPool]
				}
				if len(g.items) < bgMinPool {
					return nil, errors.New("o bingo temático precisa de pelo menos 30 itens diferentes")
				}
			default:
				return nil, errors.New("tema desconhecido")
			}
			n := 75
			if g.items != nil {
				n = len(g.items)
			}
			g.order = make([]int, n)
			for i := range g.order {
				g.order[i] = i
			}
			shuffleOf(g.order)
			return g, nil
		}}
}

func shuffleOf[T any](s []T) {
	for i := len(s) - 1; i > 0; i-- {
		j := pick(i + 1)
		s[i], s[j] = s[j], s[i]
	}
}

// newSheet monta uma cartela; numeros: a coluna c tem de 15c+1 a 15c+15.
func (g *bingo) newSheet() *bgSheet {
	s := &bgSheet{}
	if g.items == nil {
		for c := range 5 {
			col := make([]int, 15)
			for i := range col {
				col[i] = 15*c + i
			}
			shuffleOf(col)
			for row := range 5 {
				s.cells[row*5+c] = col[row]
			}
		}
	} else {
		all := make([]int, len(g.items))
		for i := range all {
			all[i] = i
		}
		shuffleOf(all)
		copy(s.cells[:], all[:25])
	}
	s.cells[12], s.marked[12] = bgFree, true
	return s
}

// sheet devolve a cartela de p (quem chega no meio ganha uma na hora). Cartelas
// iguais sao sorteadas de novo.
func (g *bingo) sheet(p *Player) *bgSheet {
	if s := g.sheets[p.ID]; s != nil {
		return s
	}
	var s *bgSheet
	for range 20 {
		s = g.newSheet()
		if !slices.ContainsFunc(slices.Collect(maps.Values(g.sheets)), func(x *bgSheet) bool { return x.cells == s.cells }) {
			break
		}
	}
	g.sheets[p.ID] = s
	return s
}

func (g *bingo) label(i int) string {
	if i == bgFree {
		return "★"
	}
	if g.items != nil {
		return g.items[i]
	}
	return strconv.Itoa(i + 1)
}

// ball: nome da bola para o telao ("B 7", "G 52" ou o item).
func (g *bingo) ball(i int) string {
	if g.items != nil {
		return g.items[i]
	}
	return string("BINGO"[i/15]) + " " + strconv.Itoa(i+1)
}

func (g *bingo) Start(r *Room) {
	g.phase = "play"
	for _, p := range r.Players() {
		g.sheet(p)
	}
	g.clock(r)
}

func (g *bingo) clock(r *Room) {
	if g.opt.Seconds > 0 && g.phase == "play" {
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	}
}

func (g *bingo) draw(r *Room) {
	if len(g.drawn) >= len(g.order) {
		g.event = "acabaram as bolas"
		r.Finish()
		return
	}
	b := g.order[len(g.drawn)]
	g.drawn = append(g.drawn, b)
	g.event = ""
	for _, s := range g.sheets {
		if s.block > 0 {
			s.block--
		}
	}
	g.clock(r)
}

func (g *bingo) Timeout(r *Room) {
	if g.phase == "won" {
		r.Finish()
		return
	}
	g.draw(r)
}

// lines sao as 12 linhas (5 linhas, 5 colunas, 2 diagonais).
var bgLines = func() (out [][]int) {
	for i := range 5 {
		var row, col []int
		for j := range 5 {
			row, col = append(row, i*5+j), append(col, j*5+i)
		}
		out = append(out, row, col)
	}
	return append(out, []int{0, 6, 12, 18, 24}, []int{4, 8, 12, 16, 20})
}()

// done: casa conta se saiu e (no manual) se a pessoa marcou.
func (g *bingo) done(s *bgSheet, i int) bool {
	c := s.cells[i]
	if c == bgFree {
		return true
	}
	return slices.Contains(g.drawn, c) && (g.opt.Mark == "auto" || s.marked[i])
}

// check devolve as casas do bingo valido (nil = nao tem).
func (g *bingo) check(s *bgSheet) []int {
	if g.opt.Mode == "cheia" {
		for i := range 25 {
			if !g.done(s, i) {
				return nil
			}
		}
		return []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24}
	}
	for _, l := range bgLines {
		if !slices.ContainsFunc(l, func(i int) bool { return !g.done(s, i) }) {
			return l
		}
	}
	return nil
}

func (g *bingo) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if g.phase != "play" {
		return nil
	}
	s := g.sheet(p)
	switch kind {
	case "draw":
		if g.opt.Seconds > 0 || !r.controls(p) {
			return errors.New("só o anfitrião sorteia")
		}
		g.draw(r)
	case "mark":
		var i int
		if json.Unmarshal(data, &i) != nil || i < 0 || i > 24 || i == 12 {
			return errors.New("casa inválida")
		}
		if !s.marked[i] && !slices.Contains(g.drawn, s.cells[i]) {
			return errors.New("esse ainda não saiu")
		}
		s.marked[i] = !s.marked[i]
	case "bingo":
		if s.block > 0 {
			return errors.New("de castigo: espere " + strconv.Itoa(s.block) + " bolas")
		}
		l := g.check(s)
		if l == nil {
			s.block = bgPenalty
			p.Score = max(p.Score-2, 0)
			g.event = p.Shown() + " gritou bingo falso!"
			return nil
		}
		g.phase, g.winner, g.line = "won", p.ID, l
		p.Score += bgPoints
		r.Timer(bgReveal)
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *bingo) Left(r *Room, _ *Player) {
	if len(r.Players()) == 0 {
		r.Finish()
	}
}

type bgCell struct {
	Label  string `json:"label"`
	Out    bool   `json:"out,omitempty"`    // ja saiu
	Marked bool   `json:"marked,omitempty"` // marcada (no auto, = saiu)
}

type bgView struct {
	Mode    string   `json:"mode"`
	Mark    string   `json:"mark"`
	Themed  bool     `json:"themed,omitempty"`
	Manual  bool     `json:"manual,omitempty"` // o anfitriao sorteia
	Phase   string   `json:"phase"`
	Last    string   `json:"last,omitempty"`
	History []string `json:"history"` // da mais nova para a mais velha
	Count   int      `json:"count"`
	Total   int      `json:"total"`
	Winner  string   `json:"winner,omitempty"`
	Event   string   `json:"event,omitempty"`
	Card    []bgCell `json:"card,omitempty"`  // so no celular de quem joga
	Ready   bool     `json:"ready,omitempty"` // a sua cartela ja tem bingo
	Block   int      `json:"block,omitempty"`
	Line    []int    `json:"line,omitempty"` // casas do bingo, na cartela de quem venceu
	WinCard []bgCell `json:"winCard,omitempty"`
}

func (g *bingo) cells(s *bgSheet) []bgCell {
	out := make([]bgCell, 25)
	for i, c := range s.cells {
		out[i] = bgCell{Label: g.label(c), Out: c == bgFree || slices.Contains(g.drawn, c)}
		out[i].Marked = c == bgFree || out[i].Out && (g.opt.Mark == "auto" || s.marked[i])
	}
	return out
}

func (g *bingo) View(_ *Room, p *Player) any {
	v := bgView{Mode: g.opt.Mode, Mark: g.opt.Mark, Themed: g.items != nil, Manual: g.opt.Seconds == 0, Phase: g.phase,
		Count: len(g.drawn), Total: len(g.order), Winner: g.winner, Event: g.event, History: []string{}}
	for i := len(g.drawn) - 1; i >= 0; i-- {
		v.History = append(v.History, g.ball(g.drawn[i]))
	}
	if len(v.History) > 0 {
		v.Last = v.History[0]
	}
	if p != nil {
		s := g.sheet(p)
		v.Card, v.Block, v.Ready = g.cells(s), s.block, g.check(s) != nil
	}
	if g.winner != "" {
		v.Line, v.WinCard = g.line, g.cells(g.sheets[g.winner])
	}
	return v
}
