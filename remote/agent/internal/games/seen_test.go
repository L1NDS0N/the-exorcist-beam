package games

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeenLRUPorBaralhoEPersistencia(t *testing.T) {
	path := filepath.Join(t.TempDir(), "games-palavras.bin")
	s := loadSeen(path)
	s.Add("Comida", "Pão")
	if !s.Has("comida", "pao") || s.Has("Comida", "queijo") || s.Has("Animais", "pão") {
		t.Fatal("hash ignora acento e caixa e e por baralho")
	}
	for i := range maxSeen {
		s.Add("Comida", fmt.Sprint("w", i))
	}
	if s.Has("Comida", "pão") || !s.Has("Comida", "w0") {
		t.Fatal("LRU: o mais antigo sai")
	}
	s.Add("Comida", "w0") // volta para o fim
	if !s.Recent("Comida", "w0", 1) || s.Recent("Comida", "w1", 10) {
		t.Fatal("janela recente")
	}
	again := loadSeen(path)
	if !again.Recent("Comida", "w0", 1) || again.Has("Comida", "pão") {
		t.Fatal("deve sobreviver ao reinicio")
	}
	if loadSeen(filepath.Join(t.TempDir(), "x")).Has("a", "b") {
		t.Fatal("vazio")
	}
	for i := range maxDecks + 1 {
		s.Add(fmt.Sprint("deck", i), "x")
	}
	if len(s.decks) != maxDecks || s.Has("Comida", "w0") {
		t.Fatalf("baralho mais esquecido sai (%d)", len(s.decks))
	}
	if seenPath("/d/games.json") != "/d/games-palavras.bin" || seenPath("") != "" {
		t.Fatal("caminho")
	}
}

func TestDrawSacoSemVariantes(t *testing.T) {
	r := &Room{}
	pool := []card{{Word: "Homem-Aranha", Alt: []string{"spiderman"}}, {Word: "homem aranha"}, {Word: "Spiderman"}, {Word: "Batman"}}
	got := []string{r.Draw(pool).Word, r.Draw(pool).Word}
	if fold(got[0]) == fold(got[1]) || (got[0] != "Batman" && got[1] != "Batman") {
		t.Fatalf("variante repetiu: %v", got)
	}
}

func TestDrawJanelaDe80PorCentoDoBaralho(t *testing.T) {
	m, _ := setup(t, "")
	var pool []card
	for i := range 10 {
		pool = append(pool, card{Word: fmt.Sprint("p", i), Theme: "A"})
	}
	last := []string{}
	for range 40 { // salas novas: so o Seen evita repetir
		r, _ := m.Create("ana")
		w := r.Draw(pool).Word
		for _, x := range last[max(0, len(last)-seenWin(len(pool))):] {
			if x == w {
				t.Fatalf("%s voltou antes de 80%% do baralho: %v", w, last)
			}
		}
		last = append(last, w)
	}
}

func TestDrawRampaDoMisto(t *testing.T) {
	r := &Room{}
	pool := []card{{Word: "f1", Level: 1}, {Word: "f2", Level: 1}, {Word: "m1", Level: 2}, {Word: "d1", Level: 3}}
	if c := r.DrawUpTo(pool, 1); c.Level != 1 {
		t.Fatal("comeca facil")
	}
	if rampLevel("", 0, 3) != 1 || rampLevel("", 2, 3) != 3 || rampLevel("facil", 2, 3) != 0 {
		t.Fatal("rampa")
	}
	if webPool([]webCard{{Word: "a"}}, 30) != nil {
		t.Fatal("poucas cartas")
	}
	p := webPool([]webCard{{Word: "Gato"}, {Word: "gato"}, {Word: "cão", Alt: []string{"cachorro"}}, {Word: "Cachorro"}, {Word: "rato"}, {Word: "pato"}, {Word: "sapo", Level: 9}, {Word: "boi"}}, 30)
	if len(p) != 6 || p[4].Level != 3 {
		t.Fatalf("web pool: %v", p)
	}
}

