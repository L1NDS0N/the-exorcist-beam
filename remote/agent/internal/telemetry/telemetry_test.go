package telemetry

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
	"unsafe"
)

var t0 = time.Date(2026, 12, 22, 20, 0, 0, 0, time.UTC)

func fill(b *Buffer, from, n int) {
	for i := from; i < from+n; i++ {
		b.Add(Sample{T: t0.Unix() + int64(i)*30, CPU: uint8(i % 100), App: "app.a"})
	}
}

func TestRingSobrescreveOMaisAntigo(t *testing.T) {
	b := New("")
	fill(b, 0, Cap+5)
	now := t0.Add(24 * time.Hour)
	got, _ := b.Read("ana/1", 0, now)
	if len(got) != Cap || got[0].T != t0.Unix()+5*30 {
		t.Fatalf("len=%d primeiro=%d", len(got), got[0].T-t0.Unix())
	}
	if last := got[len(got)-1].T; last != t0.Unix()+int64(Cap+4)*30 {
		t.Fatalf("ultimo=%d", last)
	}
}

func TestLimiteDeMemoria(t *testing.T) {
	if sz := Cap * int(unsafe.Sizeof(rec{})); sz > 128<<10 {
		t.Fatalf("buffer de %d bytes", sz)
	}
	b := New("")
	if b.ring != nil {
		t.Fatal("sem gravar, nada deve ser alocado")
	}
	fill(b, 0, 3*Cap)
	if len(b.ring) != Cap {
		t.Fatalf("ring cresceu para %d", len(b.ring))
	}
	// nomes iguais seguidos dividem o mesmo texto
	if unsafe.StringData(b.at(0).App) != unsafe.StringData(b.at(1).App) {
		t.Fatal("nome do app duplicado na memoria")
	}
}

func TestLoteSoSaiQuandoTodosConfirmam(t *testing.T) {
	b := New("")
	now := t0.Add(time.Hour)
	fill(b, 0, 10)
	_, curA := b.Read("ana/pc", 0, now)
	gotB, curB := b.Read("bia/cel", 0, now)
	if len(gotB) != 10 || b.Len() != 10 {
		t.Fatal("ler nao pode apagar")
	}
	b.Ack("ana/pc", curA, now)
	if b.Len() != 10 {
		t.Fatal("bia ainda nao confirmou")
	}
	b.Ack("bia/cel", curB, now)
	if b.Len() != 0 {
		t.Fatalf("sobraram %d", b.Len())
	}
	// o proximo lote traz so o que e novo
	fill(b, 10, 2)
	if got, _ := b.Read("ana/pc", curA, now); len(got) != 2 {
		t.Fatalf("novas=%d", len(got))
	}
}

func TestAckParcialECursorInvalido(t *testing.T) {
	b := New("")
	now := t0.Add(time.Hour)
	fill(b, 0, 10)
	_, cur := b.Read("ana/pc", 0, now)
	b.Ack("ana/pc", cur-4, now)
	if b.Len() != 4 {
		t.Fatalf("sobraram %d, quero 4", b.Len())
	}
	b.Ack("ana/pc", cur+1e6, now) // cursor do futuro vale so ate o que existe
	fill(b, 10, 1)
	if b.Len() != 1 {
		t.Fatal("ack do futuro apagou amostra que ninguem viu")
	}
	// cursor maior que tudo (agente reinstalado): entrega o que ha
	if got, c := b.Read("ana/pc", cur+1e9, now); len(got) != 1 || c != cur+1 {
		t.Fatalf("len=%d cursor=%d quero %d", len(got), c, cur+1)
	}
}

func TestPrazoMaximo(t *testing.T) {
	b := New("")
	fill(b, 0, 10)
	b.Read("sumiu/cel", 0, t0.Add(time.Hour))
	late := t0.Add(MaxAge + 2*time.Hour)
	b.Expire(late)
	if b.Len() != 0 {
		t.Fatal("amostra vencida continua no projetor")
	}
	// quem sumiu nao segura mais o lote dos outros
	b.Add(Sample{T: late.Unix()})
	_, cur := b.Read("ana/pc", 0, late)
	b.Ack("ana/pc", cur, late)
	if b.Len() != 0 {
		t.Fatal("navegador sumido ainda segura o lote")
	}
}

func TestSemLeitorGuardaEBufferVazioMantemCursor(t *testing.T) {
	b := New("")
	if got, c := b.Read("ana/pc", 77, t0); len(got) != 0 || c != 77 {
		t.Fatalf("vazio: %v %d", got, c)
	}
	b = New("")
	fill(b, 0, 3)
	if b.Len() != 3 {
		t.Fatal("sem nenhum navegador o lote espera")
	}
}

func TestLimiteDeNavegadores(t *testing.T) {
	b := New("")
	for i := range maxReaders + 5 {
		b.Read("ana/"+strings.Repeat("x", i+1), 0, t0.Add(time.Duration(i)*time.Second))
	}
	if len(b.readers) != maxReaders || b.readers["ana/x"] != nil {
		t.Fatalf("leitores=%d", len(b.readers))
	}
}

