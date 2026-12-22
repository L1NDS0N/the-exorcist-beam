// Package tlsx: certificado autoassinado do agente e porta unica HTTP+HTTPS (issue #3).
package tlsx

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// LocalIPs lista os IPv4 da maquina (sem loopback).
func LocalIPs() []net.IP {
	var out []net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
			out = append(out, n.IP.To4())
		}
	}
	return out
}

// LoadOrCreate le o certificado de path (PEM com chave+cert). Se nao existir,
// estiver vencendo ou nao cobrir algum dos IPs atuais, gera outro.
func LoadOrCreate(path string, ips []net.IP, now time.Time) (tls.Certificate, error) {
	if b, err := os.ReadFile(path); err == nil {
		if c, err := tls.X509KeyPair(b, b); err == nil {
			leaf, _ := x509.ParseCertificate(c.Certificate[0])
			if leaf != nil && now.Add(30*24*time.Hour).Before(leaf.NotAfter) && covers(leaf, ips) {
				c.Leaf = leaf
				return c, nil
			}
		}
	}
	pemBytes, err := Generate(ips, now)
	if err != nil {
		return tls.Certificate{}, err
	}
	if path != "" {
		if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
			return tls.Certificate{}, err
		}
	}
	c, err := tls.X509KeyPair(pemBytes, pemBytes)
	if err == nil {
		c.Leaf, _ = x509.ParseCertificate(c.Certificate[0])
	}
	return c, err
}

func covers(c *x509.Certificate, ips []net.IP) bool {
	for _, ip := range ips {
		if !slices.ContainsFunc(c.IPAddresses, ip.Equal) {
			return false
		}
	}
	return true
}

// Generate cria chave ECDSA P-256 + certificado (2 anos) para os IPs e nomes locais.
func Generate(ips []net.IP, now time.Time) ([]byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	tpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "HY300 projetor", Organization: []string{"hy300d"}},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(2 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost", "hy300.local"},
		IPAddresses:  append([]net.IP{net.IPv4(127, 0, 0, 1)}, ips...),
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	kb, _ := x509.MarshalECPrivateKey(key)
	out := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb})
	return append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...), nil
}

// Fingerprint e o SHA-256 do certificado (para conferir no navegador).
func Fingerprint(c tls.Certificate) string {
	h := sha256.Sum256(c.Certificate[0])
	s := strings.ToUpper(hex.EncodeToString(h[:]))
	var parts []string
	for i := 0; i < len(s); i += 2 {
		parts = append(parts, s[i:i+2])
	}
	return strings.Join(parts, ":")
}

// Listener separa conexoes TLS (primeiro byte 0x16) das HTTP puras na mesma porta.
// HTTP puro recebe um redirecionamento para https://mesmo-host.
type Listener struct {
	net.Listener
	Config *tls.Config
	tlsQ   chan net.Conn
	plainQ chan net.Conn
	done   chan struct{}
	once   sync.Once
	err    error
}

func NewListener(inner net.Listener, cfg *tls.Config) *Listener {
	l := &Listener{Listener: inner, Config: cfg, tlsQ: make(chan net.Conn), plainQ: make(chan net.Conn), done: make(chan struct{})}
	go l.loop()
	go http.Serve(queueListener{l, l.plainQ}, http.HandlerFunc(redirect))
	return l
}

// Temporario: um 301 ficaria gravado no navegador e quebraria o acesso ao desligar o HTTPS.
func redirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "https://"+r.Host+r.URL.RequestURI(), http.StatusTemporaryRedirect)
}

func (l *Listener) loop() {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			l.err = err
			l.once.Do(func() { close(l.done) })
			return
		}
		go l.route(c)
	}
}

func (l *Listener) route(c net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	br := bufio.NewReader(c)
	first, err := br.Peek(1)
	_ = c.SetReadDeadline(time.Time{})
	if err != nil {
		c.Close()
		return
	}
	var pc net.Conn = &peekConn{Conn: c, r: br}
	q := l.plainQ
	if first[0] == 0x16 {
		pc, q = tls.Server(pc, l.Config), l.tlsQ
	}
	select {
	case q <- pc:
	case <-l.done:
		c.Close()
	}
}

// Accept devolve so as conexoes TLS.
func (l *Listener) Accept() (net.Conn, error) { return queueListener{l, l.tlsQ}.Accept() }

func (l *Listener) Close() error {
	l.once.Do(func() { close(l.done) })
	return l.Listener.Close()
}

type peekConn struct {
	net.Conn
	r *bufio.Reader
}

func (p *peekConn) Read(b []byte) (int, error) { return p.r.Read(b) }

type queueListener struct {
	l *Listener
	q chan net.Conn
}

func (q queueListener) Accept() (net.Conn, error) {
	select {
	case c := <-q.q:
		return c, nil
	case <-q.l.done:
		return nil, errors.Join(errors.New("listener fechado"), q.l.err)
	}
}
func (q queueListener) Close() error   { return nil }
func (q queueListener) Addr() net.Addr { return q.l.Addr() }
