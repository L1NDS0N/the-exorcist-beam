package cast

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFilaCheiaNaoApagaOqueToca(t *testing.T) {
	c := &Caster{Dir: t.TempDir(), MaxBytes: 1 << 20, Run: func(context.Context, string, ...string) ([]byte, error) { return nil, nil }}
	var ids []string
	for range 50 {
		it, _ := c.AddLink("https://exemplo.com/a.mp4", "")
		ids = append(ids, it.ID)
	}
	c.Play(context.Background(), ids[0], 0)
	c.AddLink("https://exemplo.com/b.mp4", "")
	if q, cur := c.Queue(); len(q) != 50 || q[cur].ID != ids[0] || q[1].ID != ids[2] {
		t.Fatal("deveria tirar o segundo e manter o que toca")
	}
	c.Play(context.Background(), ids[9], 0)
	c.AddLink("https://exemplo.com/c.mp4", "")
	if q, cur := c.Queue(); len(q) != 50 || q[cur].ID != ids[9] {
		t.Fatal("o indice do que toca saiu do lugar")
	}
}

func TestFilaUploadLinkEComandos(t *testing.T) {
	var calls []string
	c := &Caster{Dir: t.TempDir(), LocalURL: "http://127.0.0.1:8301", State: "/x/player.json", MaxBytes: 1 << 20,
		Run: func(_ context.Context, n string, a ...string) ([]byte, error) { calls = append(calls, n+" "+strings.Join(a, " ")); return nil, nil }}
	if _, err := c.Upload("virus.exe", strings.NewReader("x")); err == nil {
		t.Fatal("aceitou formato desconhecido")
	}
	it, err := c.Upload("Férias/praia.MP4", strings.NewReader("abc"))
	if err != nil || it.Kind != Video || !strings.HasPrefix(it.URL, "http://127.0.0.1:8301/media/") || strings.Contains(it.Name, "/") {
		t.Fatal(it, err)
	}
	if _, err := c.Upload("grande.mp3", strings.NewReader(strings.Repeat("a", 2<<20))); err == nil {
		t.Fatal("deveria limitar o tamanho")
	}
	if _, err := c.AddLink("file:///etc/passwd", ""); err == nil {
		t.Fatal("aceitou file://")
	}
	l, _ := c.AddLink("https://exemplo.com/live/tv.m3u8", "")
	if l.Kind != Video || l.Name != "tv.m3u8" {
		t.Fatal(l)
	}
	yt, _ := c.AddLink("https://www.youtube.com/watch?v=abc", "")
	if yt.Kind != Web || yt.Name != "YouTube" {
		t.Fatal("youtube deveria abrir no app", yt)
	}
	c.Play(context.Background(), yt.ID, 0)
	if !strings.Contains(calls[len(calls)-1], "android.intent.action.VIEW -d https://www.youtube.com/watch?v=abc") {
		t.Fatal(calls)
	}
	c.Remove(yt.ID)
	calls = nil
	if _, err := c.Play(context.Background(), it.ID, 0); err != nil || !strings.Contains(calls[0], "--es kind video") {
		t.Fatal(calls, err)
	}
	if n, _ := c.Play(context.Background(), "", +1); n.ID != l.ID {
		t.Fatal("proximo da fila")
	}
	if c.Control(context.Background(), "speed", "9") == nil || c.Control(context.Background(), "rm", "") == nil {
		t.Fatal("validacao de comando")
	}
	calls = nil
	c.Control(context.Background(), "speed", "1.5")
	if calls[0] != "am start -n "+Player+" --es cmd speed --es v 1.5" {
		t.Fatal(calls)
	}
	c.Remove(it.ID)
	if _, err := os.Stat(it.File); !os.IsNotExist(err) {
		t.Fatal("arquivo removido da fila deveria ser apagado")
	}
}

func TestUploadRespeitaEspacoLivre(t *testing.T) {
	c := &Caster{Dir: t.TempDir(), MaxBytes: 1 << 20}
	free := int64(10)
	c.Room = func(string) int64 { return free }
	if _, err := c.Upload("curto.mp3", strings.NewReader("0123456789")); err != nil {
		t.Fatal(err)
	}
	_, err := c.Upload("longo.mp3", strings.NewReader("0123456789a"))
	if err == nil || !strings.Contains(err.Error(), "sem espaço") {
		t.Fatalf("encheu o disco: %v", err)
	}
	if es, _ := os.ReadDir(c.Dir); len(es) != 1 {
		t.Fatalf("sobrou o arquivo recusado: %v", es)
	}
}

