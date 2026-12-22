package acmex

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func fakeCert(domain string, notAfter time.Time) ([]byte, []byte) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: domain}, DNSNames: []string{domain}, NotBefore: t0.Add(-time.Hour), NotAfter: notAfter}
	der, _ := x509.CreateCertificate(rand.Reader, tpl, tpl, &k.PublicKey, k)
	kd, _ := x509.MarshalECPrivateKey(k)
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kd})
}

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{"exorcistbeam": "exorcistbeam.duckdns.org", "https://ExorcistBeam.duckdns.org:8300/x": "exorcistbeam.duckdns.org"} {
		if got, err := Normalize(in); err != nil || got != want {
			t.Fatal(in, got, err)
		}
	}
	for _, bad := range []string{"", "a b", "-x", "x;rm"} {
		if _, err := Normalize(bad); err == nil {
			t.Fatal("aceitou", bad)
		}
	}
}

func TestEmiteAtualizaIPERespeitaBackoff(t *testing.T) {
	m := New(t.TempDir())
	now := t0
	m.Now = func() time.Time { return now }
	ip := "192.168.1.35"
	m.LocalIP = func() string { return ip }
	var ups []string
	m.UpdateIP = func(_ context.Context, d, tok, ip string) error { ups = append(ups, ip); return nil }
	obtains := 0
	fail := true
	m.Obtain = func(_ context.Context, d, tok string) ([]byte, []byte, error) {
		obtains++
		if fail {
			return nil, nil, errors.New("rate limit")
		}
		c, k := fakeCert(d, now.Add(90*24*time.Hour))
		return c, k, nil
	}
	const dom = "exorcistbeam.duckdns.org"
	ctx := context.Background()
	m.Run(ctx, dom, "tok", false)
	if len(ups) != 1 || obtains != 1 || m.Status(dom).LastError == "" {
		t.Fatal("1a tentativa", ups, obtains)
	}
	m.Run(ctx, dom, "tok", false) // mesmo IP, erro recente: nao tenta de novo
	if len(ups) != 1 || obtains != 1 {
		t.Fatal("deveria esperar o backoff", ups, obtains)
	}
	fail = false
	now = now.Add(25 * time.Hour)
	ip = "192.168.1.50" // DHCP mudou
	m.Run(ctx, dom, "tok", false)
	if len(ups) != 2 || obtains != 2 || !m.Status(dom).Active {
		t.Fatal("deveria emitir e atualizar IP", ups, obtains, m.Status(dom))
	}
	if m.Get(dom) == nil || m.Get("192.168.1.50") != nil {
		t.Fatal("SNI")
	}
	m.Run(ctx, dom, "tok", false) // valido por 90 dias: nada a fazer
	if obtains != 2 {
		t.Fatal("renovou cedo demais")
	}
	now = now.Add(70 * 24 * time.Hour) // faltam < 30 dias
	m.Run(ctx, dom, "tok", false)
	if obtains != 3 {
		t.Fatal("deveria renovar")
	}
	if New(m.Dir).Get(dom) == nil { // persistiu
		t.Fatal("nao recarregou do disco")
	}
}

func TestErroNaoMostraOToken(t *testing.T) {
	m := New(t.TempDir())
	m.LocalIP = func() string { return "192.168.0.9" }
	m.UpdateIP = func(_ context.Context, d, token, _ string) error {
		return errors.New(`Get "https://www.duckdns.org/update?token=` + token + `": timeout`)
	}
	var logged string
	m.Log = func(f string, a ...any) { logged = fmt.Sprintf(f, a...) }
	m.Run(context.Background(), "x.duckdns.org", "tok-secreto", true)
	if e := m.Status("x.duckdns.org").LastError; e == "" || strings.Contains(e+logged, "tok-secreto") {
		t.Fatal(e, logged)
	}
}
