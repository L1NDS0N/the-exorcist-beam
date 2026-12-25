package games

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Encerrar a partida volta para a sala sem mexer em placar, sequencia nem ranking.
func TestEncerrarPartidaNaoGravaPlacar(t *testing.T) {
	path := filepath.Join(t.TempDir(), "games.json")
	m, c := setup(t, path)
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, pa), guest(t, r, "Bia")
	ana.send(`{"type":"start","game":"fake"}`)
	ana.act("ponto", nil)
	bia.send(`{"type":"lobby"}`)
	if _, errs := bia.last(); len(errs) != 1 || r.phase != playing {
		t.Fatalf("convidado nao encerra a partida: %v %s", errs, r.phase)
	}
	ana.send(`{"type":"lobby"}`)
	c.advance(time.Minute) // o relogio da rodada nao pode terminar a partida depois
	s, errs := ana.last()
	if len(errs) != 0 || s.Phase != lobby || s.Game != nil || s.Deadline != 0 || len(s.Players) != 2 {
		t.Fatalf("deveria voltar para a sala: %+v %v", s, errs)
	}
	if len(m.Scores.Top(8)) != 0 || len(loadScores(path).Top(8)) != 0 || r.Streak(pa) != 0 || len(r.night) != 0 {
		t.Fatal("partida encerrada nao conta")
	}
	ana.send(`{"type":"start","game":"fake"}`)
	if s, errs := ana.last(); len(errs) != 0 || s.Phase != playing || s.Players[0].Score != 0 {
		t.Fatalf("deveria poder comecar outra: %+v %v", s, errs)
	}
}

// partyTable: ana (anfitria), bia e caio, com tres jogos de mentira no catalogo.
func partyTable(t *testing.T) (r *Room, c *clock, ana, bia, caio *phone) {
	t.Helper()
	var defs []Def
	for _, id := range []string{"um", "dois", "tres"} {
		defs = append(defs, Def{ID: id, Name: strings.ToUpper(id), Min: 2, New: func(json.RawMessage) (Game, error) { return &fake{}, nil }})
	}
	m, c := setup(t, "", defs...)
	r, _ = m.Create("ana")
	pa, _ := r.JoinUser("ana")
	return r, c, connect(t, r, pa), guest(t, r, "Bia"), guest(t, r, "Caio")
}

// must manda a mensagem e falha se a sala recusar.
func (x *phone) must(t *testing.T, msg string) {
	t.Helper()
	x.last()
	x.send(msg)
	if _, errs := x.last(); len(errs) != 0 {
		t.Fatalf("%s: %v", msg, errs)
	}
}

// play joga id ate o fim com os pontos dados, na ordem dos jogadores da sala.
func play(t *testing.T, r *Room, c *clock, host *phone, id string, scores ...int) {
	t.Helper()
	host.must(t, `{"type":"start","game":"`+id+`"}`)
	for i, s := range scores {
		r.players[i].Score = s
	}
	c.advance(10 * time.Second)
	if r.phase != over {
		t.Fatal("a partida deveria ter acabado")
	}
}

func points(r *Room) (out []int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v := r.partyViewLocked(); v != nil {
		for _, x := range v.Table {
			out = append(out, x.Points)
		}
	}
	return
}

func same(t *testing.T, r *Room, want ...int) {
	t.Helper()
	got := points(r)
	if len(got) != len(want) {
		t.Fatalf("pontos: got %v want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("pontos: got %v want %v", got, want)
		}
	}
}

const tres = `{"type":"party","kind":"start","data":["um","dois","tres"]}`

func TestNoitePontosPorColocacao(t *testing.T) {
	for _, x := range []struct{ scores, want [4]int }{
		{[4]int{50, 7, 900, 1}, [4]int{2, 1, 3, 0}}, // a escala do jogo nao importa; o 4o nao pontua
		{[4]int{5, 5, 2, 1}, [4]int{3, 3, 1, 0}},    // empate no 1o: o proximo e o 3o
		{[4]int{9, 4, 4, 4}, [4]int{3, 2, 2, 2}},
		{[4]int{6, 0, 0, 0}, [4]int{3, 0, 0, 0}}, // zero nao pontua
	} {
		r, c, ana, _, _ := partyTable(t)
		guest(t, r, "Duda")
		ana.must(t, tres)
		play(t, r, c, ana, "um", x.scores[:]...)
		same(t, r, x.want[:]...)
	}
}

