// Package acmex: certificado valido (Let's Encrypt via DNS-01) para um nome DuckDNS do usuario.
// Opcional. Sem laco em segundo plano: roda ao iniciar, ao salvar a config e quando o painel
// e aberto (no maximo a cada 6 h). Atualiza o IP no DuckDNS quando muda (DHCP).
package acmex

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/challenge/dns01"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/providers/dns/duckdns"
	"github.com/go-acme/lego/v4/registration"
)

// Resolvers publicos: o Android nao tem /etc/resolv.conf para o Go.
var Resolvers = []string{"1.1.1.1:53", "8.8.8.8:53"}

// UseResolvers faz o Go resolver nomes pelos DNS publicos quando o sistema nao tem resolv.conf.
func UseResolvers() {
	if _, err := os.Stat("/etc/resolv.conf"); err == nil {
		return
	}
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		var last error
		for _, r := range Resolvers {
			c, err := d.DialContext(ctx, network, r)
			if err == nil {
				return c, nil
			}
			last = err
		}
		return nil, last
	}}
}

var nameRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// Normalize aceita "nome", "nome.duckdns.org" ou URL e devolve "nome.duckdns.org".
func Normalize(in string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(in))
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
	s = strings.SplitN(s, "/", 2)[0]
	s = strings.SplitN(s, ":", 2)[0]
	s = strings.TrimSuffix(s, ".duckdns.org")
	if !nameRe.MatchString(s) {
		return "", errors.New("nome DuckDNS inválido")
	}
	return s + ".duckdns.org", nil
}

// Status e o que o painel mostra.
type Status struct {
	Domain    string    `json:"domain,omitempty"`
	Active    bool      `json:"active"`
	NotAfter  time.Time `json:"notAfter,omitempty"`
	IP        string    `json:"ip,omitempty"`
	LastError string    `json:"lastError,omitempty"`
	Busy      bool      `json:"busy"`
}

type state struct {
	IP        string    `json:"ip"`
	LastTry   time.Time `json:"lastTry"`
	LastError string    `json:"lastError"`
}

// Manager guarda o certificado e decide quando renovar.
type Manager struct {
	Dir     string
	Staging bool
	Now     func() time.Time
	LocalIP func() string
	HTTP    *http.Client
	Log     func(string, ...any)
	// Obtain pode ser trocado nos testes.
	Obtain func(ctx context.Context, domain, token string) (certPEM, keyPEM []byte, err error)
	// UpdateIP pode ser trocado nos testes.
	UpdateIP func(ctx context.Context, domain, token, ip string) error

	mu     sync.Mutex
	cert   *tls.Certificate
	leaf   *x509.Certificate
	domain string
	st     state
	busy   bool
	kicked time.Time
}

func New(dir string) *Manager {
	m := &Manager{Dir: dir, Now: time.Now, HTTP: &http.Client{Timeout: 30 * time.Second}, Log: func(string, ...any) {}}
	m.Obtain = m.obtainLE
	m.UpdateIP = m.updateIP
	m.LocalIP = func() string { return "" }
	if b, err := os.ReadFile(m.path("acme-state.json")); err == nil {
		_ = json.Unmarshal(b, &m.st)
	}
	m.load()
	return m
}

func (m *Manager) path(n string) string { return filepath.Join(m.Dir, n) }

func (m *Manager) load() {
	c, err := tls.LoadX509KeyPair(m.path("acme-cert.pem"), m.path("acme-key.pem"))
	if err != nil {
		return
	}
	leaf, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil || len(leaf.DNSNames) == 0 {
		return
	}
	m.cert, m.leaf, m.domain = &c, leaf, leaf.DNSNames[0]
}

func (m *Manager) saveState() {
	b, _ := json.Marshal(m.st)
	_ = os.WriteFile(m.path("acme-state.json"), b, 0o600)
}

// Get devolve o certificado valido para o SNI pedido (ou nil = usar o autoassinado).
func (m *Manager) Get(serverName string) *tls.Certificate {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cert != nil && strings.EqualFold(serverName, m.domain) && m.Now().Before(m.leaf.NotAfter) {
		return m.cert
	}
	return nil
}

// Status para o painel.
func (m *Manager) Status(domain string) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Status{Domain: domain, IP: m.st.IP, LastError: m.st.LastError, Busy: m.busy}
	if m.leaf != nil && m.domain == domain {
		s.Active = m.Now().Before(m.leaf.NotAfter)
		s.NotAfter = m.leaf.NotAfter
	}
	return s
}

// Kick roda a manutencao se faz mais de 6 h (ou force). Nao bloqueia.
func (m *Manager) Kick(domain, token string, force bool) {
	if domain == "" || token == "" {
		return
	}
	m.mu.Lock()
	if m.busy || (!force && m.Now().Sub(m.kicked) < 6*time.Hour) {
		m.mu.Unlock()
		return
	}
	m.busy, m.kicked = true, m.Now()
	m.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		m.Run(ctx, domain, token, force)
		m.mu.Lock()
		m.busy = false
		m.mu.Unlock()
	}()
}

