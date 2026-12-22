package games

import (
	"encoding/json"
	"testing"
	"time"
)

func startMatch(t *testing.T, def Def, options string, guests ...string) (*clock, *Room, []*phone, *phone) {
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

func (x *phone) mim(t *testing.T) (v mmView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado: %+v", s)
	}
	return
}

func byIDPhone(ph []*phone, id string) *phone {
	for _, x := range ph {
		if x.p.ID == id {
			return x
		}
	}
	return nil
}

func TestMimicaIndividual(t *testing.T) {
	c, r, ph, tv := startMatch(t, mimicaDef(), `{"seconds":45,"laps":1,"skips":1,"level":"facil"}`, "bia", "caio")
	g := r.game.(*mimica)
	actor := byIDPhone(ph, g.actor)
	other := ph[0]
	if other == actor {
		other = ph[1]
	}
	if v := tv.mim(t); v.Phase != "ready" || v.Word != "" {
		t.Fatalf("comeco: %+v", v)
	}
	other.refused(t, "go", nil)
	actor.act("go", nil)
	if v := actor.mim(t); v.Phase != "hide" || v.Word != "" {
		t.Fatalf("esconda a tela: %+v", v)
	}
	c.advance(mmHide)
	if v := actor.mim(t); v.Phase != "act" || v.Word == "" {
		t.Fatalf("ator deveria ver: %+v", v)
	}
	if v := other.mim(t); v.Word != "" {
		t.Fatal("palavra vazou para quem adivinha")
	}
	if v := tv.mim(t); v.Word != "" {
		t.Fatal("palavra vazou no telao")
	}
	other.refused(t, "hit", other.p.ID)
	actor.refused(t, "hit", actor.p.ID) // nao acerta a propria
	actor.act("skip", nil)
	if v := other.mim(t); len(v.Words) != 1 || v.Words[0].Word != "" {
		t.Fatalf("palavra pulada nao aparece antes do fim: %+v", v.Words)
	}
	actor.refused(t, "skip", nil) // acabaram os pulos
	actor.act("hit", other.p.ID)
	if v := tv.mim(t); v.Phase != "end" || len(v.Words) != 2 || v.Words[0].Word == "" {
		t.Fatalf("fim da vez: %+v", v)
	}
	if other.p.Score != mmGuesser || actor.p.Score != mmActorPts {
		t.Fatalf("pontos: %d %d", other.p.Score, actor.p.Score)
	}
	first := g.actor
	c.advance(mmEnd)
	if g.phase != "ready" || g.actor == first {
		t.Fatal("deveria passar a vez")
	}
	// os outros dois deixam o tempo correr
	for range 2 {
		c.advance(mmReady + mmHide + 45*time.Second + mmEnd)
	}
	if r.phase != over {
		t.Fatal("deveria acabar depois de uma volta")
	}
}

func TestMimicaTimesRelampago(t *testing.T) {
	c, r, ph, _ := startMatch(t, mimicaDef(), `{"seconds":60,"mode":"times","rapid":true}`, "bia", "caio", "dani")
	g := r.game.(*mimica)
	if len(g.teams[0]) != 2 || len(g.teams[1]) != 2 {
		t.Fatalf("times: %v", g.teams)
	}
	actor := byIDPhone(ph, g.actor)
	team := g.teamOf(g.actor)
	actor.act("go", nil)
	c.advance(mmHide)
	w1 := g.card.Word
	actor.act("hit", nil)
	if g.phase != "act" || g.card.Word == w1 {
		t.Fatal("relampago: proxima palavra na hora")
	}
	actor.act("hit", nil)
	if g.tscore[team] != 2 {
		t.Fatalf("placar do time: %v", g.tscore)
	}
	for _, id := range g.teams[team] {
		if r.byID(id).Score != 2 {
			t.Fatal("o time todo pontua")
		}
	}
	c.advance(60 * time.Second)
	if g.phase != "end" || len(g.words) != 3 {
		t.Fatalf("tempo acabou: %s %v", g.phase, g.words)
	}
	c.advance(mmEnd)
	if g.teamOf(g.actor) == team {
		t.Fatal("os times se alternam")
	}
}
