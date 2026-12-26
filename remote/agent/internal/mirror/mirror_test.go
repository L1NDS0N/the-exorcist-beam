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

// lastBitrate guarda o ultimo --bit-rate pedido ao encoder.
func lastBitrate(f *fakeEnc, last *atomic.Value) Start {
	return func(ctx context.Context, args ...string) (io.ReadCloser, error) {
		last.Store(args[4])
		return f.start(ctx, args...)
	}
}

func waitRate(t *testing.T, last *atomic.Value, want string) {
	t.Helper()
	for range 200 {
		if last.Load() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("bitrate %v, queria %s", last.Load(), want)
}

func drain(ch <-chan []byte) {
	go func() {
		for range ch {
		}
	}()
}

func TestValeAQualidadeMaisLeve(t *testing.T) {
	var last atomic.Value
	h := New(lastBitrate(&fakeEnc{}, &last))
	a, leaveA := h.Subscribe(Presets["baixa"])
	drain(a)
	waitRate(t, &last, "1000000")
	b, leaveB := h.Subscribe(Presets["alta"])
	drain(b)
	time.Sleep(50 * time.Millisecond)
	waitRate(t, &last, "1000000") // quem entra depois nao pesa para quem pediu leve
	leaveA()
	waitRate(t, &last, "5000000")
	leaveB()
}

func TestQuedaDoLentoNaoSobeNaHora(t *testing.T) {
	var last atomic.Value
	h := New(lastBitrate(&fakeEnc{}, &last))
	h.calm = 300 * time.Millisecond
	_, leaveA := h.Subscribe(Presets["baixa"]) // nao le: cai por fila cheia
	defer leaveA()
	b, leaveB := h.Subscribe(Presets["alta"])
	defer leaveB()
	drain(b)
	for h.Viewers() == 2 {
		time.Sleep(2 * time.Millisecond)
	}
	if last.Load() != "1000000" {
		t.Fatal("subiu na hora da queda")
	}
	waitRate(t, &last, "5000000")
}
