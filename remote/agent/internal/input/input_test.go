package input

import (
	"context"
	"errors"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/device"
)

type fakeDev struct {
	taps []uint16
	fail bool
}

func (f *fakeDev) Tap(c uint16) error {
	if f.fail {
		return errors.New("falhou")
	}
	f.taps = append(f.taps, c)
	return nil
}

func TestKeyUsaUinput(t *testing.T) {
	d, r := &fakeDev{}, &device.Fake{}
	in := Injector{Dev: d, Runner: r}
	if err := in.Key(context.Background(), "up"); err != nil {
		t.Fatal(err)
	}
	if len(d.taps) != 1 || d.taps[0] != 103 || len(r.History()) != 0 {
		t.Fatalf("taps=%v calls=%v", d.taps, r.History())
	}
}

// OK vai so por `input keyevent 23`: um toque, sem passar pelo uinput (evita confirmar duas vezes).
func TestKeyOkSempreKeyevent(t *testing.T) {
	d, r := &fakeDev{}, &device.Fake{}
	in := Injector{Dev: d, Runner: r}
	if err := in.Key(context.Background(), "ok"); err != nil {
		t.Fatal(err)
	}
	if h := r.History(); len(d.taps) != 0 || len(h) != 1 || h[0] != "input keyevent 23" {
		t.Fatalf("taps=%v calls=%v", d.taps, h)
	}
}

func TestKeyFallbackInput(t *testing.T) {
	r := &device.Fake{}
	in := Injector{Dev: &fakeDev{fail: true}, Runner: r}
	if err := in.Key(context.Background(), "back"); err != nil {
		t.Fatal(err)
	}
	if h := r.History(); len(h) != 1 || h[0] != "input keyevent 4" {
		t.Fatalf("got %v", h)
	}
}

func TestKeyDesconhecida(t *testing.T) {
	in := Injector{Runner: &device.Fake{}}
	if err := in.Key(context.Background(), "rm -rf"); !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("esperava ErrUnknownKey, got %v", err)
	}
}

func TestEscapeText(t *testing.T) {
	cases := map[string]string{
		"the boys":      "the%sboys",
		"100% & tal":    "100\\%%s\\&%stal",
		"a;rm -rf /":    "a\\;rm%s-rf%s/",
		"ação":          "ação",
	}
	for in, want := range cases {
		if got := EscapeText(in); got != want {
			t.Errorf("EscapeText(%q)=%q want %q", in, got, want)
		}
	}
}
