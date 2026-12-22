package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func qsGame(t *testing.T, options string) (*clock, *quemsou, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", quemsouDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p), guest(t, r, "bia"), guest(t, r, "caio")}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"quemsou","options":` + options + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r.game.(*quemsou), ph, tv
}

func (x *phone) qs(t *testing.T) (v qsView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado novo: %+v", s)
	}
	return
}

func TestQuemSouEuRodizioEPontos(t *testing.T) {
	c, g, ph, tv := qsGame(t, `{"deck":"animais","seconds":30,"laps":1}`)
	ana, bia, caio := ph[0], ph[1], ph[2]
	if v := tv.qs(t); v.Phase != "ready" || v.Guesser != ana.p.ID || v.Word != "" {
		t.Fatalf("pronto: %+v", v)
	}
	c.advance(qsReady)
	word := g.card.Word
	if v := tv.qs(t); v.Phase != "guess" || v.Word != word || v.Theme != "Animais" {
		t.Fatalf("telao: %+v", v)
	}
	// o celular de quem adivinha nunca recebe a palavra
	if s, _ := ana.last(); func() bool { b, _ := json.Marshal(s); return strings.Contains(string(b), word) }() {
		t.Fatal("a palavra vazou para quem adivinha")
	}
	bia.act("answer", "sim")
	caio.act("answer", "nao")
	caio.act("answer", "talvez") // muda de ideia
	if v := bia.qs(t); v.Word != word || v.Answers["sim"] != 1 || v.Answers["talvez"] != 1 || v.Mine != "sim" {
		t.Fatalf("respostas: %+v", v)
	}
	ana.refused(t, "answer", "sim")
	bia.refused(t, "hit", nil)
	bia.refused(t, "answer", "quem sabe")
	ana.act("hit", nil)
	if v := tv.qs(t); v.Hits != 1 || v.Count != 1 || v.Answers["sim"] != 0 || v.Word == word {
		t.Fatalf("acertou: proxima carta e respostas zeradas: %+v", v)
	}
	ana.act("pass", nil)
	ana.act("hit", nil)
	c.advance(30e9)
	v := ana.qs(t)
	if v.Phase != "reveal" || len(v.Done) != 4 || !v.Done[0].Hit || v.Done[1].Hit || !v.Done[2].Hit || v.Done[3].Hit {
		t.Fatalf("fim da vez: %+v", v)
	}
	if !slices.Equal(scores(ph), []int{2, 0, 0}) {
		t.Fatalf("pontos: %v", scores(ph))
	}
	// rodizio: bia, depois caio, depois acaba
	c.advance(qsReveal)
	if v = tv.qs(t); v.Guesser != bia.p.ID || v.Hits != 0 {
		t.Fatalf("vez da bia: %+v", v)
	}
	c.advance(qsReady)
	bia.act("hit", nil)
	c.advance(30e9)
	c.advance(qsReveal)
	if v = tv.qs(t); v.Guesser != caio.p.ID {
		t.Fatalf("vez do caio: %+v", v)
	}
	c.advance(qsReady)
	c.advance(30e9)
	c.advance(qsReveal)
	if s, _ := tv.last(); s.Phase != over || !slices.Equal(s.Winners, []string{ana.p.ID}) {
		t.Fatalf("fim: %+v", s)
	}
}

func TestQuemSouEuBaralhos(t *testing.T) {
	for _, d := range qsDecks {
		if n := len(qsCards(d.ID)); n < 20 {
			t.Errorf("%s: %d cartas", d.ID, n)
		}
	}
	if _, err := quemsouDef().New(json.RawMessage(`{"deck":"xyz"}`)); err == nil {
		t.Error("baralho desconhecido aceito")
	}
}
