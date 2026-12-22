package mdns

import (
	"context"
	"os"
	"testing"
	"time"
)

// MDNS_BROWSE=_adb._tcp procura servicos reais na rede.
func TestBrowseReal(t *testing.T) {
	s := os.Getenv("MDNS_BROWSE")
	if s == "" {
		t.Skip("defina MDNS_BROWSE")
	}
	f, err := Browse(context.Background(), s, 3*time.Second)
	t.Logf("%+v %v", f, err)
	if len(f) == 0 {
		t.Fatal("nada encontrado")
	}
}
