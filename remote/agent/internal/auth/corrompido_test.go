package auth

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Arquivo cortado por falta de energia: o agente sobe no primeiro acesso, em vez de nao subir.
func TestArquivoCorrompidoNaoDerrubaOAgente(t *testing.T) {
	p := filepath.Join(t.TempDir(), "users.json")
	for _, bad := range []string{"", `{"users":[{"name":"an`} {
		if err := os.WriteFile(p, []byte(bad), 0o600); err != nil {
			t.Fatal(err)
		}
		s, err := New(p, time.Now)
		if err != nil || !s.NeedsSetup() {
			t.Fatalf("%q: %v", bad, err)
		}
		if b, err := os.ReadFile(p + ".corrompido"); err != nil || string(b) != bad {
			t.Fatalf("o arquivo ruim deveria ficar guardado: %q %v", b, err)
		}
	}
	s, _ := New(p, time.Now)
	if err := s.AddUser("ana", "segredo1", Admin, true); err != nil {
		t.Fatal(err)
	}
	if s, err := New(p, time.Now); err != nil || s.Root() != "ana" {
		t.Fatalf("nao gravou de novo: %v", err)
	}
}
