package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// adGame abre uma partida com ana (anfitria) e os convidados, ja na fase de escrever.
func adGame(t *testing.T, options string, guests ...string) (*clock, *adedanha, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", adedanhaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, n := range guests {
		ph = append(ph, guest(t, r, n))
	}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"adedanha","options":` + options + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	c.advance(adDraw)
	return c, r.game.(*adedanha), ph, tv
}

// view devolve o que esta tela recebeu por ultimo.
func (x *phone) view(t *testing.T) (v adView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado novo: %+v", s)
	}
	return
}

func scores(ph []*phone) (out []int) {
	for _, x := range ph {
		out = append(out, x.p.Score)
	}
	return
}

func TestAdedanhaRodadaCompleta(t *testing.T) {
	c, g, ph, tv := adGame(t, `{"categories":["Nome","Fruta","Cor"],"rounds":1,"seconds":60}`, "bia", "caio")
	ana, bia, caio := ph[0], ph[1], ph[2]
	L := g.letter
	low := strings.ToLower(L)
	bia.act("stop", []string{L + "eatriz", ""})
	if _, errs := bia.last(); len(errs) != 1 || g.phase != "write" {
		t.Fatalf("STOP incompleto deveria ser recusado: %v %s", errs, g.phase)
	}
	bia.act("answers", []string{L + "eatriz", ""})
	if v := tv.view(t); v.Filled[bia.p.ID] != 1 || v.Mine != nil {
		t.Fatalf("telao ve so o progresso: %+v", v)
	}
	if b, _ := json.Marshal(func() snapshot { s, _ := ana.last(); return s }()); strings.Contains(string(b), "eatriz") {
		t.Fatal("ana espiou a resposta da bia")
	}
	caio.act("answers", []string{"1" + L, low + "vá", ""})
	ana.act("stop", []string{L + "na", L + " VA", L + "zul"})
	if g.phase != "stop" || g.stopper != "ana" {
		t.Fatalf("fase %s", g.phase)
	}
	bia.act("answers", []string{L + "eatriz", low + "-va", ""}) // o que ja estava digitado ainda entra
	c.advance(adGrace)

	// Nome: ana e bia (a do caio comeca com 1). Caio e bia votam contra ana.
	v := caio.view(t)
	if v.Phase != "vote" || v.Cat != 0 || len(v.Groups) != 2 {
		t.Fatalf("votacao: %+v", v)
	}
	ana.act("reject", map[string]any{"key": fold(L + "na"), "on": true}) // nao vale votar na propria
	bia.act("reject", map[string]any{"key": fold(L + "na"), "on": true})
	if v = tv.view(t); v.Groups[0].No != 1 || v.Groups[0].Rejected {
		t.Fatalf("1 de 2 nao e maioria: %+v", v.Groups[0])
	}
	caio.act("reject", map[string]any{"key": fold(L + "na"), "on": true})
	for _, x := range ph {
		x.act("ready", nil)
	}
	if !slices.Equal(scores(ph), []int{0, adAlone, 0}) { // sobrou so a da bia
		t.Fatalf("nome: %v", scores(ph))
	}
	// Fruta: "va" com espaco e hifen sao respostas diferentes de "Xva"
	v = tv.view(t)
	if v.Cat != 1 || len(v.Groups) != 2 {
		t.Fatalf("fruta: %+v", v)
	}
	c.advance(adVote) // tempo esgotado tambem fecha
	if !slices.Equal(scores(ph), []int{adRepeated, adAlone + adRepeated, adUnique}) {
		t.Fatalf("fruta: %v", scores(ph))
	}
	c.advance(adVote) // Cor: so ana respondeu
	v = tv.view(t)
	if v.Phase != "result" || v.Gained[ana.p.ID] != adRepeated+adAlone {
		t.Fatalf("resultado: %+v", v)
	}
	c.advance(adResult)
	if s, _ := tv.last(); s.Phase != over || len(s.Winners) != 2 { // ana e bia com 20
		t.Fatalf("fim: %+v", s)
	}
}

func TestAdedanhaSemRepetirLetraNemTravar(t *testing.T) {
	c, g, _, tv := adGame(t, `{"rounds":10,"seconds":30}`, "bia")
	seen := map[string]bool{}
	for i := range 10 {
		if seen[g.letter] || g.phase != "write" {
			t.Fatalf("rodada %d: %s %s", i, g.letter, g.phase)
		}
		seen[g.letter] = true
		c.advance(30 * time.Second) // ninguem escreveu nada
		c.advance(adGrace)
		if v := tv.view(t); v.Phase != "result" { // sem respostas, nao ha o que votar
			t.Fatalf("got %+v", v)
		}
		c.advance(adResult + adDraw)
	}
	if s, _ := tv.last(); s.Phase != over || s.Winners != nil || len(c.jobs) != 0 {
		t.Fatalf("fim: %+v, relogios %d", s, len(c.jobs))
	}
}

func TestAdedanhaSaidas(t *testing.T) {
	c, g, ph, _ := adGame(t, `{"categories":["Nome"],"rounds":2}`, "bia", "caio")
	for _, x := range ph {
		x.act("answers", []string{g.letter + x.p.Name})
	}
	c.advance(90*time.Second + adGrace)
	ph[0].act("ready", nil)
	ph[1].act("ready", nil)
	ph[2].send(`{"type":"leave"}`) // so faltava ele
	if g.phase != "result" || !slices.Equal(scores(ph[:2]), []int{adUnique, adUnique}) {
		t.Fatalf("fase %s %v", g.phase, scores(ph))
	}
	ph[1].send(`{"type":"leave"}`)
	if s, _ := ph[0].last(); s.Phase != over {
		t.Fatalf("sozinho, a partida acaba: %+v", s)
	}
}

func TestAdedanhaOpcoes(t *testing.T) {
	for raw, ok := range map[string]bool{
		``: true, `null`: true, `{"categories":[" Time de futebol ","time de FUTEBOL",""]}`: true,
		`{"categories":[]}`: false, `{"categories":["  "]}`: false, `[1]`: false,
		`{"categories":["1","2","3","4","5","6","7","8","9","10","11"]}`: false,
	} {
		g, err := adedanhaDef().New(json.RawMessage(raw))
		if (err == nil) != ok {
			t.Errorf("%s: %v", raw, err)
		}
		if strings.Contains(raw, "futebol") && len(g.(*adedanha).opt.Categories) != 1 {
			t.Errorf("repetidas: %v", g.(*adedanha).opt.Categories)
		}
	}
}

func TestFold(t *testing.T) {
	for in, want := range map[string]string{
		"  Pão-de-Açúcar! ": "pao de acucar", "MAÇÃ": "maca", "mac\u0327a\u0303": "maca", "Nº 5": "nº 5", "🍌": "",
	} {
		if got := fold(in); got != want && !(in == "Nº 5" && got != "") {
			t.Errorf("%q: %q", in, got)
		}
	}
	if got := tidy("  a\x00b   c ", 3); got != "a b" {
		t.Errorf("tidy: %q", got)
	}
}
