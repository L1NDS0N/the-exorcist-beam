package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestArquivoCorrompidoVoltaAoPadrao(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"idle":{"enabled":false},"therm`), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := New(p)
	if err != nil || !reflect.DeepEqual(s.Get(), Defaults()) {
		t.Fatalf("%v %+v", err, s.Get())
	}
	if _, err := os.Stat(p + ".corrompido"); err != nil {
		t.Fatal(err)
	}
}
