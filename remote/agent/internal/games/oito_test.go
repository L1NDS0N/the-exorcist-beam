package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func (x *phone) ov(t *testing.T) (v oitoView) {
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

func oitoGame(t *testing.T, n int) (*clock, *oito, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", oitoDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, nick := range []string{"bia", "caio"}[:n-1] {
		ph = append(ph, guest(t, r, nick))
	}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"oito","options":{"rounds":1}}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r.game.(*oito), ph, tv
}

func TestOitoDistribuiEEscondeAMao(t *testing.T) {
	_, g, ph, tv := oitoGame(t, 3)
	v := tv.ov(t)
	if len(v.Hand) != 0 || len(v.Seats) != 3 || v.Seats[0].Cards != 5 || v.Stock != 52-15-1 || strings.HasPrefix(v.Top, "8") {
		t.Fatalf("telao: %+v", v)
	}
	if h := ph[1].ov(t).Hand; !slices.Equal(h, g.hands[ph[1].p.ID]) || len(h) != 5 {
		t.Fatalf("mao da bia: %v", h)
	}
	_, g2, _, _ := oitoGame(t, 2)
	if len(g2.hands[g2.order[0]]) != 7 {
		t.Fatal("dois jogadores recebem 7")
	}
}

func TestOitoRegras(t *testing.T) {
	c, g, ph, tv := oitoGame(t, 2)
	ana, bia := ph[0], ph[1]
	// mao e mesa sob medida
	g.pile, g.suit = []string{"5♥"}, "♥"
	g.hands[ana.p.ID] = []string{"9♥", "5♠", "K♣", "8♦"}
	g.hands[bia.p.ID] = []string{"2♣", "3♠", "4♦"}
	g.stock = []string{"Q♣", "J♦", "7♠"}

	bia.refused(t, "play", map[string]string{"card": "2♣"}) // nao e a vez
	ana.refused(t, "play", map[string]string{"card": "K♣"}) // nem naipe nem valor
	ana.refused(t, "play", map[string]string{"card": "2♣"}) // nao esta na mao
	ana.refused(t, "pass", nil)                             // tem que comprar antes
	if v := ana.ov(t); !slices.Equal(v.Playable, []string{"9♥", "5♠", "8♦"}) {
		t.Fatalf("jogaveis: %v", v.Playable)
	}
	ana.ok(t, "play", map[string]string{"card": "5♠"}) // mesmo valor troca o naipe
	if g.suit != "♠" || g.current() != bia.p.ID {
		t.Fatalf("depois do 5♠: %s %s", g.suit, g.current())
	}
	bia.ok(t, "play", map[string]string{"card": "3♠"})
	ana.refused(t, "play", map[string]string{"card": "8♦"}) // 8 sem naipe
	ana.ok(t, "play", map[string]string{"card": "8♦", "suit": "♣"})
	if v := tv.ov(t); v.Suit != "♣" || v.Top != "8♦" || !strings.Contains(v.Last, "pediu ♣") {
		t.Fatalf("8 troca o naipe: %+v", v)
	}
	bia.ok(t, "draw", nil)
	bia.refused(t, "draw", nil)
	if !slices.Contains(g.hands[bia.p.ID], "Q♣") {
		t.Fatal("comprou a de cima")
	}
	bia.ok(t, "pass", nil)
	// tempo esgotado: compra e passa sozinho
	c.advance(oitoTurnFor)
	if g.current() != bia.p.ID || !slices.Contains(g.hands[ana.p.ID], "J♦") {
		t.Fatalf("perdeu a vez: %s %v", g.current(), g.hands[ana.p.ID])
	}
	// bia esvazia a mao: pontos = cartas da ana
	g.hands[bia.p.ID] = []string{"Q♣"}
	bia.ok(t, "play", map[string]string{"card": "Q♣"})
	want := 0
	for _, x := range g.hands[ana.p.ID] {
		want += oitoPoints(x)
	}
	if v := tv.ov(t); v.Phase != "reveal" || v.Winner != bia.p.ID || bia.p.Score != want || v.Gained != want {
		t.Fatalf("vitoria: %+v score %d want %d", v, bia.p.Score, want)
	}
	c.advance(oitoRevealFor)
	if s, _ := tv.last(); s.Phase != over || !slices.Equal(s.Winners, []string{bia.p.ID}) {
		t.Fatalf("fim: %+v", s)
	}
}

func TestOitoMonteReembaralhaEPontos(t *testing.T) {
	_, g, _, _ := oitoGame(t, 2)
	g.stock, g.pile = nil, []string{"2♣", "3♣", "4♣"}
	if c, ok := g.draw(); !ok || (c != "2♣" && c != "3♣") || g.top() != "4♣" {
		t.Fatalf("reembaralha: %s %v", c, g.pile)
	}
	for c, n := range map[string]int{"8♠": 50, "K♥": 10, "10♦": 10, "A♣": 1, "7♠": 7} {
		if oitoPoints(c) != n {
			t.Errorf("%s = %d", c, oitoPoints(c))
		}
	}
}

func TestOitoSaidaNoMeio(t *testing.T) {
	_, g, ph, _ := oitoGame(t, 3)
	ana, bia := ph[0], ph[1]
	g.turn = 1
	bia.send(`{"type":"leave"}`)
	if len(g.order) != 2 || g.current() != ph[2].p.ID || len(g.stock) != 52-15-1+5 {
		t.Fatalf("saida: %v %s %d", g.order, g.current(), len(g.stock))
	}
	_ = ana
}
