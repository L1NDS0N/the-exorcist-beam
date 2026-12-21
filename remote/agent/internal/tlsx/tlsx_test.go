package tlsx

import (
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCertCobreIPsERegeneraQuandoMuda(t *testing.T) {
	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	f := filepath.Join(t.TempDir(), "cert.pem")
	a, err := LoadOrCreate(f, []net.IP{net.ParseIP("192.168.1.35")}, now)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := LoadOrCreate(f, []net.IP{net.ParseIP("192.168.1.35")}, now)
	if Fingerprint(a) != Fingerprint(b) {
		t.Fatal("deveria reaproveitar o certificado")
	}
	c, _ := LoadOrCreate(f, []net.IP{net.ParseIP("192.168.1.40")}, now)
	if Fingerprint(a) == Fingerprint(c) {
		t.Fatal("IP novo deveria gerar outro certificado")
	}
	if err := c.Leaf.VerifyHostname("192.168.1.40"); err != nil {
		t.Fatal(err)
	}
}

func TestPortaUnicaHTTPeHTTPS(t *testing.T) {
	cert, _ := LoadOrCreate("", []net.IP{net.ParseIP("127.0.0.1")}, time.Now())
	inner, _ := net.Listen("tcp", "127.0.0.1:0")
	l := NewListener(inner, &tls.Config{Certificates: []tls.Certificate{cert}})
	defer l.Close()
	go http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "seguro") }))
	addr := inner.Addr().String()

	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := noFollow.Get("http://" + addr + "/x?y=1")
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != 301 || r.Header.Get("Location") != "https://"+addr+"/x?y=1" {
		t.Fatalf("redirect: %d %q", r.StatusCode, r.Header.Get("Location"))
	}
	tc := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	r, err = tc.Get("https://" + addr + "/")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r.Body)
	if !strings.Contains(string(b), "seguro") {
		t.Fatalf("https: %q", b)
	}
}
