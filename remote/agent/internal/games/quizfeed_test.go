package games

import (
	"strings"
	"testing"
)

func feedQ(n int, id string) map[string]any {
	return map[string]any{"n": n, "id": id, "q": "Capital do Brasil?", "a": []string{"Brasília", "Rio", "São Paulo", "Salvador"}}
}

func TestParseFeed(t *testing.T) {
	_, q, err := parseFeed(mustJSON(feedQ(1, "x")), true)
	if err != nil || q.Opts[q.Right] != "Brasília" || len(q.Opts) != 4 {
		t.Fatalf("%v %+v", err, q)
	}
	bad := feedQ(1, "x")
	bad["a"] = []string{"a", "A", "b", "c"}
	if _, _, err := parseFeed(mustJSON(bad), true); err == nil {
		t.Fatal("opcoes repetidas")
	}
	img := feedQ(1, "x")
	img["img"] = "https://evil.example/x.png"
	if _, _, err := parseFeed(mustJSON(img), true); err == nil {
		t.Fatal("host de imagem fora da lista")
	}
	img["img"] = "https://flagcdn.com/w320/br.png"
	if _, _, err := parseFeed(mustJSON(img), true); err != nil {
		t.Fatal(err)
	}
	_, q, err = parseFeed(mustJSON(map[string]any{"n": 1, "id": "br", "q": "?", "answers": []string{"Brasília"}, "label": "Brasília"}), false)
	if err != nil || !q.typedOK("  brasilia ") || q.typedOK("rio") {
		t.Fatalf("digitar: %v %+v", err, q)
	}
}

func TestBandeirasEscolha(t *testing.T) {
	m, c := setup(t, "", bandeirasDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia, tv := connect(t, r, p), guest(t, r, "bia"), connect(t, r, nil)
	ana.send(`{"type":"start","game":"bandeiras","options":{"questions":3,"seconds":20}}`)
	g := r.game.(*bandeiras)
	if g.phase != "load" {
		t.Fatal(g.phase)
	}
	bia.act("feed", feedQ(9, "br")) // numero errado: ignorada
	if g.phase != "load" {
		t.Fatal("feed atrasado aceito")
	}
	ana.act("feed", feedQ(1, "br"))
	if g.phase != "ask" {
		t.Fatal("deveria perguntar")
	}
	if s, _ := tv.last(); strings.Contains(string(mustJSON(s.View)), `"answer"`) {
		t.Fatal("resposta vazou")
	}
	wrong := (g.q.Right + 1) % 4
	bia.act("pick", wrong)
	if s, _ := tv.last(); strings.Contains(string(mustJSON(s.View)), `"ok":true`) {
		t.Fatal("voto revelado antes da hora")
	}
	ana.act("pick", g.q.Right)
	if g.phase != "reveal" || p.Score < 5 || bia.p.Score != 0 {
		t.Fatalf("fase %s ana %d bia %d", g.phase, p.Score, bia.p.Score)
	}
	c.advance(feedReveal)
	ana.act("feed", feedQ(2, "br")) // repetida na sala: ignorada
	if g.phase != "load" {
		t.Fatal("repetida aceita")
	}
	c.advance(feedWait) // ninguem alimenta: acaba
	if r.phase != over {
		t.Fatal("deveria acabar")
	}
}

func TestBandeirasDigitar(t *testing.T) {
	m, _ := setup(t, "", bandeirasDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana := connect(t, r, p)
	ana.send(`{"type":"start","game":"bandeiras","options":{"questions":3,"mode":"digitar"}}`)
	g := r.game.(*bandeiras)
	ana.act("feed", map[string]any{"n": 1, "id": "ci", "q": "Que país é este?", "img": "https://flagcdn.com/w320/ci.png", "answers": []string{"Costa do Marfim", "Côte d'Ivoire"}, "label": "Costa do Marfim"})
	ana.act("guess", "costa do marfim")
	if g.phase != "reveal" || p.Score == 0 {
		t.Fatalf("%s %d", g.phase, p.Score)
	}
}

func TestEscadaTodos(t *testing.T) {
	m, c := setup(t, "", escadaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, p), guest(t, r, "bia")
	ana.send(`{"type":"start","game":"escada","options":{"seconds":30}}`)
	g := r.game.(*escada)
	for i := 1; i <= 5; i++ {
		ana.act("feed", feedQ(i, "q"+string(rune('a'+i))))
		if g.phase != "ask" {
			t.Fatalf("pergunta %d: %s", i, g.phase)
		}
		ana.act("pick", g.q.Right)
		if i == 5 {
			bia.act("pick", (g.q.Right+1)%4) // cai no degrau 5: leva o patamar do 4
		} else {
			bia.act("pick", g.q.Right)
		}
		c.advance(feedReveal)
	}
	if bia.p.Score != escPrize[3] || !g.ps[bia.p.ID].Out || p.Score != escPrize[4] {
		t.Fatalf("ana %d bia %d", p.Score, bia.p.Score)
	}
	// bia agora palpita; ana usa a sala e o eliminar
	ana.act("feed", feedQ(6, "q6"))
	bia.act("vote", g.q.Right)
	ana.act("life", "sala")
	ana.act("life", "eliminar")
	e := g.ps[p.ID]
	if len(e.Cut) != 2 || slices_has(e.Cut, g.q.Right) {
		t.Fatalf("eliminar: %v (certa %d)", e.Cut, g.q.Right)
	}
	if v := g.View(r, p).(escView); v.Votes == nil || v.Votes[g.q.Right] != 1 {
		t.Fatalf("sala: %+v", v.Votes)
	}
	ana.act("life", "sala")
	if _, errs := ana.last(); len(errs) != 1 {
		t.Fatal("ajuda repetida")
	}
	ana.act("stop", nil)
	if p.Score != escPrize[4] || !e.Out {
		t.Fatalf("parar: %d", p.Score)
	}
	c.advance(feedReveal)
	if r.phase != over || r.winners[0] != p.ID {
		t.Fatalf("fim: %s %v", r.phase, r.winners)
	}
}

func TestEscadaVez(t *testing.T) {
	m, c := setup(t, "", escadaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, p), guest(t, r, "bia")
	ana.send(`{"type":"start","game":"escada","options":{"mode":"vez"}}`)
	g := r.game.(*escada)
	ana.act("feed", feedQ(1, "a"))
	bia.act("pick", g.q.Right) // nao e a vez dela: nada
	if g.ps[bia.p.ID].Pick >= 0 {
		t.Fatal("fora da vez")
	}
	ana.act("pick", (g.q.Right+1)%4)
	c.advance(feedReveal)
	if g.order[g.seat] != bia.p.ID || g.step != 0 {
		t.Fatal("deveria passar para a bia")
	}
	bia.act("feed", feedQ(2, "b"))
	bia.act("life", "pular")
	c.advance(feedReveal)
	if bia.p.Score != escPrize[0] {
		t.Fatalf("pular sobe: %d", bia.p.Score)
	}
}

func slices_has(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
