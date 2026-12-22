package games

import (
	"encoding/json"
	"slices"
	"testing"
)

func vlGame(t *testing.T, options string) (*clock, *velha, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", velhaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p), guest(t, r, "bia"), guest(t, r, "caio")}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"velha","options":` + options + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r.game.(*velha), ph, tv
}

func (x *phone) vl(t *testing.T) (v vlView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado novo: %+v", s)
	}
	return
}

func TestVelhaFacilVitoriaETurnos(t *testing.T) {
	c, _, ph, tv := vlGame(t, `{"mode":"facil","rounds":2}`)
	ana, bia, caio := ph[0], ph[1], ph[2]
	caio.refused(t, "play", vlMove{0, 0}) // so assiste
	bia.refused(t, "play", vlMove{0, 0})  // ana (X) comeca
	ana.refused(t, "play", vlMove{0, 9})
	for _, m := range []struct {
		x *phone
		c int
	}{{ana, 0}, {bia, 3}, {ana, 1}, {bia, 4}} {
		m.x.act("play", vlMove{0, m.c})
	}
	ana.refused(t, "play", vlMove{0, 3}) // casa ocupada
	ana.act("play", vlMove{0, 2})
	v := tv.vl(t)
	if v.Phase != "done" || v.Winner != "X" || !slices.Equal(v.Line, []int{0, 1, 2}) || v.Cells[0] != "XXXOO...." {
		t.Fatalf("vitoria: %+v", v)
	}
	if !slices.Equal(scores(ph), []int{1, 0, 0}) {
		t.Fatalf("pontos: %v", scores(ph))
	}
	c.advance(vlPause)
	if v = tv.vl(t); v.Round != 2 || v.X != bia.p.ID || v.Cells[0] != "........." {
		t.Fatalf("2a rodada: quem comeca alterna: %+v", v)
	}
	// velha: X O X / X O O / O X X
	for i, cell := range []int{0, 1, 2, 4, 3, 5, 7, 6, 8} {
		[]*phone{bia, ana}[i%2].act("play", vlMove{0, cell})
	}
	if v = tv.vl(t); v.Winner != "D" {
		t.Fatalf("empate: %+v", v)
	}
	c.advance(vlPause)
	if s, _ := tv.last(); s.Phase != over || !slices.Equal(s.Winners, []string{ana.p.ID}) {
		t.Fatalf("fim: %+v", s)
	}
}

func TestVelhaUltimateTabuleiroDeDestino(t *testing.T) {
	_, g, ph, tv := vlGame(t, `{"mode":"dificil"}`)
	ana, bia := ph[0], ph[1]
	ana.act("play", vlMove{4, 2}) // manda a bia para o tabuleiro 2
	if v := tv.vl(t); v.Next != 2 || v.Turn != "O" || len(v.Cells) != 9 {
		t.Fatalf("destino: %+v", v)
	}
	bia.refused(t, "play", vlMove{3, 0})
	bia.act("play", vlMove{2, 4})
	if g.next != 4 {
		t.Fatalf("next = %d", g.next)
	}
	ana.refused(t, "play", vlMove{4, 2}) // ocupada

	// tabuleiro fechado como destino libera qualquer um
	g.small[5] = 'X'
	ana.act("play", vlMove{4, 5})
	if v := tv.vl(t); v.Next != -1 {
		t.Fatalf("destino fechado: %+v", v)
	}
	bia.refused(t, "play", vlMove{5, 0}) // mas nao no fechado
	bia.act("play", vlMove{0, 0})

	// vence quem fecha 3 tabuleiros pequenos em linha
	g.small = [9]byte{'X', 'X', 0, 'O', 'O', 'X', 0, 0, 0}
	g.cells[2] = [9]byte{'X', 'X'}
	g.next, g.turn = 2, 'X'
	ana.act("play", vlMove{2, 2})
	v := tv.vl(t)
	if v.Winner != "X" || v.Small[:3] != "XXX" || !slices.Equal(v.Line, []int{0, 1, 2}) {
		t.Fatalf("vitoria ultimate: %+v", v)
	}

	// empate quando todos fecham sem linha
	g.phase, g.winner = "play", 0
	g.small = [9]byte{'X', 'O', 'X', 'X', 'O', 'O', 'O', 'X', 0}
	g.cells[8] = [9]byte{'X', 'O', 'X', 'X', 'O', 'O', 'O', 'X'}
	g.next, g.turn = 8, 'O'
	bia.act("play", vlMove{8, 8})
	if v = tv.vl(t); v.Winner != "D" || v.Small != "XOXXOOOXD" {
		t.Fatalf("empate ultimate: %+v", v)
	}
}

func TestVelhaJogadorSaiEOutroVence(t *testing.T) {
	_, _, ph, tv := vlGame(t, `{}`)
	ph[1].send(`{"type":"leave"}`)
	if s, _ := tv.last(); s.Phase != over || !slices.Equal(s.Winners, []string{ph[0].p.ID}) {
		t.Fatalf("%+v", s)
	}
}
