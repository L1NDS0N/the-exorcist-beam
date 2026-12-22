package input

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"testing"
	"time"
	"unsafe"
)

type fakeMouseDev struct {
	bytes.Buffer
	closed bool
}

func (f *fakeMouseDev) Close() error { f.closed = true; return nil }

type evt struct {
	typ, code uint16
	val       int32
}

func decode(b []byte) []evt {
	tv := int(unsafe.Sizeof(uintptr(0))) * 2
	n := tv + 8
	var out []evt
	for i := 0; i+n <= len(b); i += n {
		e := b[i+tv:]
		out = append(out, evt{binary.LittleEndian.Uint16(e), binary.LittleEndian.Uint16(e[2:]), int32(binary.LittleEndian.Uint32(e[4:]))})
	}
	return out
}

func TestEncodeMouse(t *testing.T) {
	got := decode(EncodeMouse(5, -3, 1, btnLeft))
	want := []evt{{evRel, relX, 5}, {evRel, relY, -3}, {evRel, relWheel, 1}, {evSyn, 0, 0},
		{evKey, btnLeft, 1}, {evSyn, 0, 0}, {evKey, btnLeft, 0}, {evSyn, 0, 0}}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("evento %d: %v != %v", i, got[i], want[i])
		}
	}
	if len(EncodeMouse(0, 0, 0, 0)) != 0 {
		t.Fatal("pacote vazio deveria nao gerar eventos")
	}
}

func TestMouseOpensLazilyAndClosesIdle(t *testing.T) {
	dev := &fakeMouseDev{}
	opens := 0
	m := &Mouse{Open: func() (io.WriteCloser, error) { opens++; return dev, nil }, Idle: 30 * time.Millisecond}
	if m.Active() {
		t.Fatal("nao deveria abrir antes do uso")
	}
	_ = m.Send(context.Background(), MouseCmd{DX: 9999, DY: 2})
	ev := decode(dev.Bytes())
	if opens != 1 || ev[0].val != 500 {
		t.Fatalf("opens=%d ev=%v", opens, ev)
	}
	time.Sleep(80 * time.Millisecond)
	if m.Active() || !dev.closed {
		t.Fatal("deveria fechar apos ocioso")
	}
}

type recRunner struct{ calls [][]string }

func (r *recRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	r.calls = append(r.calls, append([]string{name}, args...))
	return nil, nil
}

func TestMouseFallbackTaps(t *testing.T) {
	r := &recRunner{}
	m := &Mouse{Runner: r, W: 1000, H: 600}
	_ = m.Send(context.Background(), MouseCmd{DX: 10, DY: -20, Click: "left"})
	if len(r.calls) != 1 || r.calls[0][1] != "tap" || r.calls[0][2] != "510" || r.calls[0][3] != "280" {
		t.Fatalf("%v", r.calls)
	}
}
