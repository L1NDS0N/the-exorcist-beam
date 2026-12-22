package games

import "testing"

func TestSequenciaTodosEliminaQuemErra(t *testing.T) {
	m, c := setup(t, "", sequenciaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, p), guest(t, r, "bia")
	ana.send(`{"type":"start","game":"sequencia","options":{"start":2}}`)
	g := r.game.(*sequencia)
	g.seq = []int{0, 3}
	ana.act("tap", 0) // ainda na exibicao: ignora
	c.advance(3e9)
	if g.phase != "input" {
		t.Fatal(g.phase)
	}
	ana.act("tap", 0)
	ana.act("tap", 3)
	bia.act("tap", 1)
	if g.phase != "result" || g.status[bia.p.ID] != "out" || ana.p.Score != 1 {
		t.Fatalf("rodada: %+v", g.status)
	}
	c.advance(sqResult)
	if r.phase != over || ana.p.Score != 1+sqWinBonus {
		t.Fatalf("fim: %s %d", r.phase, ana.p.Score)
	}
}

func TestSequenciaVezPerdeVidaEPassa(t *testing.T) {
	m, c := setup(t, "", sequenciaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, p), guest(t, r, "bia")
	ana.send(`{"type":"start","game":"sequencia","options":{"mode":"turn","start":1,"lives":2}}`)
	g := r.game.(*sequencia)
	g.seq = []int{2}
	c.advance(2e9)
	bia.refused(t, "tap", 2)
	ana.act("tap", 2)
	c.advance(sqResult)
	if g.turn != bia.p.ID || len(g.seq) != 2 || ana.p.Score != 1 {
		t.Fatalf("passou: %+v", g)
	}
	c.advance(3e9)
	bia.act("tap", (g.seq[0]+1)%4)
	if g.lives[bia.p.ID] != 1 || g.failed != bia.p.ID {
		t.Fatal("vida")
	}
	c.advance(sqResult)
	if g.turn != ana.p.ID || len(g.seq) != 2 {
		t.Fatal("mesma sequencia para o proximo")
	}
}

func TestUmaLetraFechaPalavraEDesafio(t *testing.T) {
	m, c := setup(t, "", letraDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, p), guest(t, r, "bia")
	ana.send(`{"type":"start","game":"letra","options":{"lives":2}}`)
	g := r.game.(*letra)
	ana.refused(t, "letter", "ab")
	for i, l := range []string{"c", "A", "s", "a"} {
		[]*phone{ana, bia}[i%2].act("letter", l)
	}
	if g.frag != "CASA" || g.turn != ana.p.ID {
		t.Fatalf("frag %q", g.frag)
	}
	bia.refused(t, "complete", "CASA")
	ana.act("complete", "CASA")
	if g.phase != "lost" || g.lives[bia.p.ID] != 1 || ana.p.Score != 1 {
		t.Fatalf("fechou: %+v", g)
	}
	c.advance(ltLost)
	// nova rodada comeca com quem perdeu (bia)
	bia.act("letter", "j")
	ana.act("challenge", nil)
	if g.phase != "challenge" || g.who != bia.p.ID {
		t.Fatal("desafio")
	}
	bia.refused(t, "word", "casa")
	bia.act("word", "Jabuti")
	ana.act("judge", map[string]any{"ok": true})
	if g.phase != "lost" || g.lives[ana.p.ID] != 1 {
		t.Fatal("veredito")
	}
	c.advance(ltLost)
	ana.act("giveup", nil)
	c.advance(ltLost)
	if r.phase != over || len(r.winners) != 1 || r.winners[0] != bia.p.ID {
		t.Fatalf("fim %v", r.winners)
	}
}
