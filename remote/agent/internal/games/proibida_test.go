package games

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func (x *phone) pp(t *testing.T) (v ppView) {
	t.Helper()
	x.r.mu.Lock()
	b, _ := json.Marshal(x.r.snapshotLocked(x.p).View)
	x.r.mu.Unlock()
	x.last()
	json.Unmarshal(b, &v)
	return
}

// ppRoles separa os celulares pelo papel da vez.
func ppRoles(g *proibida, ph []*phone) (giver *phone, arm, guess []*phone) {
	for _, x := range ph {
		switch {
		case x.p.ID == g.giver:
			giver = x
		case slices.Contains(g.trapper, x.p.ID):
			arm = append(arm, x)
		default:
			guess = append(guess, x)
		}
	}
	return
}

func TestProibidaSegredosEPontos(t *testing.T) {
	c, r, ph, tv := startMatch(t, proibidaDef(), `{"traps":1,"seconds":45,"cards":[{"word":"praia"},{"word":"praia "},{"word":"mar"},{"word":"sol"},{"word":"lua"},{"word":"rio"}]}`, "bia", "caio", "duda", "eva")
	g := r.game.(*proibida)
	giver, arm, guess := ppRoles(g, ph)
	if len(arm) != 2 || len(guess) != 2 {
		t.Fatalf("papeis: %d armam, %d adivinham", len(arm), len(guess))
	}
	g.card = card{Word: "praia", Theme: "Lugares"}
	guess[0].refused(t, "trap", "areia")
	giver.refused(t, "trap", "areia")
	for _, bad := range []string{"Praias", "que", "ab", "uma frase bem comprida"} {
		arm[0].refused(t, "trap", bad)
	}
	arm[0].ok(t, "trap", "Areia")
	arm[0].refused(t, "trap", "onda") // so uma por pessoa
	arm[1].refused(t, "trap", "areia")
	giver.refused(t, "swap", nil) // ja tem armadilha
	if v := giver.pp(t); v.Word != "PRAIA" || len(v.Traps) != 1 || v.Traps[0].Word != "" || v.Traps[0].By != "" {
		t.Fatalf("quem explica viu a armadilha: %+v", v)
	}
	if v := arm[1].pp(t); v.Word != "PRAIA" || v.Traps[0].Word != "Areia" {
		t.Fatalf("quem arma deveria ver tudo: %+v", v)
	}
	for _, x := range []*phone{guess[0], guess[1], tv} {
		if v := x.pp(t); v.Word != "" || v.Traps[0].Word != "" {
			t.Fatalf("segredo vazou: %+v", v)
		}
	}
	arm[1].ok(t, "trap", "verão") // todos prontos: comeca a explicar
	if g.phase != "talk" {
		t.Fatal("deveria comecar a explicar", g.phase)
	}
	giver.refused(t, "fell", 0)
	arm[0].ok(t, "fell", 0)
	if v := tv.pp(t); v.Traps[0].Word != "Areia" || v.Traps[1].Word != "" {
		t.Fatalf("so a que caiu aparece: %+v", v.Traps)
	}
	giver.refused(t, "hit", arm[0].p.ID)
	giver.ok(t, "hit", guess[1].p.ID)
	if arm[0].p.Score != 1 || arm[1].p.Score != 0 || guess[1].p.Score != 2 || giver.p.Score != 1 {
		t.Fatalf("pontos: %+v", g.gained)
	}
	if v := guess[0].pp(t); v.Phase != "end" || v.Word != "PRAIA" || v.Traps[1].Word != "verão" {
		t.Fatalf("no fim tudo aparece: %+v", v)
	}

	// proxima vez: quem adivinhou agora arma, se nao for explicar; tempo esgotado paga quem armou
	armedBefore := []string{arm[0].p.ID, arm[1].p.ID}
	c.advance(ppEnd)
	_, arm, _ = ppRoles(g, ph)
	fresh := 0
	for _, x := range arm {
		if !slices.Contains(armedBefore, x.p.ID) {
			fresh++
		}
	}
	if fresh == 0 {
		t.Fatal("os papeis deveriam rodar")
	}
	before := arm[0].p.Score
	c.advance(45 * time.Second) // ninguem armou
	c.advance(45 * time.Second) // ninguem acertou
	if g.phase != "end" || arm[0].p.Score != before+1 {
		t.Fatal("quem armou deveria pontuar quando ninguem acerta")
	}
}

func TestProibidaTrocaSaidaEFim(t *testing.T) {
	c, r, ph, _ := startMatch(t, proibidaDef(), `{"level":"facil"}`, "bia", "caio", "duda")
	g := r.game.(*proibida)
	giver, arm, _ := ppRoles(g, ph)
	arm[0].refused(t, "swap", nil)
	giver.ok(t, "swap", nil)
	giver.ok(t, "swap", nil)
	giver.refused(t, "swap", nil)
	giver.send(`{"type":"leave"}`)
	if g.giver == giver.p.ID || r.phase != playing {
		t.Fatal("quem explicava saiu: a vez deveria passar")
	}
	for range 40 {
		if r.phase != playing {
			return
		}
		c.advance(time.Minute)
	}
	t.Fatal("a partida nao terminou")
}
