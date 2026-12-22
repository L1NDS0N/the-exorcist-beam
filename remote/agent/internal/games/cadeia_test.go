package games

import (
	"encoding/json"
	"testing"
)

func (x *phone) cd(t *testing.T) (v cdView) {
	t.Helper()
	if err := json.Unmarshal([]byte(viewJSON(x)), &v); err != nil || v.Phase == "" {
		t.Fatalf("sem estado: %s", viewJSON(x))
	}
	x.last()
	return
}

var dot = []map[string]any{{"c": 0, "w": 2, "p": []int{500, 500, 510, 510}}}

func TestCadeiaFraseDesenhoFraseERevelacao(t *testing.T) {
	c, r, ph, tv := startGame(t, cadeiaDef(), `{}`, "bia", "caio")
	g := r.game.(*cadeia)
	ana, bia, caio := ph[0], ph[1], ph[2]
	if v := ana.cd(t); v.Draw || v.Prompt != nil || v.Steps != 3 {
		t.Fatalf("passo 0: %+v", v)
	}
	ana.act("text", "gato de chapéu")
	bia.act("text", "pizza voadora")
	ana.refused(t, "drawing", dot)
	caio.act("text", "  ")
	if g.step != 0 {
		t.Fatal("caio mandou vazio")
	}
	c.advance(45e9) // caio fica em branco
	v := ana.cd(t)
	if g.step != 1 || !v.Draw || v.Prompt == nil || v.Prompt.Text != "pizza voadora" {
		t.Fatalf("ana desenha a frase da bia: %+v", v.Prompt)
	}
	if tvv := tv.cd(t); tvv.Prompt != nil {
		t.Fatal("telao nao ve nada no meio")
	}
	ana.refused(t, "drawing", []any{})
	ana.act("drawing", dot)
	bia.act("drawing", dot)
	caio.act("drawing", dot)
	if g.step != 2 {
		t.Fatal("todos desenharam")
	}
	if v = caio.cd(t); v.Draw || v.Prompt == nil || len(v.Prompt.Strokes) != 1 {
		t.Fatalf("caio descreve: %+v", v)
	}
	ana.act("text", "a")
	bia.act("text", "b")
	caio.act("text", "c")
	v = tv.cd(t)
	if v.Phase != "show" || v.Owner != ana.p.ID || len(v.Items) != 1 || v.Items[0].Text != "gato de chapéu" {
		t.Fatalf("revelacao: %+v", v)
	}
	ana.refused(t, "star", 0)
	c.advance(cdStepShow)
	bia.act("star", 1)
	caio.refused(t, "star", 1) // o desenho e dele
	ana.act("star", 1)
	ana.send(`{"type":"act","kind":"next"}`)
	if g.shown != 3 {
		t.Fatalf("passos: %d", g.shown)
	}
	c.advance(cdChainEnd)
	if g.chain != 1 {
		t.Fatal("proxima corrente")
	}
	author := g.chains[0][1].author
	if p := r.byID(author); p.Score != 2 {
		t.Fatalf("estrelas: %d", p.Score)
	}
	c.advance(2*(2*cdStepShow+cdChainEnd) + 1e9)
	if s, _ := tv.last(); s.Phase != over {
		t.Fatalf("fim: %s", s.Phase)
	}
}

func TestCadeiaLimitesDoDesenho(t *testing.T) {
	big := make([]int, 2*(sketchMaxPoints+1))
	raw, _ := json.Marshal([]map[string]any{{"c": 0, "w": 1, "p": big}})
	if _, err := parseSketch(raw); err == nil {
		t.Fatal("desenho grande demais")
	}
	raw, _ = json.Marshal([]map[string]any{{"c": 0, "w": 1, "p": []int{1, 2, 3}}})
	if _, err := parseSketch(raw); err == nil {
		t.Fatal("pontos impares")
	}
}
