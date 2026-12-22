package games

import (
	"strings"
	"testing"
)

func TestTermometroDicaMarcaERevela(t *testing.T) {
	m, c := setup(t, "", termometroDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia, caio := connect(t, r, p), guest(t, r, "bia"), guest(t, r, "caio")
	ana.send(`{"type":"start","game":"termometro","options":{"pairs":[{"a":"Frio","b":"Quente"}]}}`)
	g := r.game.(*termometro)
	if g.giver() != ana.p.ID || g.pair.A != "Frio" || len(g.order) != 3 {
		t.Fatalf("inicio: %+v", g)
	}
	g.target = 70
	ana.act("noop", nil)
	s, _ := bia.last()
	if strings.Contains(string(mustJSON(s.View)), `"target"`) {
		t.Fatal("alvo vazou para quem adivinha")
	}
	s, _ = ana.last()
	if !strings.Contains(string(mustJSON(s.View)), `"target":70`) {
		t.Fatal("quem da a dica ve o alvo")
	}
	ana.refused(t, "clue", "uns 70")
	ana.act("clue", "Café passado")
	bia.act("mark", 72)  // 4 pontos
	caio.act("mark", 78) // 3 pontos
	bia.act("lock", nil)
	caio.act("lock", nil)
	if g.phase != "reveal" || bia.p.Score != 4 || caio.p.Score != 3 || ana.p.Score != 4 {
		t.Fatalf("revelacao: %s %d %d %d", g.phase, bia.p.Score, caio.p.Score, ana.p.Score)
	}
	c.advance(tmReveal)
	if g.giver() != bia.p.ID || g.phase != "clue" {
		t.Fatal("proxima vez")
	}
}

func TestTermometroEquipe(t *testing.T) {
	m, _ := setup(t, "", termometroDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia, caio := connect(t, r, p), guest(t, r, "bia"), guest(t, r, "caio")
	ana.send(`{"type":"start","game":"termometro","options":{"team":true}}`)
	g := r.game.(*termometro)
	g.target = 20
	ana.act("clue", "Picolé")
	bia.act("mark", 40)
	caio.act("mark", 22)
	caio.act("lock", nil)
	if g.phase != "reveal" || bia.p.Score != 4 || caio.p.Score != 4 {
		t.Fatalf("equipe: %d %d", bia.p.Score, caio.p.Score)
	}
}