func TestDisco(t *testing.T) {
	f := filepath.Join(t.TempDir(), "telemetry.json")
	now := t0.Add(time.Hour)
	b := New(f)
	fill(b, 0, 6)
	b.Read("bia/cel", 0, now)
	_, cur := b.Read("ana/pc", 0, now)
	if err := b.Sync(true); err != nil {
		t.Fatal(err)
	}
	// reinicio: lote, cursores e quem ainda falta confirmar continuam
	b = New(f)
	b.Ack("ana/pc", cur, now)
	if b.Len() != 6 {
		t.Fatal("bia perdeu o lote no reinicio")
	}
	fill(b, 6, 1)
	if got, c := b.Read("ana/pc", cur, now); len(got) != 1 || c != cur+1 {
		t.Fatalf("depois do reinicio: %d amostras, cursor %d", len(got), c)
	}
	b.Ack("ana/pc", cur+1, now)
	b.Ack("bia/cel", cur+1, now)
	b.Sync(true)
	if raw, _ := os.ReadFile(f); strings.Contains(string(raw), "app.a") {
		t.Fatal("lote entregue continua no disco")
	}
	b.Sync(false)
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Fatal("desligar o espelho deve apagar o arquivo")
	}
	os.WriteFile(f, []byte(`{"next":5,"samples":[{"t"`), 0o600)
	if New(f).Len() != 0 {
		t.Fatal("arquivo cortado deve ser ignorado")
	}
}

func collector(out map[string]string) *Collector {
	return &Collector{
		Sys: fstest.MapFS{
			"class/thermal/thermal_zone0/temp": {Data: []byte("82300")},
			"class/thermal/thermal_zone1/temp": {Data: []byte("83840")},
		},
		Proc: fstest.MapFS{
			"meminfo": {Data: []byte("MemTotal: 1015808 kB\nMemAvailable: 543744 kB\nSwapTotal: 762368 kB\nSwapFree: 560640 kB\n")},
			"stat":    {Data: []byte("cpu 100 0 0 900 0\n")},
		},
		Run: func(_ context.Context, _ string, a ...string) ([]byte, error) { return []byte(out[a[0]]), nil },
	}
}

func TestCollect(t *testing.T) {
	const flow = "mCurrentFocus=Window{1 u0 io.github.aedev.flow/.Main}"
	c := collector(map[string]string{"power": "mWakefulness=Awake", "window": flow, "media_session": "state=PlaybackState {state=3,"})
	c.Prime()
	c.Proc.(fstest.MapFS)["stat"] = &fstest.MapFile{Data: []byte("cpu 150 0 0 950 0\n")}
	s, ok := c.Collect(context.Background(), t0)
	want := Sample{T: t0.Unix(), Temp: 83.8, CPU: 50, RAM: 531, Swap: 197, On: true, Play: true, App: "io.github.aedev.flow"}
	if !ok || s != want {
		t.Fatalf("%+v\nquero %+v", s, want)
	}
	// luz apagada (tela dormindo ou BlackActivity na frente): sem app
	black := "mCurrentFocus=Window{1 u0 io.hy300.painel/io.hy300.painel.BlackActivity}"
	for _, o := range []map[string]string{{"power": "mWakefulness=Asleep", "window": flow}, {"power": "mWakefulness=Awake", "window": black}} {
		if s, _ := collector(o).Collect(context.Background(), t0); s.On || s.App != "" || s.Temp == 0 {
			t.Fatalf("luz apagada: %+v", s)
		}
	}
	if _, ok := c.Collect(context.Background(), time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)); ok {
		t.Fatal("relogio nao acertado: a amostra cairia no dia errado")
	}
}

func TestQuemUsouEDiscoLimitado(t *testing.T) {
	c := collector(map[string]string{"power": "mWakefulness=Awake", "window": "mCurrentFocus=Window{1 u0 a.b/.C}"})
	c.Who = func(time.Time) string { return "ana" }
	if s, _ := c.Collect(context.Background(), t0); s.User != "ana" {
		t.Fatalf("quem usou: %+v", s)
	}
	f := filepath.Join(t.TempDir(), "telemetry.json")
	b := New(f)
	for i := range Cap {
		b.Add(Sample{T: t0.Unix() + int64(i), App: strings.Repeat("x", 120), User: "ana"})
	}
	if err := b.Sync(true); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(f)
	if st.Size() > MaxDisk {
		t.Fatalf("espelho com %d bytes passa do limite", st.Size())
	}
	if n := New(f).Len(); n == 0 || n == Cap {
		t.Fatalf("deveria guardar so as mais novas que cabem: %d", n)
	}
	if b.Len() != Cap {
		t.Fatal("o limite do disco nao mexe no buffer em memoria")
	}
}