// Run: atualiza o IP se mudou; emite/renova se faltar < 30 dias (backoff de 1 dia apos erro, salvo force).
func (m *Manager) Run(ctx context.Context, domain, token string, force bool) {
	now := m.Now()
	if ip := m.LocalIP(); ip != "" && (ip != m.st.IP || force) {
		if err := m.UpdateIP(ctx, domain, token, ip); err != nil {
			m.fail(token, "atualizar IP no DuckDNS: %v", err)
			return
		}
		m.mu.Lock()
		m.st.IP = ip
		m.saveState()
		m.mu.Unlock()
		m.Log("DuckDNS: %s -> %s", domain, ip)
	}
	m.mu.Lock()
	need := m.leaf == nil || m.domain != domain || m.leaf.NotAfter.Sub(now) < 30*24*time.Hour
	wait := !force && m.st.LastError != "" && now.Sub(m.st.LastTry) < 24*time.Hour
	m.mu.Unlock()
	if !need || wait {
		return
	}
	m.mu.Lock()
	m.st.LastTry = now
	m.saveState()
	m.mu.Unlock()
	certPEM, keyPEM, err := m.Obtain(ctx, domain, token)
	if err != nil {
		m.fail(token, "emitir certificado: %v", err)
		return
	}
	if err := os.WriteFile(m.path("acme-key.pem"), keyPEM, 0o600); err != nil {
		m.fail(token, "salvar chave: %v", err)
		return
	}
	if err := os.WriteFile(m.path("acme-cert.pem"), certPEM, 0o600); err != nil {
		m.fail(token, "salvar certificado: %v", err)
		return
	}
	m.mu.Lock()
	m.load()
	m.st.LastError = ""
	m.saveState()
	m.mu.Unlock()
	m.Log("certificado valido para %s ate %s", domain, m.Status(domain).NotAfter.Format("2006-01-02"))
}

// fail registra o erro sem o token: ele vem no endereco dos erros de rede do DuckDNS,
// e a mensagem aparece no painel e nos logs do app do projetor.
func (m *Manager) fail(token, f string, a ...any) {
	msg := fmt.Sprintf(f, a...)
	if token != "" {
		msg = strings.ReplaceAll(msg, token, "***")
	}
	m.mu.Lock()
	m.st.LastError = msg
	m.saveState()
	m.mu.Unlock()
	m.Log("%s", msg)
}

// updateIP: API do DuckDNS (resposta "OK"/"KO").
func (m *Manager) updateIP(ctx context.Context, domain, token, ip string) error {
	q := url.Values{"domains": {strings.TrimSuffix(domain, ".duckdns.org")}, "token": {token}, "ip": {ip}}
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://www.duckdns.org/update?"+q.Encode(), nil)
	r, err := m.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 64))
	if strings.TrimSpace(string(b)) != "OK" {
		return errors.New("DuckDNS recusou (token ou nome errado?)")
	}
	return nil
}

type user struct {
	key crypto.PrivateKey
	reg *registration.Resource
}

func (u *user) GetEmail() string                        { return "" }
func (u *user) GetRegistration() *registration.Resource { return u.reg }
func (u *user) GetPrivateKey() crypto.PrivateKey        { return u.key }

func (m *Manager) accountKey() (crypto.PrivateKey, error) {
	p := m.path("acme-account.pem")
	if b, err := os.ReadFile(p); err == nil {
		if blk, _ := pem.Decode(b); blk != nil {
			return x509.ParseECPrivateKey(blk.Bytes)
		}
	}
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, _ := x509.MarshalECPrivateKey(k)
	return k, os.WriteFile(p, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), 0o600)
}

// obtainLE: pedido real ao Let's Encrypt com desafio DNS-01 no DuckDNS.
func (m *Manager) obtainLE(ctx context.Context, domain, token string) ([]byte, []byte, error) {
	key, err := m.accountKey()
	if err != nil {
		return nil, nil, err
	}
	u := &user{key: key}
	cfg := lego.NewConfig(u)
	if m.Staging {
		cfg.CADirURL = lego.LEDirectoryStaging
	}
	cfg.Certificate.KeyType = certcrypto.EC256
	cfg.HTTPClient = m.HTTP
	cl, err := lego.NewClient(cfg)
	if err != nil {
		return nil, nil, err
	}
	dc := duckdns.NewDefaultConfig()
	dc.Token = token
	dc.HTTPClient = m.HTTP
	dc.PropagationTimeout = 4 * time.Minute
	prov, err := duckdns.NewDNSProviderConfig(dc)
	if err != nil {
		return nil, nil, err
	}
	if err := cl.Challenge.SetDNS01Provider(prov, dns01.AddRecursiveNameservers(Resolvers)); err != nil {
		return nil, nil, err
	}
	reg, err := cl.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true})
	if err != nil {
		return nil, nil, err
	}
	u.reg = reg
	res, err := cl.Certificate.Obtain(certificate.ObtainRequest{Domains: []string{domain}, Bundle: true})
	if err != nil {
		return nil, nil, err
	}
	return res.Certificate, res.PrivateKey, nil
}
