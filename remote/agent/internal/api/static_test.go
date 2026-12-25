package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

func TestPainelSaiComprimidoEPedacoAntigoDa404(t *testing.T) {
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write([]byte("console.log(1)"))
	zw.Close()
	s, _, _ := newTest(t)
	s.Web = fstest.MapFS{"index.html": {Data: []byte("<html>painel</html>")}, "assets/a-1.js.gz": {Data: gz.Bytes()}}
	get := func(url, enc string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", url, nil)
		req.Header.Set("Accept-Encoding", enc)
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		return rec
	}
	r := get("/assets/a-1.js", "gzip, br")
	if r.Header().Get("Content-Encoding") != "gzip" || !strings.HasPrefix(r.Header().Get("Content-Type"), "text/javascript") || !bytes.Equal(r.Body.Bytes(), gz.Bytes()) {
		t.Fatalf("gzip: %v", r.Header())
	}
	if !strings.Contains(r.Header().Get("Cache-Control"), "immutable") {
		t.Fatal("asset com hash deveria ficar em cache")
	}
	if r = get("/assets/a-1.js", ""); r.Header().Get("Content-Encoding") != "" || r.Body.String() != "console.log(1)" {
		t.Fatalf("sem gzip: %v %q", r.Header(), r.Body)
	}
	if r = get("/assets/velho-0.js", "gzip"); r.Code != http.StatusNotFound || strings.Contains(r.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("pedaco inexistente: %d %v", r.Code, r.Header())
	}
	if r = get("/sala/ABCD", "gzip"); r.Code != 200 || !strings.Contains(r.Body.String(), "painel") {
		t.Fatalf("rota do painel: %d", r.Code)
	}
	for _, url := range []string{"/", "/sala/ABCD", "/assets/a-1.js"} {
		h := get(url, "gzip").Header()
		for k, v := range map[string]string{"Content-Security-Policy": "frame-ancestors 'none'", "X-Frame-Options": "DENY",
			"X-Content-Type-Options": "nosniff", "Referrer-Policy": "same-origin"} {
			if h.Get(k) != v {
				t.Errorf("%s: %s = %q", url, k, h.Get(k))
			}
		}
	}
}

func TestPrintUmPorVez(t *testing.T) {
	s, _, _ := newTest(t)
	inner := s.Capture
	var n, busy, most atomic.Int32
	s.Capture = func(ctx context.Context) ([]byte, error) {
		n.Add(1)
		most.Store(max(most.Load(), busy.Add(1)))
		defer busy.Add(-1)
		time.Sleep(50 * time.Millisecond)
		return inner(ctx)
	}
	h := s.Handler()
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			if r := do(h, "GET", "/api/preview?w=320", ""); r.Code != 200 {
				t.Errorf("preview: %d", r.Code)
			}
		})
	}
	wg.Wait()
	if n.Load() != 1 || most.Load() != 1 {
		t.Fatalf("5 paineis deveriam dividir 1 print: %d capturas, %d juntas", n.Load(), most.Load())
	}
}

// quebra na primeira escrita, como um app do projetor que morreu no meio.
type brokenWriter struct{}

func (w brokenWriter) Header() http.Header       { return http.Header{} }
func (w brokenWriter) WriteHeader(int)           {}
func (w brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestFalarSoltaOFluxoQuandoAEscritaFalha(t *testing.T) {
	s, _, _ := newTest(t)
	s.talk.peers = 1
	done := make(chan struct{})
	go func() {
		s.talkStream(brokenWriter{}, httptest.NewRequest("GET", "/talk/stream", nil))
		close(done)
	}()
	sink := func() chan []byte { s.talk.mu.Lock(); defer s.talk.mu.Unlock(); return s.talk.sink }
	for sink() == nil {
		time.Sleep(time.Millisecond)
	}
	sink() <- talkFrame(talkStop, nil)
	<-done
	if sink() != nil {
		t.Fatal("o fluxo morto continuou registrado: o painel diria que o projetor esta ouvindo")
	}
}
