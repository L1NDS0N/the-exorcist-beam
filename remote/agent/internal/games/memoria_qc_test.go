package games

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func jmImgs(n int) string {
	var s []string
	for i := range n {
		s = append(s, fmt.Sprintf(`{"img":"https://flagcdn.com/w320/a%d.png","label":"x%d"}`, i, i))
	}
	return "[" + strings.Join(s, ",") + "]"
}

func (x *phone) jm(t *testing.T) (v jmView, raw string) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	json.Unmarshal(b, &v)
	return v, string(b)
}

func TestMemoriaTurnos(t *testing.T) {
	c, r, ph, tv := fbStart(t, memoriaDef(), "memoria", `{"grid":"4x4","images":`+jmImgs(8)+`}`, "bia")
	g := r.game.(*memoria)
	ana, bia := ph[0], ph[1]
	if v, raw := tv.jm(t); len(v.Cards) != 16 || strings.Contains(raw, "flagcdn") {
		t.Fatalf("cartas viradas vazaram: %s", raw)
	}
	pos := func(pair int) (a, b int) {
		a, b = -1, -1
		for i, c := range g.cards {
			if c == pair {
				if a < 0 {
					a = i
				} else {
					b = i
				}
			}
		}
		return
	}
	bia.refused(t, "flip", 0)
	a, b := pos(0)
	ana.act("flip", a)
	ana.act("flip", b)
	if ana.p.Score != 1 || g.current() != ana.p.ID {
		t.Fatalf("par: %d %s", ana.p.Score, g.current())
	}
	// erra: espia e passa a vez
	a1, _ := pos(1)
	a2, _ := pos(2)
	ana.act("flip", a1)
	ana.act("flip", a2)
	if v, _ := tv.jm(t); v.Phase != "peek" || v.Cards[a1].Img == "" {
		t.Fatalf("espiar: %+v", v.Phase)
	}
	c.advance(jmPeek)
	if g.current() != bia.p.ID || g.phase != "play" {
		t.Fatal("nao passou a vez")
	}
	// anfitriao vira por bia (sem celular)
	x, y := pos(3)
	ana.act("flip", x)
	ana.act("flip", y)
	if bia.p.Score != 1 {
		t.Fatalf("anfitriao por bia: %d", bia.p.Score)
	}
	for p := 1; p < 8; p++ {
		if p == 3 {
			continue
		}
		x, y := pos(p)
		bia.act("flip", x)
		bia.act("flip", y)
	}
	if r.phase != over {
		t.Fatal("deveria acabar")
	}
}

func TestMemoriaCoopEValidacao(t *testing.T) {
	m, _ := setup(t, "", memoriaDef())
	_ = m
	if _, err := memoriaDef().New(json.RawMessage(`{"grid":"6x6","images":` + jmImgs(8) + `}`)); err == nil {
		t.Fatal("faltam imagens")
	}
	if _, err := memoriaDef().New(json.RawMessage(`{"images":[{"img":"https://evil.com/a.png"}]}`)); err == nil {
		t.Fatal("host proibido")
	}
	c, r, _, _ := fbStart(t, memoriaDef(), "memoria", `{"mode":"coop","seconds":30,"images":`+jmImgs(8)+`}`, "bia")
	c.advance(31 * time.Second)
	if r.phase != over {
		t.Fatal("tempo do coop")
	}
}

func (x *phone) qc(t *testing.T) (v qcView, raw string) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	json.Unmarshal(b, &v)
	return v, string(b)
}

const qcItems = `[{"img":"https://upload.wikimedia.org/wikipedia/commons/a/ab/Girafa.jpg","name":"Girafa","cat":"animais"},{"img":"https://flagcdn.com/w640/br.png","name":"Brasil","answers":["Brazil"],"cat":"bandeiras"}]`

func TestQuebraCabecaCelular(t *testing.T) {
	c, r, ph, tv := fbStart(t, quebracabecaDef(), "quebracabeca", `{"seconds":24,"pieces":"6x4","items":`+qcItems+`}`, "bia", "caio")
	g := r.game.(*quebracabeca)
	ana, bia, caio := ph[0], ph[1], ph[2]
	if _, raw := bia.qc(t); strings.Contains(raw, "Girafa") || strings.Contains(raw, "wikimedia") {
		t.Fatalf("segredo no celular: %s", raw)
	}
	if v, _ := tv.qc(t); v.Img == "" || v.Name != "" || len(v.Open) != 1 {
		t.Fatalf("telao: %+v", v)
	}
	c.advance(5 * time.Second) // 1 peca por segundo
	if g.open != 6 {
		t.Fatalf("pecas: %d", g.open)
	}
	bia.refused(t, "guess", "gira") // quase
	if !g.guesses[0].Close {
		t.Fatal("deveria ser quase")
	}
	caio.act("guess", "gifara") // erro de digitacao curto: nao vale sozinho
	if g.winner != "" {
		t.Fatal("nao devia valer")
	}
	ana.act("accept", 0) // anfitriao aceita o palpite de bia
	if g.winner != bia.p.ID || bia.p.Score != g.worth(6) || g.phase != "reveal" {
		t.Fatalf("contestacao: %s %d", g.winner, bia.p.Score)
	}
	c.advance(qcReveal)
	caio.act("guess", "brazil")
	if caio.p.Score != 12 {
		t.Fatalf("pontos: %d", caio.p.Score)
	}
	c.advance(qcReveal)
	if r.phase != over {
		t.Fatal("fim")
	}
}

func TestQuebraCabecaDealer(t *testing.T) {
	c, r, ph, tv := fbStart(t, quebracabecaDef(), "quebracabeca", `{"mode":"dealer","seconds":24,"offline":["Vovó","Tio"],"items":`+qcItems+`}`, "bia")
	g := r.game.(*quebracabeca)
	ana, bia := ph[0], ph[1]
	c.advance(time.Second)
	if v, _ := ana.qc(t); v.Name != "Girafa" || v.Img == "" {
		t.Fatalf("dealer ve tudo: %+v", v)
	}
	if v, _ := bia.qc(t); v.Name != "" || v.Img != "" {
		t.Fatal("jogador nao ve")
	}
	bia.act("mark", "off:0") // so o anfitriao marca
	if g.winner != "" {
		t.Fatal("jogador marcou")
	}
	ana.act("mark", "off:0")
	if v, _ := tv.qc(t); v.Offline[0].Score != g.worth(2) || v.Phase != "reveal" {
		t.Fatalf("vovo: %+v", v.Offline)
	}
	c.advance(qcReveal)
	c.advance(25 * time.Second) // ninguem: abre tudo
	ana.act("mark", bia.p.ID)   // mais perto, depois de abrir: metade
	if bia.p.Score != 2 {
		t.Fatalf("mais perto: %d", bia.p.Score)
	}
}
