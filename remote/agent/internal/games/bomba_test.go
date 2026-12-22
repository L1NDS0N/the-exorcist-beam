package games

import (
	"strings"
	"testing"
)

func TestBatataQuentePassaABombaEPerdeVida(t *testing.T) {
	m, c := setup(t, "", bombaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, p), guest(t, r, "bia")
	ana.send(`{"type":"start","game":"bomba","options":{"seconds":5,"lives":1}}`)
	g := r.game.(*bomba)
	g.syllable = "CA"
	bia.refused(t, "word", "casa") // nao e a vez dela
	ana.refused(t, "word", "bolo") // sem a silaba
	ana.refused(t, "word", "ca")   // curta demais
	ana.act("word", "Casa")
	if _, errs := ana.last(); errs != nil || g.turn != bia.p.ID || ana.p.Score != 1 {
		t.Fatalf("passou? %v turn=%s", errs, g.turn)
	}
	g.syllable = "CA"
	bia.refused(t, "word", "CASA") // repetida (sem diferenciar maiusculas)
	bia.act("type", "maca")
	if g.typing != "maca" {
		t.Fatal("digitacao ao vivo")
	}
	c.advance(5e9) // estoura na mao da bia
	if g.phase != "boom" || g.lives[bia.p.ID] != 0 {
		t.Fatalf("boom: %+v", g)
	}
	c.advance(bbBoom)
	if r.phase != over || len(r.winners) != 1 || r.winners[0] != ana.p.ID || ana.p.Score != 1+bbWinBonus {
		t.Fatalf("fim: %s %v %d", r.phase, r.winners, ana.p.Score)
	}
}

func TestBatataQuenteAnfitriaoAnula(t *testing.T) {
	m, _ := setup(t, "", bombaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia, caio := connect(t, r, p), guest(t, r, "bia"), guest(t, r, "caio")
	ana.send(`{"type":"start","game":"bomba","options":{"lives":2}}`)
	g := r.game.(*bomba)
	g.syllable, g.turn = "TA", bia.p.ID
	bia.act("word", "xtaxx")
	caio.refused(t, "veto", nil)
	ana.act("veto", nil)
	if g.lives[bia.p.ID] != 1 || bia.p.Score != 0 || g.last[0].OK {
		t.Fatalf("veto: %+v", g)
	}
	s, _ := ana.last()
	if !strings.Contains(string(mustJSON(s.View)), `"syllable"`) {
		t.Fatal("view")
	}
}
