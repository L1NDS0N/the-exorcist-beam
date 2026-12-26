package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func (x *phone) dsv(t *testing.T) (v dsView) {
	t.Helper()
	x.r.mu.Lock()
	b, _ := json.Marshal(x.r.snapshotLocked(x.p).View)
	x.r.mu.Unlock()
	x.last()
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado: %s", b)
	}
	return
}

func dsGame(t *testing.T, n int, opts string) (*clock, *descarta, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", descartaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, nick := range []string{"bia", "caio", "dani"}[:n-1] {
		ph = append(ph, guest(t, r, nick))
	}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"descarta","options":` + opts + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r.game.(*descarta), ph, tv
}

func TestDescartaBaralhoEDistribuicao(t *testing.T) {
	d := dsDeck()
	if len(d) != 108 {
		t.Fatalf("baralho: %d", len(d))
	}
	_, g, ph, tv := dsGame(t, 3, `{"hand":7}`)
	v := tv.dsv(t)
	if len(v.Hand) != 0 || len(v.Seats) != 3 || v.Seats[0].Cards != 7 || v.Stock != 108-21-1 {
		t.Fatalf("telao: %+v", v)
	}
	if _, rk := dsSplit(v.Top); rk[0] < '0' || rk[0] > '9' {
		t.Fatalf("mesa comeca com numero: %s", v.Top)
	}
	if h := ph[1].dsv(t).Hand; !slices.Equal(h, g.hands[ph[1].p.ID]) {
		t.Fatalf("mao: %v", h)
	}
	for c, n := range map[string]int{"s7": 7, "o0": 0, "fP": 20, "rD": 20, "*W": 50, "*Q": 50} {
		if dsPoints(c) != n {
			t.Errorf("%s = %d", c, dsPoints(c))
		}
	}
}

func TestDescartaLegalidadeEAcoes(t *testing.T) {
	_, g, ph, tv := dsGame(t, 3, `{}`)
	ana, bia, caio := ph[0], ph[1], ph[2]
	g.turn = 0
	g.pile, g.suit = []string{"o5"}, "o"
	g.hands[ana.p.ID] = []string{"s5", "f9", "oP", "*W", "rI"}
	g.hands[bia.p.ID] = []string{"o1", "o2", "oD"}
	g.hands[caio.p.ID] = []string{"s1", "s2", "s3"}
	g.stock = []string{"f1", "f2", "f3", "f4", "f5", "f6"}

	bia.refused(t, "play", map[string]string{"card": "o1"})
	ana.refused(t, "play", map[string]string{"card": "f9"})
	ana.refused(t, "pass", nil)
	if v := ana.dsv(t); !slices.Equal(v.Playable, []string{"s5", "oP", "*W"}) {
		t.Fatalf("jogaveis: %v", v.Playable)
	}
	ana.ok(t, "play", map[string]string{"card": "oP"}) // pula a bia
	if g.current() != caio.p.ID {
		t.Fatalf("pula: %s", g.current())
	}
	caio.ok(t, "draw", nil)
	caio.ok(t, "pass", nil)
	ana.refused(t, "play", map[string]string{"card": "*W"}) // sem naipe
	ana.ok(t, "play", map[string]string{"card": "*W", "suit": "r"})
	if g.suit != "r" || g.current() != bia.p.ID {
		t.Fatalf("coringa: %s %s", g.suit, g.current())
	}
	bia.ok(t, "draw", nil)
	bia.ok(t, "pass", nil)
	caio.ok(t, "draw", nil)
	caio.ok(t, "pass", nil)
	ana.ok(t, "play", map[string]string{"card": "rI"}) // inverte: volta para caio
	if g.dir != -1 || g.current() != caio.p.ID {
		t.Fatalf("inverte: %d %s", g.dir, g.current())
	}
	// +2 sem empilhar: o proximo compra e perde a vez
	g.pile, g.suit = []string{"o3"}, "o"
	g.turn = 1 // bia; sentido -1 => proximo e ana
	before := len(g.hands[ana.p.ID])
	bia.ok(t, "play", map[string]string{"card": "oD"})
	if len(g.hands[ana.p.ID]) != before+2 || g.current() != caio.p.ID {
		t.Fatalf("+2: %d %s", len(g.hands[ana.p.ID]), g.current())
	}
	if v := tv.dsv(t); !strings.Contains(v.Last, "comprou 2") {
		t.Fatalf("aviso: %s", v.Last)
	}
}

func TestDescartaEmpilhar(t *testing.T) {
	_, g, ph, _ := dsGame(t, 3, `{"stack":true}`)
	ana, bia, caio := ph[0], ph[1], ph[2]
	g.turn, g.pile, g.suit = 0, []string{"s4"}, "s"
	g.hands[ana.p.ID] = []string{"sD", "s1"}
	g.hands[bia.p.ID] = []string{"oD", "s9", "s8"}
	g.hands[caio.p.ID] = []string{"f1", "f2"}
	g.stock = []string{"r1", "r2", "r3", "r4", "r5", "r6"}
	ana.ok(t, "play", map[string]string{"card": "sD"})
	if g.pending != 2 || g.current() != bia.p.ID {
		t.Fatalf("acumulou: %d", g.pending)
	}
	bia.refused(t, "play", map[string]string{"card": "s9"})
	bia.ok(t, "play", map[string]string{"card": "oD"})
	caio.ok(t, "draw", nil)
	if len(g.hands[caio.p.ID]) != 6 || g.pending != 0 || g.current() != ana.p.ID {
		t.Fatalf("pagou 4: %v %s", g.hands[caio.p.ID], g.current())
	}
}

func TestDescartaUltimaEPontos(t *testing.T) {
	c, g, ph, tv := dsGame(t, 2, `{"target":0}`)
	ana, bia := ph[0], ph[1]
	g.turn, g.pile, g.suit = 0, []string{"f4"}, "f"
	g.hands[ana.p.ID] = []string{"f1", "f2", "f3"}
	g.hands[bia.p.ID] = []string{"sP", "*Q", "o7"}
	g.stock = []string{"r1", "r2", "r3", "r4"}
	ana.ok(t, "play", map[string]string{"card": "f1"})
	bia.ok(t, "draw", nil)
	bia.ok(t, "pass", nil)
	ana.ok(t, "play", map[string]string{"card": "f2"}) // 1 carta sem avisar
	if v := tv.dsv(t); !v.Seats[0].Open {
		t.Fatalf("exposta: %+v", v.Seats)
	}
	bia.ok(t, "catch", ana.p.ID)
	if len(g.hands[ana.p.ID]) != 3 {
		t.Fatalf("penalidade: %v", g.hands[ana.p.ID])
	}
	bia.refused(t, "catch", ana.p.ID)
	// avisou: ninguem pega; e a janela expira
	g.hands[ana.p.ID] = []string{"f3", "f9"}
	g.turn = 0
	ana.ok(t, "ultima", nil)
	ana.ok(t, "play", map[string]string{"card": "f9"})
	bia.refused(t, "catch", ana.p.ID)
	delete(g.called, ana.p.ID)
	g.exposed[ana.p.ID] = c.t
	c.advance(dsCatchFor / 5)
	bia.refused(t, "catch", ana.p.ID)
	// ana bate: pontos da mao da bia
	g.turn = 0
	want := 0
	for _, x := range g.hands[bia.p.ID] {
		want += dsPoints(x)
	}
	ana.ok(t, "play", map[string]string{"card": "f3"})
	if v := tv.dsv(t); v.Phase != "reveal" || v.Winner != ana.p.ID || v.Gained != want || ana.p.Score != want {
		t.Fatalf("vitoria: %+v want %d", v, want)
	}
	c.advance(dsRevealFor)
	if s, _ := tv.last(); s.Phase != over {
		t.Fatalf("fim: %+v", s.Phase)
	}
}

func TestDescartaInverteComDoisETempo(t *testing.T) {
	c, g, ph, _ := dsGame(t, 2, `{"target":200}`)
	ana, bia := ph[0], ph[1]
	g.turn, g.pile, g.suit = 0, []string{"r4"}, "r"
	g.hands[ana.p.ID] = []string{"rI", "s1"}
	ana.ok(t, "play", map[string]string{"card": "rI"})
	if g.current() != ana.p.ID {
		t.Fatal("inverte com 2 = joga de novo")
	}
	n := len(g.hands[ana.p.ID])
	c.advance(dsTurnFor)
	if g.current() != bia.p.ID || len(g.hands[ana.p.ID]) != n+1 {
		t.Fatalf("tempo: %s %d", g.current(), len(g.hands[ana.p.ID]))
	}
	bia.refused(t, "skip", nil)
	ana.ok(t, "skip", nil) // anfitriao pula quem sumiu
	if g.current() != ana.p.ID {
		t.Fatal("anfitriao pulou")
	}
	// modo pontos: abaixo da meta, vem nova rodada
	g.hands[ana.p.ID], g.hands[bia.p.ID] = []string{"s1"}, []string{"o3"} // a mao sorteada podia somar 200 e fechar a partida
	g.pile, g.suit = []string{"s2"}, "s"
	ana.ok(t, "play", map[string]string{"card": "s1"})
	c.advance(dsRevealFor)
	if g.round != 2 || g.phase != "play" {
		t.Fatalf("nova rodada: %d %s", g.round, g.phase)
	}
}
