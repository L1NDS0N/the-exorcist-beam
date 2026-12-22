package games

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestQuizRapidezEVariacoes(t *testing.T) {
	m, c := setup(t, "", quizDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, p), guest(t, r, "bia")
	tv := connect(t, r, nil)
	ana.send(`{"type":"start","game":"quiz","options":{"questions":3,"seconds":20}}`)
	g := r.game.(*quiz)
	g.item, g.label = qzParse("🦁👑|Filme|rei leao;o rei leao"), "rei leao"
	if s, _ := tv.last(); strings.Contains(string(mustJSON(s.View)), "🦁") {
		t.Fatal("emoji antes da hora")
	}
	c.advance(qzReady)
	bia.refused(t, "guess", "simba")
	c.advance(5 * time.Second)
	bia.act("guess", "O Rei Leão")
	ana.act("guess", "reileao")
	if bia.p.Score <= ana.p.Score || ana.p.Score < 2 {
		t.Fatalf("pontos: bia %d ana %d", bia.p.Score, ana.p.Score)
	}
	if s, _ := tv.last(); !strings.Contains(string(mustJSON(s.View)), "rei leao") || g.phase != "reveal" {
		t.Fatalf("todos acertaram: revela (%s)", g.phase)
	}
	c.advance(qzReveal)
	if g.n != 2 || g.phase != "ready" {
		t.Fatalf("proxima: %d %s", g.n, g.phase)
	}
}

func TestApelidoDeJogo(t *testing.T) {
	m, _ := setup(t, "")
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, p), guest(t, r, "bia")
	ana.send(`{"type":"nick","data":"Rainha"}`)
	bia.send(`{"type":"nick","data":"rainha"}`)
	if _, errs := bia.last(); len(errs) != 1 {
		t.Fatal("apelido repetido deveria ser recusado")
	}
	s, _ := bia.last()
	_ = s
	if p.Shown() != "Rainha" || p.Name != "ana" {
		t.Fatalf("apelido: %q %q", p.Shown(), p.Name)
	}
	if again, _ := r.JoinUser("ana"); again != p {
		t.Fatal("o usuario continua sendo reconhecido pela conta")
	}
	ana.send(`{"type":"nick","data":""}`)
	if p.Shown() != "ana" {
		t.Fatal("limpar volta ao nome")
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
