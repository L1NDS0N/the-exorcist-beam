package disk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteTrocaInteiroENaoDeixaSobra(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	for _, v := range []string{"um", "dois"} {
		if err := Write(p, []byte(v)); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(p); string(b) != v {
			t.Fatalf("conteudo: %q", b)
		}
	}
	if err := Write(filepath.Join(p, "impossivel"), nil); err == nil {
		t.Fatal("deveria falhar")
	}
	es, _ := os.ReadDir(filepath.Dir(p))
	if len(es) != 1 {
		t.Fatalf("sobrou arquivo temporario: %v", es)
	}
}

func TestRoom(t *testing.T) {
	if Room(t.TempDir()) < 0 || Room("/nao/existe") <= 0 {
		t.Fatal("espaco livre")
	}
}
