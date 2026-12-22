package games

import (
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Jogo da velha: dois jogam pelo celular, o resto assiste no telao.
// Facil = 3x3 classico. Dificil = "ultimate": 9 tabuleiros pequenos dentro de um
// grande; a casa jogada manda o adversario para o tabuleiro pequeno de mesmo lugar.
// Vence quem fecha 3 tabuleiros pequenos em linha.

const vlPause = 5 * time.Second // resultado da rodada na tela

var lines = [8][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}

// winLine acha uma linha de X ou O; draw = 'D' nao conta.
func winLine(b [9]byte) (byte, []int) {
	for _, l := range lines {
		if v := b[l[0]]; (v == 'X' || v == 'O') && b[l[1]] == v && b[l[2]] == v {
			return v, l[:]
		}
	}
	return 0, nil
}

func full(b [9]byte) bool { return !slices.Contains(b[:], 0) }

type vlOptions struct {
	Mode   string `json:"mode"`   // facil | dificil
	Rounds int    `json:"rounds"` // partidas; quem comeca alterna
}

type velha struct {
	opt    vlOptions
	round  int
	phase  string // play | done
	x, o   string // ids dos dois jogadores
	turn   byte   // 'X' | 'O'
	cells  [9][9]byte
	small  [9]byte // dono de cada tabuleiro pequeno: X, O, D (velha) ou 0 (aberto)
	next   int     // tabuleiro onde se joga; -1 = qualquer
	last   [2]int
	winner byte // da rodada: X, O ou D
	line   []int
}

func velhaDef() Def {
	return Def{ID: "velha", Name: "Jogo da velha", Min: 2,
		About: "Dois jogam pelo celular e a sala assiste. No difícil, 9 tabuleiros num só.",
		New: func(raw json.RawMessage) (Game, error) {
			o := vlOptions{Mode: "facil", Rounds: 1}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if o.Mode != "dificil" {
				o.Mode = "facil"
			}
			o.Rounds = min(max(o.Rounds, 1), 5)
			return &velha{opt: o}, nil
		}}
}

func (g *velha) boards() int {
	if g.opt.Mode == "dificil" {
		return 9
	}
	return 1
}

func (g *velha) Start(r *Room) {
	ps := r.Players()
	g.x, g.o = ps[0].ID, ps[1].ID
	g.newRound()
}

func (g *velha) newRound() {
	g.round++
	if g.round > 1 { // quem comeca alterna
		g.x, g.o = g.o, g.x
	}
	g.phase, g.turn, g.cells, g.small, g.next, g.last, g.winner, g.line = "play", 'X', [9][9]byte{}, [9]byte{}, -1, [2]int{-1, -1}, 0, nil
	if g.boards() == 1 {
		g.next = 0
	}
}

func (g *velha) mark(id string) byte {
	switch id {
	case g.x:
		return 'X'
	case g.o:
		return 'O'
	}
	return 0
}

type vlMove struct {
	B int `json:"b"` // tabuleiro pequeno (0 no facil)
	C int `json:"c"` // casa
}

func (g *velha) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if kind != "play" || g.phase != "play" {
		return nil
	}
	m := g.mark(p.ID)
	if m == 0 {
		return errors.New("você está assistindo esta partida")
	}
	if m != g.turn {
		return errors.New("espere a sua vez")
	}
	var mv vlMove
	if json.Unmarshal(data, &mv) != nil || mv.B < 0 || mv.B >= g.boards() || mv.C < 0 || mv.C > 8 {
		return errors.New("jogada inválida")
	}
	return g.play(r, mv.B, mv.C)
}

// play aplica a jogada do jogador da vez.
func (g *velha) play(r *Room, b, c int) error {
	switch {
	case g.next >= 0 && b != g.next:
		return errors.New("jogue no tabuleiro destacado")
	case g.small[b] != 0:
		return errors.New("esse tabuleiro já fechou")
	case g.cells[b][c] != 0:
		return errors.New("essa casa já foi")
	}
	g.cells[b][c], g.last = g.turn, [2]int{b, c}
	if w, _ := winLine(g.cells[b]); w != 0 {
		g.small[b] = w
	} else if full(g.cells[b]) {
		g.small[b] = 'D'
	}
	if g.boards() == 1 {
		_, g.line = winLine(g.cells[0])
		if g.small[0] != 0 {
			g.end(r, g.small[0])
			return nil
		}
	} else {
		if w, l := winLine(g.small); w != 0 {
			g.line = l
			g.end(r, w)
			return nil
		}
		if full(g.small) {
			g.end(r, 'D')
			return nil
		}
		g.next = c
		if g.small[c] != 0 { // destino fechado: joga onde quiser
			g.next = -1
		}
	}
	g.turn = 'X' + 'O' - g.turn
	return nil
}

func (g *velha) end(r *Room, w byte) {
	g.phase, g.winner, g.next = "done", w, -1
	if w != 'D' {
		id := g.x
		if w == 'O' {
			id = g.o
		}
		for _, p := range r.Players() {
			if p.ID == id {
				p.Score++
			}
		}
	}
	r.Timer(vlPause)
}

func (g *velha) Timeout(r *Room) {
	if g.phase == "done" {
		if g.round >= g.opt.Rounds {
			r.Finish()
			return
		}
		g.newRound()
	}
}

// Left: se um dos dois sai, o outro vence a partida.
func (g *velha) Left(r *Room, p *Player) {
	if m := g.mark(p.ID); m != 0 {
		other := g.x
		if m == 'X' {
			other = g.o
		}
		for _, x := range r.Players() {
			if x.ID == other {
				x.Score++ // vale como a rodada ganha
			}
		}
		r.Finish()
	}
}

type vlView struct {
	Mode   string   `json:"mode"`
	Phase  string   `json:"phase"`
	Round  int      `json:"round"`
	Rounds int      `json:"rounds"`
	X      string   `json:"x"`
	O      string   `json:"o"`
	Turn   string   `json:"turn"`
	Cells  []string `json:"cells"` // um texto de 9 letras por tabuleiro ("." = vazia)
	Small  string   `json:"small"` // 9 letras: X, O, D ou "."
	Next   int      `json:"next"`
	Last   [2]int   `json:"last"`
	Winner string   `json:"winner,omitempty"`
	Line   []int    `json:"line,omitempty"`
}

func str(b [9]byte) string {
	out := make([]byte, 9)
	for i, v := range b {
		out[i] = v
		if v == 0 {
			out[i] = '.'
		}
	}
	return string(out)
}

func (g *velha) View(_ *Room, _ *Player) any {
	v := vlView{Mode: g.opt.Mode, Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, X: g.x, O: g.o,
		Turn: string(g.turn), Small: str(g.small), Next: g.next, Last: g.last, Line: g.line}
	for i := range g.boards() {
		v.Cells = append(v.Cells, str(g.cells[i]))
	}
	if g.winner != 0 {
		v.Winner = string(g.winner)
	}
	return v
}
