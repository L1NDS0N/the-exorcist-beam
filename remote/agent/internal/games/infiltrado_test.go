package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// openGame abre uma sala com ana (anfitria) e os convidados e comeca o jogo id.
func openGame(t *testing.T, def Def, options string, guests ...string) (*clock, *Room, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", def)
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, n := range guests {
		ph = append(ph, guest(t, r, n))
	}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"` + def.ID + `","options":` + options + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r, ph, tv
}

func (x *phone) inf(t *testing.T) (v ifView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado novo: %+v", s)
	}
	return
}

func leaks(x *phone, word string) bool {
	s, _ := x.last()
	b, _ := json.Marshal(s)
	return strings.Contains(strings.ToLower(string(b)), word)
}

// ifSetup fixa a rodada: ordem ana, bia, caio, duda; bia e a infiltrada; palavra "Girafa".
func ifSetup(t *testing.T) (*clock, *infiltrado, []*phone, *phone) {
	c, r, ph, tv := openGame(t, infiltradoDef(), `{"rounds":1,"seconds":30}`, "bia", "caio", "duda")
	g := r.game.(*infiltrado)
	g.order = []string{ph[0].p.ID, ph[1].p.ID, ph[2].p.ID, ph[3].p.ID}
	g.spy, g.card, g.turn = ph[1].p.ID, card{Word: "Girafa", Theme: "Animais"}, 0
	r.mu.Lock()
	r.pushLocked()
	r.mu.Unlock()
	return c, g, ph, tv
}

func TestInfiltradoPegoEErra(t *testing.T) {
	_, g, ph, tv := ifSetup(t)
	ana, bia, caio, duda := ph[0], ph[1], ph[2], ph[3]

	if v := bia.inf(t); v.Word != "" || !v.You || v.Theme != "Animais" {
		t.Fatalf("infiltrada: %+v", v)
	}
	if v := ana.inf(t); v.Word != "GIRAFA" || v.You {
		t.Fatalf("ana: %+v", v)
	}
	if leaks(tv, "girafa") {
		t.Fatal("o telão viu a palavra")
	}
	bia.refused(t, "clue", "bicho") // nao e a vez dela
	ana.refused(t, "clue", "girafinha")
	ana.refused(t, "clue", "pescoço longo")
	ana.act("clue", "pescoço")
	bia.refused(t, "clue", "PESCOÇO")
	bia.act("clue", "savana")
	caio.act("clue", "alta")
	duda.act("clue", "manchas")
	if v := tv.inf(t); v.Phase != "vote" || len(v.Clues) != 4 || v.Clues[1].Text != "SAVANA" || v.Spy != "" {
		t.Fatalf("votação: %+v", v)
	}
	ana.refused(t, "vote", ana.p.ID)
	ana.act("vote", bia.p.ID)
	bia.act("vote", caio.p.ID)
	caio.act("vote", bia.p.ID)
	duda.act("vote", ana.p.ID)
	if v := tv.inf(t); v.Phase != "guess" || v.Spy != bia.p.ID {
		t.Fatalf("pega: %+v", v)
	}
	ana.refused(t, "guess", "girafa")
	bia.act("guess", "zebra")
	if g.phase != "reveal" || g.spyWon || !slices.Equal(scores(ph), []int{2, 0, 2, 1}) {
		t.Fatalf("fim: %s %v %v", g.phase, g.spyWon, scores(ph))
	}
}

func TestInfiltradoEscapaOuAdivinha(t *testing.T) {
	c, g, ph, _ := ifSetup(t)
	ana, bia := ph[0], ph[1]
	// ninguem da dica: o tempo passa a vez de todos
	for range 4 {
		c.advance(31e9)
	}
	if g.phase != "vote" || len(g.clues) != 4 {
		t.Fatalf("tempo: %s %d", g.phase, len(g.clues))
	}
	ana.act("vote", ph[2].p.ID)
	c.advance(ifVote)
	if g.phase != "reveal" || !g.spyWon || bia.p.Score != 3 {
		t.Fatalf("escapou: %+v", g)
	}

	// pega, mas adivinha
	_, g, ph, _ = ifSetup(t)
	g.phase = "guess"
	ph[1].act("guess", "  GIRAFA ")
	if !g.spyWon || ph[1].p.Score != 3 {
		t.Fatalf("adivinhou: %+v", g)
	}

	// infiltrada diz a palavra sem saber: vence na hora
	_, g, ph, _ = ifSetup(t)
	ph[0].act("clue", "pescoço")
	ph[1].act("clue", "girafas")
	if g.phase != "reveal" || !g.spyWon {
		t.Fatalf("disse a palavra: %+v", g)
	}
}
