package games

import (
	"encoding/json"
	"slices"
	"testing"
)

func (x *phone) dp(t *testing.T) (v dpView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado novo: %+v", s)
	}
	return
}

func TestDuplasPartida(t *testing.T) {
	c, r, ph, tv := openGame(t, duplasDef(), `{"laps":1,"seconds":30,"hints":5}`, "bia", "caio", "duda", "eli")
	g := r.game.(*duplas)
	if len(g.teams) != 2 || len(g.teams[0]) != 2 || len(g.teams[1]) != 3 {
		t.Fatalf("duplas: %v", g.teams)
	}
	// 1a volta: 1o de cada dupla, 2o de cada, e o 3o do trio
	if g.giver != g.teams[0][0] || len(g.turns) != 4 || g.turns[0] != (dpTurn{1, g.teams[1][0]}) {
		t.Fatalf("vez: %s %v", g.giver, g.turns)
	}
	by := map[string]*phone{}
	for _, x := range ph {
		by[x.p.ID] = x
	}
	giver, mate, other := by[g.teams[0][0]], by[g.teams[0][1]], by[g.teams[1][0]]
	g.card = card{Word: "Guarda-chuva", Theme: "Coisas"}
	r.mu.Lock()
	r.pushLocked()
	r.mu.Unlock()

	if v := giver.dp(t); v.Word != "GUARDA-CHUVA" {
		t.Fatalf("dealer: %+v", v)
	}
	if leaks(tv, "chuva") || leaks(mate, "chuva") {
		t.Fatal("a palavra vazou")
	}
	mate.refused(t, "hint", "molhado")
	for _, bad := range []string{"chuva", "guarda", "dois termos", "7"} {
		giver.refused(t, "hint", bad)
	}
	giver.act("hint", "molhado")
	other.refused(t, "guess", "capa") // nao e da dupla
	mate.act("guess", "capa")
	if v := tv.dp(t); v.Phase != "hint" || v.Worth != 10 || !slices.Equal(v.Misses, []string{"CAPA"}) {
		t.Fatalf("errou: %+v", v)
	}
	giver.act("hint", "abrir")
	mate.act("guess", "guarda chuva")
	if g.phase != "reveal" || !g.won || giver.p.Score != 8 || mate.p.Score != 8 || other.p.Score != 0 {
		t.Fatalf("acerto: %+v", g)
	}
	c.advance(dpReveal)
	if g.giver != g.teams[1][0] || g.phase != "hint" {
		t.Fatalf("passou a vez: %+v", g)
	}

	// tempo: dica e chute que nao vem contam; acabou, revela sem ponto
	for range 5 {
		c.advance(31e9)
	}
	if g.phase != "reveal" || g.won {
		t.Fatalf("tempo: %s %v", g.phase, g.hints)
	}
}
