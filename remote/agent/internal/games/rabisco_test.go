package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func (x *phone) rb(t *testing.T) (v rbView) {
	t.Helper()
	if err := json.Unmarshal([]byte(viewJSON(x)), &v); err != nil || v.Phase == "" {
		t.Fatalf("sem estado: %s", viewJSON(x))
	}
	x.last()
	return
}

func TestRabiscoDesenhoAoVivoEPontos(t *testing.T) {
	c, r, ph, tv := startGame(t, rabiscoDef(), `{"laps":1,"seconds":80}`, "bia", "caio")
	g := r.game.(*rabisco)
	ana, bia, caio := ph[0], ph[1], ph[2]
	if g.drawer != ana.p.ID {
		t.Fatalf("ana desenha primeiro: %s", g.drawer)
	}
	word := g.card.Word
	if v := tv.rb(t); v.Word != "" || v.Mask == "" {
		t.Fatalf("telao nao ve a palavra: %+v", v)
	}
	if v := ana.rb(t); v.Word != strings.ToUpper(word) {
		t.Fatalf("quem desenha ve: %+v", v)
	}
	bia.refused(t, "line", map[string]any{"c": 1, "w": 2, "p": []int{1, 1}, "new": true})
	ana.act("line", map[string]any{"c": 1, "w": 2, "p": []int{10, 10, 20, 20}, "new": true})
	ana.act("line", map[string]any{"c": 1, "w": 2, "p": []int{30, 5000}})
	ana.act("line", map[string]any{"c": 9, "w": 0, "p": []int{1, 2}, "new": true})
	v := tv.rb(t)
	if len(v.Strokes) != 2 || !slices.Equal(v.Strokes[0].P, []int{10, 10, 20, 20, 30, 1000}) || v.Strokes[1].C != 7 || v.Strokes[1].W != 1 {
		t.Fatalf("tracos: %+v", v.Strokes)
	}
	if bv := bia.rb(t); len(bv.Strokes) != 0 {
		t.Fatal("quem chuta nao recebe os tracos (olha o telao)")
	}
	ana.act("undo", nil)
	if len(g.strokes) != 1 {
		t.Fatal("desfazer")
	}
	bia.act("guess", "zzz")
	bia.refused(t, "guess", "yyy") // um por segundo
	c.advance(10e9)
	bia.act("guess", " "+strings.ToUpper(word)+" ")
	if bia.p.Score != 9 || ana.p.Score != 1 {
		t.Fatalf("10 s de 80: bia %d, ana %d", bia.p.Score, ana.p.Score)
	}
	if v := bia.rb(t); v.Word == "" || len(v.Guesses) != 1 {
		t.Fatalf("quem acertou ve a palavra: %+v", v)
	}
	bia.refused(t, "guess", word)
	caio.act("guess", word)
	if g.phase != "reveal" || caio.p.Score != 8 || ana.p.Score != 2 {
		t.Fatalf("todos acertaram: %s caio %d ana %d", g.phase, caio.p.Score, ana.p.Score)
	}
	c.advance(rbReveal)
	if g.drawer != bia.p.ID || g.phase != "draw" || len(g.strokes) != 0 {
		t.Fatalf("vez da bia: %s", g.drawer)
	}
	first := g.card.Word
	bia.act("skip", nil) // troca a palavra antes de desenhar
	if g.skips != rbSkips-1 || g.phase != "draw" || g.card.Word == first {
		t.Fatalf("pular: %d %s", g.skips, g.card.Word)
	}
	c.advance(80e9) // ninguem acertou
	if g.phase != "reveal" || bia.p.Score != 9 {
		t.Fatalf("tempo: %s", g.phase)
	}
	c.advance(rbReveal)
	if g.drawer != caio.p.ID {
		t.Fatal("vez do caio")
	}
	caio.send(`{"type":"leave"}`) // sai quem desenha
	if g.phase != "reveal" {
		t.Fatal("saiu quem desenhava: revela")
	}
	c.advance(rbReveal)
	if s, _ := tv.last(); s.Phase != over {
		t.Fatalf("fim: %+v", s.Phase)
	}
}

func TestRabiscoMascara(t *testing.T) {
	if m := mask("pé-de-moleque x"); m != "_ _ - _ _ - _ _ _ _ _ _ _   _" {
		t.Fatalf("%q", m)
	}
}