// Dois envios juntos: cada um caberia sozinho, os dois nao.
func TestEnviosJuntosNaoEnchemODisco(t *testing.T) {
	const mb = 1 << 20
	c := &Caster{Dir: t.TempDir(), MaxBytes: 100 * mb}
	c.Room = func(dir string) int64 { // disco de mentira com 6 MB livres
		left := int64(6 * mb)
		es, _ := os.ReadDir(dir)
		for _, e := range es {
			if i, err := os.Stat(filepath.Join(dir, e.Name())); err == nil {
				left -= i.Size()
			}
		}
		return left
	}
	ar, aw := io.Pipe()
	done := make(chan error, 1)
	go func() { _, err := c.Upload("a.mp4", ar); done <- err }()
	if _, err := aw.Write(make([]byte, 4*mb)); err != nil { // o primeiro ja ocupou quase tudo e segue aberto
		t.Fatal(err)
	}
	// Write volta quando o ultimo pedaco foi lido, um instante antes de ir ao disco: sem esperar,
	// as vezes o recusado era o primeiro, e o segundo cabia
	for i := 0; c.Room(c.Dir) > 2*mb; i++ {
		if i > 500 {
			t.Fatal("o primeiro envio nao chegou ao disco")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := c.Upload("b.mp4", strings.NewReader(strings.Repeat("x", 4*mb))); err == nil || !strings.Contains(err.Error(), "sem espaço") {
		t.Fatalf("o segundo envio devia parar: %v", err)
	}
	aw.Close()
	if err := <-done; err != nil {
		t.Fatalf("o primeiro devia terminar: %v", err)
	}
}

func TestMoverNaFila(t *testing.T) {
	c := &Caster{Dir: t.TempDir(), MaxBytes: 1 << 20, Run: func(context.Context, string, ...string) ([]byte, error) { return nil, nil }}
	var ids []string
	for _, n := range []string{"a", "b", "c", "d"} {
		it, _ := c.AddLink("https://exemplo.com/"+n+".mp4", "")
		ids = append(ids, it.ID)
	}
	c.Play(context.Background(), ids[1], 0)
	order := func() string {
		q, cur := c.Queue()
		s := ""
		for i, it := range q {
			s += strings.TrimSuffix(it.Name, ".mp4")
			if i == cur {
				s += "*"
			}
		}
		return s
	}
	for _, x := range []struct {
		id   string
		to   int
		want string
	}{{ids[3], 0, "dab*c"}, {ids[1], 3, "dacb*"}, {ids[0], 1, "dacb*"}} {
		if err := c.Move(x.id, x.to); err != nil || order() != x.want {
			t.Fatal(err, order(), "esperado", x.want)
		}
	}
	if c.Move("nada", 0) == nil || c.Move(ids[0], 4) == nil || c.Move(ids[0], -1) == nil {
		t.Fatal("aceitou posicao invalida")
	}
}

func TestSoFotoEnviadaViraMiniatura(t *testing.T) {
	c := &Caster{Dir: t.TempDir(), MaxBytes: 1 << 20}
	img, _ := c.Upload("praia.jpg", strings.NewReader("x"))
	vid, _ := c.Upload("praia.mp4", strings.NewReader("x"))
	link, _ := c.AddLink("https://exemplo.com/a.jpg", "")
	if _, ok := c.Photo(img.ID); !ok {
		t.Fatal("foto enviada deveria abrir")
	}
	for _, id := range []string{vid.ID, link.ID, "../x"} {
		if _, ok := c.Photo(id); ok {
			t.Fatal("so foto enviada", id)
		}
	}
}

func TestMiniaturaDoVideo(t *testing.T) {
	c := &Caster{Dir: t.TempDir(), MaxBytes: 1 << 20}
	vid, _ := c.Upload("praia.mp4", strings.NewReader("x"))
	link, _ := c.AddLink("https://exemplo.com/a.mp4", "")
	pic := func(w, h int) []byte {
		var b bytes.Buffer
		jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)), nil)
		return b.Bytes()
	}
	for name, err := range map[string]error{
		"nao e jpeg": c.SetThumb(vid.ID, []byte("<svg onload=x>")), "grande": c.SetThumb(vid.ID, pic(2000, 10)),
		"link": c.SetThumb(link.ID, pic(160, 90)), "fora da fila": c.SetThumb("../x", pic(160, 90)),
	} {
		if err == nil {
			t.Fatal("aceitou", name)
		}
	}
	if err := c.SetThumb(vid.ID, pic(160, 90)); err != nil {
		t.Fatal(err)
	}
	f, ok := c.Photo(vid.ID)
	if q, _ := c.Queue(); !ok || !q[0].Thumb {
		t.Fatal("a miniatura deveria aparecer na fila")
	}
	c.Remove(vid.ID)
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Fatal("a miniatura ficou no disco")
	}
}

func TestTocarEmSequencia(t *testing.T) {
	ran := 0
	c := &Caster{Dir: t.TempDir(), Run: func(context.Context, string, ...string) ([]byte, error) { ran++; return nil, nil }}
	if _, ok := c.Ended("x"); ok {
		t.Fatal("andou com a fila vazia")
	}
	var ids []string
	for _, n := range []string{"a", "b", "c"} {
		it, _ := c.AddLink("https://exemplo.com/"+n+".mp4", "")
		ids = append(ids, it.ID)
	}
	step := func(id string, want int) {
		t.Helper()
		_, was := c.Queue()
		it, ok := c.Ended(id)
		if _, cur := c.Queue(); cur != want || ok != (cur != was) || (ok && it.ID != ids[cur]) {
			t.Fatalf("atual %d, esperado %d (andou=%v)", cur, want, ok)
		}
	}
	c.SetAuto(false)
	step(ids[0], 0)
	c.SetAuto(true)
	step(ids[1], 0) // nao e o que toca
	step(ids[0], 1)
	step(ids[0], 1) // repetido
	step(ids[1], 2)
	step(ids[2], 2) // o ultimo
	c.Play(context.Background(), ids[1], 0)
	c.Remove(ids[1])
	if _, ok := c.Ended(ids[1]); ok {
		t.Fatal("andou com o item removido")
	}
	if ran != 1 {
		t.Fatal("so o Play pode abrir o player", ran)
	}
}
