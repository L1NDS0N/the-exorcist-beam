package games

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeenLRUePersistencia(t *testing.T) {
	path := filepath.Join(t.TempDir(), "games-palavras.bin")
	s := loadSeen(path)
	s.Add("Pão")
	if !s.Has("pao") || s.Has("queijo") {
		t.Fatal("hash deve ignorar acento e caixa")
	}
	for i := range maxSeen {
		s.Add(fmt.Sprint("w", i))
	}
	if s.Has("pão") || !s.Has("w0") || len(s.at) != maxSeen {
		t.Fatalf("LRU: o mais antigo sai (%d)", len(s.at))
	}
	s.Add("w0") // volta para o fim
	s.Add("nova")
	if !s.Has("w0") || s.Has("w1") {
		t.Fatal("reusar renova a vez")
	}
	again := loadSeen(path)
	if !again.Has("w0") || !again.Has("nova") || again.Has("w1") || len(again.at) != maxSeen {
		t.Fatal("deve sobreviver ao reinicio")
	}
	if seenPath("/d/games.json") != "/d/games-palavras.bin" || seenPath("") != "" {
		t.Fatal("caminho")
	}
}

func TestDrawNaoRepeteEntreSalas(t *testing.T) {
	m, _ := setup(t, "")
	pool := []card{{"a", ""}, {"b", ""}, {"c", ""}}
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
	var cs []msCard
	for _, w := range words {
		cs = append(cs, msCard{w, "Animais"})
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
