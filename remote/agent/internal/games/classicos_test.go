package games

import (
	"strings"
	"testing"
	"time"
)

func phoneOf(ph []*phone, id string) *phone { return byIDPhone(ph, id) }

func TestBatataCategorias(t *testing.T) {
	c, r, ph, tv := startMatch(t, batataDef(), `{"lives":1,"min":10,"max":10,"categories":[{"id":"frutas","title":"Fruta","letters":"m"}]}`, "bia", "caio")
	g := r.game.(*batata)
	if g.cat.Title != "Fruta" || g.letter != "M" {
		t.Fatalf("categoria/letra: %+v %s", g.cat, g.letter)
	}
	if s, _ := tv.last(); s.Deadline != 0 {
		t.Fatal("pavio secreto vazou no telao")
	}
	holder := phoneOf(ph, g.turn)
	other := ph[0]
	if other == holder {
		other = ph[1]
	}
	if other != ph[0] {
		other.refused(t, "answer", map[string]any{"word": "manga"})
	}
	holder.refused(t, "answer", map[string]any{"word": "banana"}) // letra errada
	holder.ok(t, "answer", map[string]any{"word": "Manga", "known": true})
	if g.turn == holder.p.ID || len(g.round) != 1 || !g.round[0].Known {
		t.Fatalf("passou? %+v", g)
	}
	next := phoneOf(ph, g.turn)
	next.refused(t, "answer", map[string]any{"word": "manga"}) // repetida
	next.ok(t, "answer", map[string]any{"word": "mexirica"})
	ph[0].ok(t, "veto", nil) // anfitriao anula: volta para quem respondeu
	if g.turn != next.p.ID || !g.round[1].No {
		t.Fatalf("veto: %+v", g.round)
	}
	ph[0].ok(t, "said", nil) // respondeu em voz alta (sem celular)
	boom := g.turn
	c.advance(10 * time.Second)
	if g.phase != "boom" || g.boomed != boom || g.lives[boom] != 0 {
		t.Fatalf("estouro: %+v", g)
	}
	c.advance(bqBoom)
	if len(g.alive(r)) != 2 || g.phase != "fuse" {
		t.Fatalf("nova rodada: %+v", g)
	}
}

func TestCostasPalavraSoParaASala(t *testing.T) {
	c, r, ph, tv := startMatch(t, costasDef(), `{"seconds":45,"skips":1,"level":"facil"}`, "bia", "caio")
	g := r.game.(*costas)
	g.guesser = ph[1].p.ID // quem adivinha nao e o anfitriao
	gs, room := ph[1], ph[2]
	room.refused(t, "go", nil)
	ph[0].ok(t, "go", nil) // o anfitriao comeca por quem esta sem celular
	c.advance(csHide)
	view := func(x *phone) csView {
		s, _ := x.last()
		v, _ := s.View.(map[string]any)
		out := csView{}
		if w, ok := v["word"].(string); ok {
			out.Word = w
		}
		return out
	}
	if view(tv).Word == "" || view(room).Word == "" {
		t.Fatal("telao e sala deveriam ver a palavra")
	}
	if view(gs).Word != "" {
		t.Fatal("palavra vazou para quem esta de costas")
	}
	gs.refused(t, "hit", nil)
	room.ok(t, "hit", nil)
	if gs.p.Score != csHitPts || room.p.Score != csHelper {
		t.Fatalf("pontos: %d %d", gs.p.Score, room.p.Score)
	}
	room.ok(t, "skip", nil)
	room.refused(t, "skip", nil)
	c.advance(45 * time.Second)
	if g.phase != "end" || len(g.words) != 3 {
		t.Fatalf("fim da vez: %+v", g.words)
	}
}

func TestDominoDePalavras(t *testing.T) {
	c, r, ph, _ := startMatch(t, dominoDef(), `{"seconds":10,"start":"casa"}`, "bia", "caio")
	g := r.game.(*domino)
	first := phoneOf(ph, g.turn)
	first.refused(t, "word", map[string]any{"word": "bola"})
	first.refused(t, "word", map[string]any{"word": "casa"}) // nem comeca com sa
	first.ok(t, "word", map[string]any{"word": "sapato", "known": true})
	second := phoneOf(ph, g.turn)
	if second == first {
		t.Fatal("a vez nao passou")
	}
	second.ok(t, "word", map[string]any{"word": "tomate"})
	third := phoneOf(ph, g.turn)
	third.refused(t, "word", map[string]any{"word": "sapato"}) // nao comeca com te
	ph[0].ok(t, "veto", nil)                                   // "tomate" nao vale: second sai
	if g.alive[second.p.ID] || g.last() != "sapato" || g.phase != "out" {
		t.Fatalf("veto: %+v", g)
	}
	c.advance(dmOut)
	stuck := g.turn
	c.advance(10 * time.Second) // travou
	if g.alive[stuck] {
		t.Fatal("quem travou deveria sair")
	}
	c.advance(dmOut)
	if s, _ := ph[0].last(); s.Phase != "over" {
		t.Fatalf("deveria acabar: %s", s.Phase)
	}
}

func TestStopDeImagens(t *testing.T) {
	if _, err := stopimgDef().New([]byte(`{"images":[{"url":"https://evil.example/x.jpg"}]}`)); err == nil {
		t.Fatal("so aceita imagens do Wikimedia")
	}
	img := `{"url":"https://upload.wikimedia.org/wikipedia/commons/thumb/a/ab/X.jpg/1280px-X.jpg","title":"Feira"}`
	c, r, ph, _ := startMatch(t, stopimgDef(), `{"letters":3,"rounds":1,"seconds":30,"images":[`+img+`]}`, "bia")
	g := r.game.(*stopimg)
	c.advance(siShow)
	ans := func(a string) []string {
		var out []string
		for _, l := range g.letters {
			out = append(out, strings.ToLower(l)+a)
		}
		return out
	}
	ph[1].refused(t, "stop", []string{"x"})
	ph[0].ok(t, "answers", ans("xa"))
	ph[1].ok(t, "stop", ans("yb"))
	c.advance(siGrace)
	if g.phase != "vote" || len(g.groups) != 2 {
		t.Fatalf("conferencia: %+v", g)
	}
	ph[0].ok(t, "reject", map[string]any{"key": g.groups[1].Key, "on": true}) // sala recusa a da bia
	ph[0].ok(t, "judge", map[string]any{"key": g.groups[1].Key, "ok": 1})     // anfitriao aceita mesmo assim
	ph[1].refused(t, "judge", map[string]any{"key": g.groups[0].Key, "ok": -1})
	ph[0].ok(t, "ready", true) // anfitriao fecha a letra
	if ph[0].p.Score != siUnique || ph[1].p.Score != siUnique {
		t.Fatalf("pontos: %d %d", ph[0].p.Score, ph[1].p.Score)
	}
}
