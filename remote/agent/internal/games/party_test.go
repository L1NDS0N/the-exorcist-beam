package games

import (
	"path/filepath"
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
