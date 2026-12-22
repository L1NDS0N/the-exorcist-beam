package games

import (
	"strings"
	"testing"
)

func byPlayer(ph []*phone, id string) *phone {
	for _, x := range ph {
		if x.p.ID == id {
			return x
		}
	}
	return nil
}

func TestNoiteNaVilaNoiteDiaEVitoriaDaVila(t *testing.T) {
	c, r, ph, tv := startGame(t, detetiveDef(), `{"seconds":60}`, "bia", "caio", "duda")
	g := r.game.(*detetive)
	ids := []string{ph[0].p.ID, ph[1].p.ID, ph[2].p.ID, ph[3].p.ID}
	g.killers, g.detective = []string{ids[0]}, ids[1]
	if strings.Contains(viewJSON(tv), `"role"`) || strings.Contains(viewJSON(tv), `"roles"`) {
		t.Fatal("telao viu papel")
	}
	if !strings.Contains(viewJSON(ph[0]), `"role":"assassino"`) || !strings.Contains(viewJSON(ph[2]), `"role":"cidadao"`) {
		t.Fatal("papel no celular")
	}
	ph[2].refused(t, "kill", ids[3]) // cidadao nao mata
	ph[0].refused(t, "kill", ids[0]) // nem a si mesmo
	ph[1].refused(t, "vote", ids[0]) // de noite nao vota
	ph[0].ok(t, "kill", ids[3])
	ph[1].ok(t, "inspect", ids[0])
	if g.phase != "dawn" || !g.dead[ids[3]] || !g.seen[ids[0]] {
		t.Fatalf("amanhecer: %s %v %v", g.phase, g.dead, g.seen)
	}
	ph[3].refused(t, "vote", ids[0]) // morto nao vota
	c.advance(dtDawn)
	if g.phase != "day" {
		t.Fatal(g.phase)
	}
	ph[1].ok(t, "vote", ids[0])
	ph[2].ok(t, "vote", ids[0])
	if !strings.Contains(viewJSON(tv), `"voted"`) || strings.Contains(viewJSON(tv), `"tally"`) {
		t.Fatal("voto secreto ate o fim")
	}
	ph[0].ok(t, "vote", ids[1])
	if r.phase != over || g.winner != "vila" || ph[1].p.Score != dtWinPts+1 || ph[3].p.Score != dtWinPts || ph[0].p.Score != 0 {
		t.Fatalf("fim: %s %s %d %d", r.phase, g.winner, ph[1].p.Score, ph[0].p.Score)
	}
	if !strings.Contains(viewJSON(tv), `"roles"`) {
		t.Fatal("papeis revelados no fim")
	}
}

func TestNoiteNaVilaAssassinoVenceEEmpate(t *testing.T) {
	c, r, ph, _ := startGame(t, detetiveDef(), `{}`, "bia", "caio", "duda")
	g := r.game.(*detetive)
	ids := []string{ph[0].p.ID, ph[1].p.ID, ph[2].p.ID, ph[3].p.ID}
	g.killers, g.detective = []string{ids[0]}, ids[1]
	c.advance(dtNight) // ninguem agiu: ninguem cai
	if len(g.dead) != 0 || g.phase != "dawn" {
		t.Fatal("noite vazia")
	}
	c.advance(dtDawn)
	ph[1].ok(t, "vote", ids[2])
	ph[2].ok(t, "vote", ids[1])
	ph[0].ok(t, "skip", nil) // anfitria encerra: empate, ninguem sai
	if g.phase != "verdict" || len(g.dead) != 0 {
		t.Fatalf("empate: %s %v", g.phase, g.dead)
	}
	c.advance(dtVerdict)
	ph[0].ok(t, "kill", ids[1])
	c.advance(dtNight) // detetive morto: amanhece mesmo assim (ja caiu no timeout)
	c.advance(dtDawn)
	ph[0].ok(t, "vote", ids[2])
	ph[3].ok(t, "vote", ids[2])
	ph[2].ok(t, "vote", ids[0])
	if r.phase != over || g.winner != "assassinos" || ph[0].p.Score != dtWinPts+1 {
		t.Fatalf("assassino: %s %s", r.phase, g.winner)
	}
}

func TestFugaLadraoEscondidoEPrisao(t *testing.T) {
	_, r, ph, tv := startGame(t, fugaDef(), `{"turns":8,"reveal":2}`, "bia")
	g := r.game.(*fuga)
	thief, cop := byPlayer(ph, g.thieves[0]), byPlayer(ph, g.cops()[0])
	g.pos[thief.p.ID], g.pos[cop.p.ID] = [2]int{2, 2}, [2]int{0, 2}
	cop.refused(t, "move", map[string]int{"x": 0, "y": 3})   // vez do ladrao
	thief.refused(t, "move", map[string]int{"x": 4, "y": 2}) // longe demais
	thief.ok(t, "move", map[string]int{"x": 2, "y": 3})
	if g.phase != "police" || strings.Contains(viewJSON(tv), `"y":3,"turn"`) {
		t.Fatal("turno 1 nao revela")
	}
	cop.refused(t, "move", map[string]int{"x": 3, "y": 3}) // predio
	cop.refused(t, "move", map[string]int{"x": 3, "y": 2}) // 3 casas
	cop.ok(t, "move", map[string]int{"x": 1, "y": 3})
	if g.phase != "thief" || g.turn != 2 {
		t.Fatal(g.phase, g.turn)
	}
	thief.refused(t, "move", map[string]int{"x": 1, "y": 3}) // policia ali
	thief.ok(t, "move", map[string]int{"x": 2, "y": 4})
	if s := g.seen[thief.p.ID]; s.Turn != 2 || s.Y != 4 {
		t.Fatalf("revelacao: %+v", s)
	}
	cop.ok(t, "move", map[string]int{"x": 2, "y": 4})
	if r.phase != over || g.winner != "policia" || cop.p.Score != 5 {
		t.Fatalf("prisao: %s %s %d", r.phase, g.winner, cop.p.Score)
	}
}

func TestFugaLadraoEscapaNoTempo(t *testing.T) {
	c, r, ph, _ := startGame(t, fugaDef(), `{"turns":8}`, "bia", "caio")
	g := r.game.(*fuga)
	for i := 0; i < 8; i++ {
		c.advance(fgMove) // ninguem anda
		c.advance(fgMove)
		if g.phase == "news" {
			c.advance(fgCatch)
		}
	}
	if r.phase != over || g.winner != "ladroes" || byPlayer(ph, g.thieves[0]).p.Score != 5 {
		t.Fatalf("fuga: %s %s", r.phase, g.winner)
	}
}
