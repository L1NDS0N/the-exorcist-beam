package games

import (
	"encoding/json"
	"slices"
	"testing"
)

func (x *phone) gd(t *testing.T) (v gdView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado: %+v", s)
	}
	return
}

func gradeStart(t *testing.T) (*clock, *Room, *grade, []*phone, *phone) {
	c, r, ph, tv := startMatch(t, gradeDef(), `{"vote":30}`, "bia", "caio", "dani")
	g := r.game.(*grade)
	if v := tv.gd(t); v.Phase != "teams" || len(v.Teams[0]) != 2 || len(v.Teams[1]) != 2 || v.Masters[0] == "" || v.Masters[1] == "" {
		t.Fatalf("times: %+v", v)
	}
	ph[1].refused(t, "go", nil)
	ph[0].act("shuffle", nil)
	ph[0].act("go", nil)
	if g.phase != "clue" {
		t.Fatal("deveria comecar")
	}
	return c, r, g, ph, tv
}

func (g *grade) cellOf(kind int) int {
	return slices.IndexFunc(g.cells[:], func(c gdCell) bool { return c.Kind == kind && !c.Open })
}

func TestGradeSegredosEPista(t *testing.T) {
	_, _, g, ph, tv := gradeStart(t)
	kinds := map[int]int{}
	for _, c := range g.cells {
		kinds[c.Kind]++
	}
	if kinds[g.first] != 9 || kinds[1-g.first] != 8 || kinds[gdNeutra] != 7 || kinds[gdMaldit] != 1 {
		t.Fatalf("distribuicao: %v", kinds)
	}
	for _, c := range tv.gd(t).Cells {
		if c.Kind != -1 {
			t.Fatal("chave vazou no telao")
		}
	}
	master := byIDPhone(ph, g.masters[g.turn])
	guesser := byIDPhone(ph, g.teams[g.turn][slices.IndexFunc(g.teams[g.turn], func(id string) bool { return id != master.p.ID })])
	if v := master.gd(t); !v.Master || v.Cells[0].Kind < 0 {
		t.Fatal("mestre deveria ver a chave")
	}
	if v := guesser.gd(t); v.Master || v.Cells[0].Kind != -1 {
		t.Fatal("chave vazou para quem chuta")
	}
	guesser.refused(t, "clue", map[string]any{"word": "teste", "n": 1})
	master.refused(t, "clue", map[string]any{"word": g.cells[3].Word, "n": 1})
	master.refused(t, "clue", map[string]any{"word": "duas palavras", "n": 1})
	master.refused(t, "clue", map[string]any{"word": "zzqx", "n": 0})
	g.cells[0].Word = "Cachorro"
	master.refused(t, "clue", map[string]any{"word": "cachorrada", "n": 1})
	master.act("clue", map[string]any{"word": "Xilofonezz", "n": 1})
	if g.phase != "guess" || g.left != 2 {
		t.Fatalf("pista aceita: %s %d", g.phase, g.left)
	}
	master.refused(t, "vote", 0) // mestre nao vota quando o time tem quem chute
	guesser.refused(t, "vote", -1)
	team := g.turn
	guesser.act("vote", g.cellOf(team))
	if g.turn != team || g.guessed != 1 || g.phase != "guess" {
		t.Fatal("acerto continua a vez")
	}
	guesser.act("vote", g.cellOf(gdNeutra))
	if g.turn == team || g.phase != "clue" {
		t.Fatal("neutra passa a vez")
	}
}

func TestGradeMalditaEVitoria(t *testing.T) {
	_, r, g, ph, _ := gradeStart(t)
	master := byIDPhone(ph, g.masters[g.turn])
	master.act("clue", map[string]any{"word": "Zumbizz", "n": 2})
	guesser := byIDPhone(ph, g.voters(r)[0])
	loser := g.turn
	guesser.act("vote", g.cellOf(gdMaldit))
	if g.phase != "done" || g.winner != 1-loser || g.why != "maldita" {
		t.Fatalf("maldita: %s %d", g.phase, g.winner)
	}
	for _, id := range g.teams[1-loser] {
		if r.byID(id).Score != 10 {
			t.Fatal("vencedores com 10")
		}
	}
}

func TestGradeRodizioDeMestres(t *testing.T) {
	m, _ := setup(t, "", gradeDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, n := range []string{"bia", "caio", "dani"} {
		ph = append(ph, guest(t, r, n))
	}
	seen := map[string]bool{}
	for range 2 {
		g := &grade{winner: -1}
		g.teams = [2][]string{{ph[0].p.ID, ph[1].p.ID}, {ph[2].p.ID, ph[3].p.ID}}
		g.masters = [2]string{g.pickMaster(r, 0), g.pickMaster(r, 1)}
		g.pool = cards("", "")
		g.begin(r)
		seen[g.masters[0]], seen[g.masters[1]] = true, true
	}
	if len(seen) != 4 {
		t.Fatalf("todo mundo deveria ser mestre uma vez: %v", seen)
	}
}
