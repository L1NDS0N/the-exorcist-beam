package license

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)

func TestCompraValeEFicaGuardada(t *testing.T) {
	key, sign := Sim()
	path := filepath.Join(t.TempDir(), "license.json")
	s := New(path, key)
	if st := s.Status(now); !st.Enabled || st.Supporter || st.Days != 0 {
		t.Fatalf("comeco: %+v", st)
	}
	if err := s.Add(sign(SimData())); err != nil {
		t.Fatal(err)
	}
	if st := New(path, key).Status(now.Add(49 * time.Hour)); !st.Supporter || st.Days != 2 {
		t.Fatalf("depois de reiniciar: %+v", st)
	}
	// arquivo levado para um agente com outra chave nao vale
	other, _ := Sim()
	if New(path, other).Status(now).Supporter {
		t.Fatal("licenca aceita sem conferir a assinatura guardada")
	}
}

func TestCompraRecusada(t *testing.T) {
	key, sign := Sim()
	_, fake := Sim()
	s := New("", key)
	good := sign(SimData())
	for name, c := range map[string]struct {
		p    Purchase
		want error
	}{
		"assinada por outro": {fake(SimData()), ErrInvalid},
		"adulterada":         {Purchase{strings.Replace(good.Data, "GPA", "XXX", 1), good.Signature}, ErrInvalid},
		"sem assinatura":     {Purchase{good.Data, ""}, ErrInvalid},
		"assinatura torta":   {Purchase{good.Data, "%%%"}, ErrInvalid},
		"outro app":          {sign(strings.Replace(SimData(), pkg, "com.outro", 1)), ErrInvalid},
		"outro produto":      {sign(strings.Replace(SimData(), Product, "moedas", 1)), ErrInvalid},
		"ainda nao paga":     {sign(strings.Replace(SimData(), `"purchaseState":0`, `"purchaseState":4`, 1)), ErrPending},
	} {
		if err := s.Add(c.p); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, queria %v", name, err, c.want)
		}
	}
	if s.Status(now).Supporter {
		t.Fatal("virou apoiador com compra recusada")
	}
}

func TestListaDeProdutos(t *testing.T) {
	key, sign := Sim()
	d := strings.Replace(SimData(), `"productId":"apoiador"`, `"productIds":["apoiador"]`, 1)
	if err := New("", key).Add(sign(d)); err != nil {
		t.Fatal(err)
	}
}

func TestSemChaveFicaDesligada(t *testing.T) {
	for _, k := range []string{"", "nao e base64", "AAAA"} {
		s := New("", k)
		if s != nil || s.Status(now).Enabled {
			t.Fatalf("chave %q ligou a licenca", k)
		}
	}
}

func TestAdiarERelogioErrado(t *testing.T) {
	key, _ := Sim()
	s := New("", key)
	s.Status(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)) // liga sem internet: nao conta 50 anos de uso
	if d := s.Status(now).Days; d != 0 {
		t.Fatalf("dias: %d", d)
	}
	if err := s.Postpone(now); err != nil {
		t.Fatal(err)
	}
	if !s.Status(now.Add(Snooze-time.Hour)).Snoozed || s.Status(now.Add(Snooze+time.Hour)).Snoozed {
		t.Fatal("adiamento deveria durar 30 dias")
	}
}

func TestArquivoEstragadoNaoSomeCalado(t *testing.T) {
	key, _ := Sim()
	path := filepath.Join(t.TempDir(), "license.json")
	if err := os.WriteFile(path, []byte(`{"since":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if New(path, key).Status(now).Supporter {
		t.Fatal("apoiador")
	}
	if _, err := os.Stat(path + ".corrompido"); err != nil {
		t.Fatal(err)
	}
}

func TestSemDiscoACompraNaoVale(t *testing.T) {
	key, sign := Sim()
	s := New(filepath.Join(t.TempDir(), "sumiu", "license.json"), key)
	if s.Add(sign(SimData())) == nil || s.Status(now).Supporter { // o app so confirma a compra no Google se o projetor guardou
		t.Fatal("aceitou sem gravar")
	}
}
