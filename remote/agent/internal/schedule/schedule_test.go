package schedule

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 21, 22, 0, 0, 0, time.UTC)

func TestDisparaNaHoraCertaEOrdena(t *testing.T) {
	var ran []string
	s := New("", func(a string) error { ran = append(ran, a); return nil })
	if _, err := s.Set(t0, t0.Add(time.Hour), []string{"sleep", "pause", "lixo"}); err != nil {
		t.Fatal(err)
	}
	if got := s.Tick(t0.Add(59 * time.Minute)); got != nil {
		t.Fatalf("disparou cedo: %v", got)
	}
	got := s.Tick(t0.Add(time.Hour))
	if !reflect.DeepEqual(got, []string{"pause", "sleep"}) || !reflect.DeepEqual(ran, got) {
		t.Fatalf("got %v ran %v", got, ran)
	}
	if s.Get() != nil || s.Tick(t0.Add(2*time.Hour)) != nil {
		t.Fatal("deveria disparar uma vez so")
	}
}

func TestRejeitaInvalido(t *testing.T) {
	s := New("", nil)
	if _, err := s.Set(t0, t0.Add(time.Minute), []string{"rm"}); err != ErrInvalid {
		t.Fatalf("acao invalida: got %v", err)
	}
	if _, err := s.Set(t0, t0.Add(-time.Minute), []string{"pause"}); err != ErrInvalid {
		t.Fatalf("passado: got %v", err)
	}
}

func TestCancelaEPersiste(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.json")
	s := New(p, nil)
	s.Set(t0, t0.Add(time.Hour), []string{"poweroff"})
	if j := New(p, nil).Get(); j == nil || j.Actions[0] != "poweroff" {
		t.Fatalf("nao persistiu: %+v", j)
	}
	s.Cancel()
	if New(p, nil).Get() != nil {
		t.Fatal("cancelamento nao persistiu")
	}
}

func TestVencidoComOProjetorDesligado(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.json")
	New(p, nil).Set(t0, t0.Add(time.Hour), []string{"poweroff"})
	var ran []string
	s := New(p, func(a string) error { ran = append(ran, a); return nil })
	if got := s.Tick(t0.Add(5 * time.Hour)); got != nil || ran != nil {
		t.Fatalf("ligou e desligou sozinho: %v", ran)
	}
	if s.Get() != nil || New(p, nil).Get() != nil {
		t.Fatal("a programacao vencida continuou guardada")
	}
}

func TestReinicioDoAgenteNaHoraAindaCumpre(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.json")
	New(p, nil).Set(t0, t0.Add(time.Hour), []string{"sleep"})
	if got := New(p, nil).Tick(t0.Add(time.Hour + 30*time.Second)); len(got) != 1 {
		t.Fatalf("perdeu a programacao: %v", got)
	}
}
