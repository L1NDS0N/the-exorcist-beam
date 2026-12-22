package games

import (
	"encoding/json"
	"slices"
	"testing"
)

func (x *phone) mm(t *testing.T) (v memeView) {
	t.Helper()
	x.r.mu.Lock()
	b, _ := json.Marshal(x.r.snapshotLocked(x.p).View)
	x.r.mu.Unlock()
	x.last()
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado: %s", b)
	}
	return
}

func memeGame(t *testing.T) (*clock, *memes, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", memesDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p), guest(t, r, "bia"), guest(t, r, "caio")}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"memes","options":{"rounds":2,"seconds":30}}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r.game.(*memes), ph, tv
}

func idxOf(v memeView, top string) int {
	return slices.IndexFunc(v.Entries, func(e memeCaption) bool { return e.Top == top })
}

func TestMemesLegendaVotoEPonto(t *testing.T) {
	c, g, ph, tv := memeGame(t)
	ana, bia, caio := ph[0], ph[1], ph[2]
	v := tv.mm(t)
	if v.Phase != "write" || v.Template == "" || !slices.Contains(memeTemplates, v.Template) {
		t.Fatalf("inicio: %+v", v)
	}
	ana.act("caption", map[string]string{"top": "  quando o  wifi ", "bottom": "cai"})
	bia.act("caption", map[string]string{"top": "eu", "bottom": "segunda"})
	if v = tv.mm(t); len(v.Entries) != 0 || !slices.Equal(v.Done, []string{ana.p.ID, bia.p.ID}) {
		t.Fatalf("telao nao ve legendas antes da hora: %+v", v)
	}
	if v = ana.mm(t); v.Mine == nil || v.Mine.Top != "quando o wifi" {
		t.Fatalf("minha legenda: %+v", v.Mine)
	}
	caio.act("caption", map[string]string{"top": "caio", "bottom": ""})
	v = tv.mm(t)
	if v.Phase != "vote" || len(v.Entries) != 3 || v.Entries[0].Author != "" {
		t.Fatalf("votacao anonima: %+v", v)
	}
	va := ana.mm(t)
	ana.refused(t, "vote", idxOf(va, "quando o wifi"))
	ana.act("vote", idxOf(va, "eu"))
	caio.act("vote", idxOf(va, "quando o wifi")) // muda de ideia
	caio.act("vote", idxOf(va, "eu"))
	if g.phase != "vote" {
		t.Fatal("falta a bia")
	}
	bia.act("vote", idxOf(va, "caio"))
	v = tv.mm(t)
	if v.Phase != "reveal" || !slices.Equal(v.Winners, []string{bia.p.ID}) || v.Entries[idxOf(v, "eu")].Votes != 2 {
		t.Fatalf("resultado: %+v", v)
	}
	if !slices.Equal(scores(ph), []int{0, 1, 0}) {
		t.Fatalf("pontos: %v", scores(ph))
	}
	first := v.Template
	c.advance(memeRevealFor)
	if v = tv.mm(t); v.Round != 2 || v.Phase != "write" || v.Template == first {
		t.Fatalf("rodada 2: %+v", v)
	}
	// so um escreveu: o tempo acaba, mostra a legenda e ninguem pontua sem voto
	caio.act("caption", map[string]string{"top": "sozinho"})
	c.advance(30e9)
	if v = tv.mm(t); v.Phase != "reveal" || len(v.Winners) != 0 || len(v.Entries) != 1 {
		t.Fatalf("sem disputa: %+v", v)
	}
	c.advance(memeRevealFor)
	if s, _ := tv.last(); s.Phase != over || !slices.Equal(s.Winners, []string{bia.p.ID}) {
		t.Fatalf("fim: %+v", s)
	}
}
