package games

import (
	"encoding/json"
	"fmt"
	"testing"
)

func psTrios(n int) string {
	var ts []psTrio
	for i := range n {
		ts = append(ts, psTrio{W: fmt.Sprintf("Palavra%c%c", 'a'+i%26, 'a'+i/26), D: 1 + i%3, Cat: "objetos",
			Pistas: []string{"É algo escorregadio.", "Fica amarela com o tempo.", "Macaco adora comer."}})
	}
	b, _ := json.Marshal(ts)
	return string(b)
}

// psSetup: 2 times fixos (ana+caio x bia+duda), palavra Banana.
func psSetup(t *testing.T, extra string) (*clock, *Room, *pistas, []*phone, *phone) {
	c, r, ph, tv := openGame(t, pistasDef(), `{"rounds":2,"seconds":30`+extra+`,"trios":`+psTrios(5)+`}`, "bia", "caio", "duda")
	g := r.game.(*pistas)
	if g.phase != "teams" || len(g.teams) != 2 {
		t.Fatalf("times: %+v", g.teams)
	}
	ph[1].refused(t, "go", nil) // so o anfitriao
	g.teams = [][]string{{ph[0].p.ID, ph[2].p.ID}, {ph[1].p.ID, ph[3].p.ID}}
	ph[0].act("go", nil)
	g.trio = psTrio{W: "Banana", Alt: []string{"bananas"}, Cat: "comidas", Pistas: []string{"É algo escorregadio.", "Vem em penca.", "Macaco adora."}}
	r.mu.Lock()
	r.pushLocked()
	r.mu.Unlock()
	return c, r, g, ph, tv
}

func (x *phone) ps(t *testing.T) (v psView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado: %+v", s)
	}
	return
}

func TestPistasPassaAVez(t *testing.T) {
	c, _, g, ph, tv := psSetup(t, "")
	ana, bia, caio, duda := ph[0], ph[1], ph[2], ph[3]
	if g.reps[0] != ana.p.ID || g.reps[1] != bia.p.ID || g.turn != 0 {
		t.Fatalf("reps %v turn %d", g.reps, g.turn)
	}
	if leaks(tv, "banana") || leaks(bia, "penca") {
		t.Fatal("vazou")
	}
	caio.refused(t, "guess", "x") // nao e o representante
	bia.refused(t, "guess", "x")  // nao e a vez
	ana.act("guess", "sabão")
	if g.turn != 1 || g.clue != 0 {
		t.Fatalf("a mesma pista passa: %d %d", g.turn, g.clue)
	}
	c.advance(30e9) // bia nao chutou
	if g.clue != 1 || g.turn != 0 {
		t.Fatalf("proxima pista: %d %d", g.clue, g.turn)
	}
	if v := tv.ps(t); len(v.Clues) != 2 || v.Worth != 6 || len(v.Guesses) != 2 {
		t.Fatalf("telao: %+v", v)
	}
	ana.act("guess", "Bananas")
	if g.phase != "reveal" || g.score[0] != 6 || ana.p.Score != 6 || caio.p.Score != 6 || bia.p.Score != 0 || duda.p.Score != 0 {
		t.Fatalf("acerto: %+v %v", g.phase, g.score)
	}
	c.advance(psReveal)
	if g.round != 2 || g.starter != 1 || g.turn != 1 || g.reps[0] != caio.p.ID || g.reps[1] != duda.p.ID {
		t.Fatalf("rodizio: %+v %v", g.round, g.reps)
	}
}

func TestPistasRodadaFinal(t *testing.T) {
	c, _, g, ph, tv := psSetup(t, "")
	for range 6 {
		c.advance(30e9)
	}
	if g.phase != "final" {
		t.Fatalf("fase %s", g.phase)
	}
	ph[0].act("final", "bananada")
	ph[1].act("final", "Banana")
	ph[2].act("final", "batata")
	ph[3].act("final", "carro")
	if g.phase != "reveal" || g.ranking[0].Player != ph[1].p.ID || g.ranking[0].Score != 100 || ph[1].p.Score != psBonus || ph[0].p.Score != 0 {
		t.Fatalf("final: %+v", g.ranking)
	}
	if g.ranking[1].Player != ph[0].p.ID || g.ranking[3].Player != ph[3].p.ID {
		t.Fatalf("ordem: %+v", g.ranking)
	}
	if v := tv.ps(t); v.Word != "BANANA" || len(v.Ranking) != 4 {
		t.Fatalf("telao: %+v", v)
	}
}

func TestPistasVozEPoderes(t *testing.T) {
	c, _, g, ph, _ := psSetup(t, `,"powers":true,"final":"voz"`)
	ana, bia, caio := ph[0], ph[1], ph[2]
	caio.act("peek", nil)
	if v := ana.ps(t); v.Peek != "Vem em penca." {
		t.Fatalf("pista extra: %+v", v)
	}
	if v := bia.ps(t); v.Peek != "" {
		t.Fatal("pista extra vazou para o outro time")
	}
	caio.refused(t, "peek", nil)
	bia.act("steal", "laranja") // errou roubando: a vez continua com ana
	if g.turn != 0 || !g.used[1]["steal"] {
		t.Fatalf("roubo: %+v", g)
	}
	bia.refused(t, "steal", "banana")
	ana.act("double", nil)
	ana.act("guess", "banana")
	if g.score[0] != 20 || g.double[0] {
		t.Fatalf("dobro: %v", g.score)
	}
	c.advance(psReveal)
	for range 6 {
		c.advance(30e9)
	}
	if g.phase != "voice" {
		t.Fatalf("voz: %s", g.phase)
	}
	bia.refused(t, "pick", bia.p.ID)
	ana.act("pick", bia.p.ID)
	if bia.p.Score != psBonus || g.phase != "reveal" {
		t.Fatalf("pick: %d", bia.p.Score)
	}
}

func TestCloseness(t *testing.T) {
	if closeness("Banána", "banana", nil) != 100 || closeness("guarda chuva", "x", []string{"guarda-chuva"}) != 100 {
		t.Fatal("exato")
	}
	a, b, c := closeness("bananada", "banana", nil), closeness("batata", "banana", nil), closeness("carro", "banana", nil)
	if !(a > b && b > c) || a >= 100 {
		t.Fatalf("%d %d %d", a, b, c)
	}
}
