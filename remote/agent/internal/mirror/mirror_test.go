package mirror

import (
	"bytes"
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"
)

type fakeEnc struct{ starts atomic.Int32 }

func (f *fakeEnc) start(ctx context.Context, _ ...string) (io.ReadCloser, error) {
	f.starts.Add(1)
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		for i := 0; ctx.Err() == nil; i++ {
			if _, err := pw.Write([]byte{0, 0, 0, 1, 0x65, byte(i)}); err != nil {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	go func() { <-ctx.Done(); pw.Close() }()
	return pr, nil
}

func TestEspectadoresRecebemEEncoderPara(t *testing.T) {
	f := &fakeEnc{}
	h := New(f.start)
	ch, leave := h.Subscribe(Presets["media"])
	got := <-ch
	if !bytes.HasPrefix(got, []byte{0, 0, 0, 1}) {
		t.Fatalf("fluxo: %x", got)
	}
	ch2, leave2 := h.Subscribe(Presets["media"])
	<-ch2
	if f.starts.Load() < 2 {
		t.Fatal("novo espectador deveria reiniciar o encoder (quadro-chave)")
	}
	leave()
	leave2()
	if h.Viewers() != 0 {
		t.Fatal("viewers")
	}
	n := f.starts.Load()
	time.Sleep(50 * time.Millisecond)
	if f.starts.Load() != n {
		t.Fatal("encoder nao deveria reiniciar sem espectadores")
	}
}

func TestEspectadorLentoEDesconectado(t *testing.T) {
	f := &fakeEnc{}
	h := New(f.start)
	ch, leave := h.Subscribe(Presets["baixa"])
	defer leave()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("espectador que nao le deveria ser desconectado")
		default:
		}
		if h.Viewers() == 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	for range ch { // canal fechado
	}
}

func TestArgs(t *testing.T) {
	a := Args(Presets["alta"])
	if a[0] != "--output-format=h264" || a[2] != "1024x600" || a[len(a)-1] != "-" {
		t.Fatal(a)
	}
}