func TestDrawNaoRepeteEntreSalas(t *testing.T) {
	m, _ := setup(t, "")
	pool := []card{{Word: "a"}, {Word: "b"}, {Word: "c"}}
	r1, _ := m.Create("ana")
	got := map[string]bool{r1.Draw(pool).Word: true}
	r2, _ := m.Create("bia") // outra sala, mesma familia
	for range 2 {
		got[r2.Draw(pool).Word] = true
	}
	if len(got) != 3 {
		t.Fatalf("repetiu antes de esgotar: %v", got)
	}
	r2.Draw(pool) // esgotou: pode repetir
}

func TestMegasenhaPalavrasDaWeb(t *testing.T) {
	words := []string{"capivara", "Capivara", "tamanduá", "ornitorrinco", "suçuarana", "jaguatirica", "  "}
	var cs []webCard
	for _, w := range words {
		cs = append(cs, webCard{Word: w, Theme: "Animais"})
	}
	b, _ := json.Marshal(map[string]any{"laps": 1, "cards": cs})
	_, g, ph, tv := msGame(t, string(b), "bia")
	if len(g.pool) != 5 {
		t.Fatalf("pool da web: %v", g.pool)
	}
	// a palavra so vai para o dealer
	word := strings.ToUpper(g.card.Word)
	for _, x := range []*phone{ph[0], ph[1], tv} {
		s, _ := x.last()
		j, _ := json.Marshal(s)
		dealer := x.p != nil && x.p.ID == g.dealer
		if strings.Contains(strings.ToUpper(string(j)), strings.ToUpper(fold(word))) && !dealer && strings.Contains(string(j), word) {
			t.Fatalf("vazou a palavra para %v", x.p)
		}
		for _, w := range words[2:6] { // o resto do baralho nunca sai do agente
			if w != g.card.Word && strings.Contains(string(j), w) {
				t.Fatalf("vazou o baralho: %s", w)
			}
		}
	}
	// poucas palavras: cai no baralho embutido
	_, g2, _, _ := msGame(t, `{"theme":"animais","cards":[{"word":"x1y","theme":"A"}]}`, "bia")
	if len(g2.pool) < 20 {
		t.Fatal("sem fallback")
	}
}

func TestQuizEDuplasComMonteDaWeb(t *testing.T) {
	var qs []webCard
	for i := range 6 {
		qs = append(qs, webCard{Word: fmt.Sprint("resp", i), Alt: []string{fmt.Sprint("r", i)}, Hint: "Filme", Emoji: "🎬"})
	}
	qs = append(qs, webCard{Word: "R0", Hint: "Filme", Emoji: "🎥"}, webCard{Word: "x|y", Hint: "T", Emoji: "🎥"})
	p := qzWebPool(qs)
	if len(p) != 6 || qzParse(p[0].Word).Theme != "Filme" {
		t.Fatalf("quiz: %v", p)
	}
	raw, _ := json.Marshal(map[string]any{"cards": qs})
	g, err := quizDef().New(raw)
	if err != nil || len(g.(*quiz).pool) != 6 {
		t.Fatal("quiz deve usar o monte", err)
	}
	var ws []webCard
	for _, w := range []string{"bola", "casa", "dado", "faca", "gato"} {
		ws = append(ws, webCard{Word: w, Theme: "Coisas", Level: 1})
	}
	raw, _ = json.Marshal(map[string]any{"theme": "animais", "cards": ws})
	for _, d := range []Def{duplasDef(), infiltradoDef(), rabiscoDef(), quemsouDef()} {
		g, err := d.New(raw)
		if err != nil {
			t.Fatal(d.ID, err)
		}
		var pool []card
		switch x := g.(type) {
		case *duplas:
			pool = x.pool
		case *infiltrado:
			pool = x.pool
		case *rabisco:
			pool = x.pool
		case *quemsou:
			pool = x.pool
		}
		if len(pool) != 5 || pool[0].Theme != "Coisas" {
			t.Fatalf("%s: %v", d.ID, pool)
		}
	}
}