func TestNoiteDoComecoAoCampeao(t *testing.T) {
	r, c, ana, bia, _ := partyTable(t)
	tv := connect(t, r, nil)
	ana.must(t, tres)
	if s, _ := tv.last(); s.Party == nil || len(s.Party.Games) != 3 || s.Party.Games[0].Name != "UM" || s.Party.At != 0 {
		t.Fatalf("telao: %+v", s.Party)
	}
	play(t, r, c, ana, "dois", 0, 5, 0) // fora da vez: avulso
	same(t, r, 0, 0, 0)
	ana.must(t, `{"type":"start","game":"um"}`)
	if s, _ := tv.last(); !s.Party.On {
		t.Fatal("o jogo da vez deveria contar")
	}
	ana.act("ponto", nil)
	ana.must(t, `{"type":"lobby"}`) // encerrada: nao conta e o jogo continua sendo o da vez
	same(t, r, 0, 0, 0)
	play(t, r, c, ana, "um", 0, 5, 1)
	same(t, r, 0, 3, 2)
	if s, _ := tv.last(); s.Party.At != 1 || s.Party.Table[1].Gain != 3 || s.Party.Done {
		t.Fatalf("depois do primeiro: %+v", s.Party)
	}
	play(t, r, c, ana, "um", 5, 0, 0) // revanche do que ja contou: avulso
	same(t, r, 0, 3, 2)
	ana.must(t, `{"type":"party","kind":"skip","data":"dois"}`)
	ana.must(t, `{"type":"party","kind":"skip","data":"dois"}`) // toque repetido
	if s, _ := tv.last(); s.Party.At != 2 {
		t.Fatalf("pular: %+v", s.Party)
	}
	play(t, r, c, ana, "tres", 1, 5, 0)
	s, _ := bia.last()
	if !s.Party.Done || s.Party.Table[1].Points != 6 || s.Party.Table[0].Points != 2 {
		t.Fatalf("campeao: %+v", s.Party)
	}
	if len(r.m.Scores.Top(8)) != 3 || r.night["um"][bia.p.ID].Wins != 1 {
		t.Fatal("o ranking da familia e o da noite por jogo continuam somando")
	}
	ana.must(t, `{"type":"start","game":"um"}`)
	if s, _ := bia.last(); s.Party != nil {
		t.Fatal("comecar outro jogo tira o resultado da tela")
	}
}

func TestNoiteEncerrarAntes(t *testing.T) {
	r, c, ana, _, _ := partyTable(t)
	ana.must(t, tres)
	ana.must(t, `{"type":"party","kind":"end"}`)
	if r.party != nil {
		t.Fatal("sem pontos nao ha campeao")
	}
	ana.must(t, tres)
	play(t, r, c, ana, "um", 5, 1, 0)
	ana.must(t, `{"type":"party","kind":"end"}`)
	if r.party == nil || !r.party.done {
		t.Fatal("deveria mostrar o campeao")
	}
	ana.must(t, `{"type":"party","kind":"end"}`)
	if r.party != nil {
		t.Fatal("deveria fechar o resultado")
	}
}

func TestNoiteRecusas(t *testing.T) {
	r, _, ana, bia, _ := partyTable(t)
	refused := func(x *phone, msg string) {
		t.Helper()
		x.last()
		x.send(msg)
		if _, errs := x.last(); len(errs) != 1 {
			t.Fatalf("deveria recusar %s: %v", msg, errs)
		}
	}
	refused(bia, tres)
	for _, d := range []string{"null", "[]", `["um"]`, `["um","um"]`, `["um","xadrez"]`, `"um"`, `["um","dois","tres","um","dois","tres","um","dois","tres"]`} {
		refused(ana, `{"type":"party","kind":"start","data":`+d+`}`)
	}
	refused(ana, `{"type":"party","kind":"skip","data":"um"}`)
	if r.party != nil {
		t.Fatal("nada deveria ter comecado")
	}
	ana.must(t, tres)
	refused(ana, tres)
	refused(bia, `{"type":"party","kind":"skip","data":"um"}`)
	refused(bia, `{"type":"party","kind":"end"}`)
	ana.must(t, `{"type":"start","game":"um"}`)
	refused(ana, `{"type":"party","kind":"end"}`)
}

func TestNoiteSobreviveASaidaETrocaDeAnfitriao(t *testing.T) {
	r, c, ana, bia, caio := partyTable(t)
	pz, _ := r.JoinUser("zeca")
	zeca := connect(t, r, pz)
	ana.must(t, tres)
	play(t, r, c, ana, "um", 1, 5, 0, 3)
	same(t, r, 1, 3, 0, 2)
	bia.send(`{"type":"leave"}`)
	ana.send(`{"type":"leave"}`)
	if s, _ := zeca.last(); !s.Control || s.Party == nil || s.Party.At != 1 {
		t.Fatalf("o novo anfitriao deveria seguir a noite: %+v", s)
	}
	same(t, r, 0, 2)
	guest(t, r, "bia") // voltou: continua com os pontos
	same(t, r, 0, 2, 3)
	play(t, r, c, zeca, "dois", 4, 0, 0)
	same(t, r, 3, 2, 3)
	caio.last()
}
