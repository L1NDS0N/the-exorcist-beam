package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func fbStart(t *testing.T, def Def, id, options string, guests ...string) (*clock, *Room, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", def)
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, n := range guests {
		ph = append(ph, guest(t, r, n))
	}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"` + id + `","options":` + options + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r, ph, tv
}

func (x *phone) fc(t *testing.T) (v fcView, raw string) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	json.Unmarshal(b, &v)
	return v, string(b)
}

func TestForcaCompetitivo(t *testing.T) {
	_, r, ph, tv := fbStart(t, forcaDef(), "forca", `{"mode":"comp","rounds":1,"seconds":20}`, "bia")
	g := r.game.(*forca)
	g.card = card{Word: "Pão-doce", Theme: "Comida"}
	ana, bia := ph[0], ph[1]
	if g.turn != ana.p.ID {
		t.Fatalf("vez: %s", g.turn)
	}
	bia.refused(t, "letter", "a")
	ana.refused(t, "letter", "ab")
	ana.act("letter", "Ã") // sem acento: abre o Ã
	v, raw := tv.fc(t)
	if strings.Join(v.Mask, "") != "_Ã_-____" || strings.Contains(strings.ToLower(raw), "doce") {
		t.Fatalf("mascara: %v %s", v.Mask, raw)
	}
	ana.refused(t, "letter", "a") // ja foi
	ana.act("letter", "z")        // errou: passa a vez
	if g.turn != bia.p.ID || g.misses != 1 {
		t.Fatalf("passou? %s %d", g.turn, g.misses)
	}
	bia.act("solve", "pao doce")
	if v, _ := tv.fc(t); v.Phase != "reveal" || v.Word != "PÃO-DOCE" || v.Solver != bia.p.ID {
		t.Fatalf("fim: %+v", v)
	}
	if !slices.Equal(scores(ph), []int{1, fcSolve + 5}) { // p, o, d, c, e escondidas
		t.Fatalf("pontos %v", scores(ph))
	}
}

func TestForcaCooperativo(t *testing.T) {
	c, r, ph, tv := fbStart(t, forcaDef(), "forca", `{"mode":"coop","rounds":1,"seconds":20}`, "bia", "caio")
	g := r.game.(*forca)
	g.card = card{Word: "gato", Theme: ""}
	ph[0].act("letter", "x")
	ph[1].act("letter", "g")
	if v, _ := tv.fc(t); len(v.Voted) != 2 || len(v.Used) != 0 {
		t.Fatalf("votos: %+v", v)
	}
	ph[2].act("letter", "x") // maioria: x
	if g.misses != 1 || !slices.Equal(g.used, []string{"x"}) {
		t.Fatalf("maioria %v", g.used)
	}
	c.advance(20e9) // ninguem votou: o fantasma avanca
	if g.misses != 2 {
		t.Fatalf("timeout %d", g.misses)
	}
	for _, l := range []string{"g", "a", "t", "o"} {
		for _, x := range ph {
			x.act("letter", l)
		}
	}
	if !g.won || !slices.Equal(scores(ph), []int{6, 6, 6}) {
		t.Fatalf("venceu? %v %v", g.won, scores(ph))
	}
}

func TestForcaFantasmaEscapa(t *testing.T) {
	_, r, ph, _ := fbStart(t, forcaDef(), "forca", `{"mode":"comp","rounds":1}`)
	g := r.game.(*forca)
	g.card = card{Word: "sol", Theme: ""}
	for _, l := range "abcdefg" {
		ph[0].act("letter", string(l))
	}
	if g.phase != "reveal" || g.won {
		t.Fatalf("deveria perder: %s", g.phase)
	}
}

func (x *phone) bg(t *testing.T) (v bgView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	json.Unmarshal(b, &v)
	return
}

func TestBingoCartelas(t *testing.T) {
	_, r, ph, _ := fbStart(t, bingoDef(), "bingo", `{"seconds":0}`, "bia")
	g := r.game.(*bingo)
	a, b := g.sheets[ph[0].p.ID], g.sheets[ph[1].p.ID]
	if a.cells == b.cells || a.cells[12] != bgFree {
		t.Fatal("cartelas iguais ou sem centro livre")
	}
	for i, c := range a.cells {
		if i != 12 && c/15 != i%5 {
			t.Fatalf("coluna errada: casa %d = %d", i, c+1)
		}
	}
}

func TestBingoValidacao(t *testing.T) {
	c, r, ph, tv := fbStart(t, bingoDef(), "bingo", `{"seconds":0,"mark":"manual"}`, "bia")
	g := r.game.(*bingo)
	ana, bia := ph[0], ph[1]
	bia.refused(t, "draw", nil) // so o anfitriao
	ana.act("bingo", nil)       // falso
	if s := g.sheets[ana.p.ID]; s.block != bgPenalty {
		t.Fatal("sem castigo")
	}
	ana.refused(t, "bingo", nil)
	s := g.sheets[ana.p.ID]
	row := []int{s.cells[10], s.cells[11], s.cells[13], s.cells[14]} // linha do meio
	g.order = append(row, slices.DeleteFunc(slices.Clone(g.order), func(x int) bool { return slices.Contains(row, x) })...)
	ana.refused(t, "mark", 0)
	for range 4 {
		ana.act("draw", nil)
	}
	if v := tv.bg(t); v.Count != 4 || v.Last == "" || len(v.History) != 4 {
		t.Fatalf("telao: %+v", v)
	}
	ana.act("bingo", nil) // manual: nao marcou ainda
	ana.act("draw", nil)  // passa o castigo
	ana.act("draw", nil)
	ana.act("draw", nil)
	c.advance(2e9) // limite de mensagens por segundo
	for _, i := range []int{10, 11, 13, 14} {
		ana.act("mark", i)
	}
	ana.act("bingo", nil)
	if g.phase != "won" || g.winner != ana.p.ID || !slices.Equal(g.line, []int{10, 11, 12, 13, 14}) {
		t.Fatalf("bingo: %s %v", g.phase, g.line)
	}
	c.advance(bgReveal)
	if r.phase != over {
		t.Fatal("nao acabou")
	}
}

func TestBingoTematico(t *testing.T) {
	_, err := bingoDef().New(json.RawMessage(`{"theme":"meu","words":"a,b,c"}`))
	if err == nil {
		t.Fatal("poucos itens")
	}
	c, r, _, tv := fbStart(t, bingoDef(), "bingo", `{"theme":"emoji","seconds":5}`)
	c.advance(10e9)
	if v := tv.bg(t); v.Count != 2 || !v.Themed || len(r.game.(*bingo).order) != len(bgEmoji) {
		t.Fatalf("auto: %+v", v)
	}
}
