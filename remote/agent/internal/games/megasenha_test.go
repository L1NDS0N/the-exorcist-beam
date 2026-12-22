package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

func msGame(t *testing.T, options string, guests ...string) (*clock, *megasenha, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", megasenhaDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, n := range guests {
		ph = append(ph, guest(t, r, n))
	}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"megasenha","options":` + options + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r.game.(*megasenha), ph, tv
}

func (x *phone) ms(t *testing.T) (v msView) {
	t.Helper()
	s, _ := x.last()
	b, _ := json.Marshal(s.View)
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado novo: %+v", s)
	}
	return
}

func (x *phone) refused(t *testing.T, kind string, data any) {
	t.Helper()
	x.last()
	x.act(kind, data)
	if _, errs := x.last(); len(errs) != 1 {
		t.Errorf("%s %v deveria ser recusado", kind, data)
	}
}

func TestMegasenhaPartida(t *testing.T) {
	c, g, ph, tv := msGame(t, `{"laps":1,"seconds":30,"hints":5}`, "bia", "caio")
	ana, bia, caio := ph[0], ph[1], ph[2]
	g.card = card{Word: "Pão de Açúcar", Theme: "Lugares"}

	// so o dealer ve a palavra
	bia.refused(t, "guess", "praia") // ainda nao tem dica
	ana.refused(t, "guess", "pao de acucar")
	bia.refused(t, "hint", "bondinho")
	for _, bad := range []string{"", "rio de janeiro", "açucarado", "PÃES", "42", "a-b-c", "x1"} {
		ana.refused(t, "hint", bad)
	}
	ana.act("hint", "Bondinho")
	if v := ana.ms(t); v.Word != "PÃO DE AÇÚCAR" || v.Hints[0] != "BONDINHO" || v.Worth != [2]int{10, 15} {
		t.Fatalf("dealer: %+v", v)
	}
	for _, x := range []*phone{bia, tv} {
		if s, _ := x.last(); func() bool { b, _ := json.Marshal(s); return strings.Contains(strings.ToLower(string(b)), "açúcar") }() {
			t.Fatal("a palavra vazou")
		}
	}
	ana.refused(t, "hint", "bondinho")
	bia.act("guess", "Corcovado")
	bia.refused(t, "guess", "Urca") // um por segundo
	ana.act("hint", "carioca")
	caio.act("guess", " pao-de  acucar ")
	c.advance(0)
	bia.act("guess", "pão de açúcar") // chegou em segundo
	v := tv.ms(t)
	if v.Phase != "reveal" || v.Winner != caio.p.ID || v.Word != "PÃO DE AÇÚCAR" || len(v.Guesses) != 1 {
		t.Fatalf("acerto: %+v", v)
	}
	if !slices.Equal(scores(ph), []int{12, 0, 8}) { // 2 dicas usadas: 8 para quem acerta, 12 para o dealer
		t.Fatalf("pontos: %v", scores(ph))
	}

	// rodizio: bia e a proxima dealer; tempo sem dica gasta as dicas e revela
	c.advance(msReveal)
	if v = bia.ms(t); v.Dealer != bia.p.ID || v.Word == "" || len(v.Hints) != 0 {
		t.Fatalf("vez da bia: %+v", v)
	}
	c.advance(5 * 30 * time.Second)
	bia.refused(t, "hint", "xadrez") // acabaram
	c.advance(30 * time.Second)
	if v = tv.ms(t); v.Phase != "reveal" || v.Winner != "" {
		t.Fatalf("ninguem acertou: %+v", v)
	}
	c.advance(msReveal)
	if v = caio.ms(t); v.Dealer != caio.p.ID {
		t.Fatalf("vez do caio: %+v", v)
	}
	caio.act("skip", nil)
	caio.act("hint", "xadrez")
	caio.act("skip", nil) // depois da 1a dica, desiste
	c.advance(msReveal)
	if s, _ := tv.last(); s.Phase != over || !slices.Equal(s.Winners, []string{ana.p.ID}) || len(c.jobs) != 0 {
		t.Fatalf("fim: %+v", s)
	}
}

func TestMegasenhaPularPalavra(t *testing.T) {
	_, g, ph, _ := msGame(t, `{"seconds":0}`, "bia")
	seen := map[string]bool{g.card.Word: true}
	for i := range msSkips {
		ph[0].act("skip", nil)
		if seen[g.card.Word] || g.phase != "clue" {
			t.Fatalf("troca %d repetiu %q", i, g.card.Word)
		}
		seen[g.card.Word] = true
	}
	ph[1].refused(t, "skip", nil)
	ph[0].act("skip", nil)
	if g.phase != "reveal" {
		t.Fatal("sem trocas sobrando, a vez deveria passar")
	}
}

func TestMegasenhaQuemSaiECai(t *testing.T) {
	c, g, ph, _ := msGame(t, `{"laps":1}`, "bia", "caio", "duda")
	ph[0].send(`{"type":"leave"}`) // dealer saiu: passa a vez na hora
	if g.dealer != ph[1].p.ID {
		t.Fatal("a vez deveria ser da bia")
	}
	ph[2].r.Detach(ph[2].p, ph[2].c) // caio fora do ar perde a vez
	ph[1].act("hint", "zzz")
	ph[1].act("skip", nil)
	c.advance(msReveal)
	if g.dealer != ph[3].p.ID {
		t.Fatal("a vez deveria ser da duda")
	}
	ph[3].send(`{"type":"leave"}`)
	ph[1].last()
	if g.phase == "clue" && g.lap <= 1 && ph[1].r.phase == playing {
		t.Fatal("ninguem mais na volta: a partida deveria acabar")
	}
}

func TestMegasenhaOpcoes(t *testing.T) {
	for raw, ok := range map[string]bool{
		``: true, `{"theme":"animais","level":"dificil"}`: true, `{"theme":"nada"}`: false, `7`: false,
		`{"theme":"meu","words":"Vó Lourdes, Totó\nPraia Grande;Fusca\nLasanha"}`: true,
		`{"theme":"meu","words":"casa, Casa, CASAS, a, carro"}`:                   false,
	} {
		if _, err := megasenhaDef().New(json.RawMessage(raw)); (err == nil) != ok {
			t.Errorf("%s: %v", raw, err)
		}
	}
}

func TestBaralho(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range cards("", "") {
		k := fold(c.Word)
		if seen[k] || len(k) < 3 || len([]rune(c.Word)) > 30 || c.Word != strings.TrimSpace(c.Word) {
			t.Errorf("carta ruim ou repetida: %q", c.Word)
		}
		seen[k] = true
	}
	if len(seen) < 300 {
		t.Errorf("poucas cartas: %d", len(seen))
	}
	for _, th := range deck {
		for l := range levels {
			if n := len(cards(th.ID, l)); n < 10 {
				t.Errorf("%s/%s: so %d", th.ID, l, n)
			}
		}
	}
}

func TestDraw(t *testing.T) {
	r := &Room{}
	pool := []card{{Word: "a"}, {Word: "b"}, {Word: "c"}}
	for range 3 { // cada volta pelo baralho sai completa
		got := map[string]bool{}
		for range pool {
			got[r.Draw(pool).Word] = true
		}
		if len(got) != 3 {
			t.Fatalf("repetiu: %v", got)
		}
	}
}

func TestDerivadas(t *testing.T) {
	for _, x := range [][2]string{
		{"gatinho", "gato"}, {"gatos", "gato"}, {"GATA", "gato"}, {"casebre", "casa"}, {"casarão", "casa"}, {"pedreiro", "pedra"},
		{"livraria", "livro"}, {"felicidade", "feliz"}, {"corrida", "correr"}, {"animais", "animal"}, {"pães", "pão"}, {"florista", "flor"},
		{"chuva", "guarda-chuva"}, {"guardachuva", "guarda-chuva"}, {"casa", "casamento"}, {"super-cão", "cão"}, {"açucareiro", "Pão de Açúcar"}, {"leões", "leão"},
	} {
		if !derived(x[0], x[1]) {
			t.Errorf("%s deveria ser derivada de %s", x[0], x[1])
		}
	}
	for _, x := range [][2]string{
		{"areia", "praia"}, {"sal", "mar"}, {"latido", "cachorro"}, {"fruta", "banana"}, {"quente", "sol"}, {"papel", "livro"},
		{"miau", "gato"}, {"rei", "coroa"}, {"asa", "avião"}, {"doce", "bolo"}, {"noite", "lua"}, {"de", "caldo de cana"}, {"professor", "escola"},
	} {
		if derived(x[0], x[1]) {
			t.Errorf("%s deveria valer para %s", x[0], x[1])
		}
	}
}

func TestMesmaPalavra(t *testing.T) {
	for _, g := range []string{"beija-flor", "Beija Flor", "beijaflor", "BEIJA-FLORES"} {
		if !sameWord(g, "beija-flor") {
			t.Errorf("%q deveria acertar", g)
		}
	}
	for _, g := range []string{"", "flor", "beija", "🌺"} {
		if sameWord(g, "beija-flor") {
			t.Errorf("%q nao deveria acertar", g)
		}
	}
}
