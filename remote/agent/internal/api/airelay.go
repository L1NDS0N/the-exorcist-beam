package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"
)

// Repasse opcional de IA: alguns provedores compatíveis com OpenAI bloqueiam
// chamadas do navegador (CORS). O navegador manda o pedido aqui e o projetor só
// encaminha. A chave chega no corpo, vai no Authorization ao provedor e nunca é
// gravada nem registrada em log (o log tem só host e status).

const (
	relayMaxReq     = 1 << 20  // 1 MiB de pedido
	relayMaxResp    = 8 << 20  // 8 MiB de resposta
	relayTimeout    = 120 * time.Second
	relayPerMinute  = 30
	relayMaxPathLen = 256
	relayPerUser    = 1 // pedidos ao mesmo tempo por pessoa
	relayTotal      = 3 // e no projetor inteiro
)

type relayReq struct {
	Base   string `json:"base"`
	Path   string `json:"path"`
	Method string `json:"method"`
	Key    string `json:"key"`
	Body   string `json:"body"`
}

// relayIPAllowed barra loopback, redes privadas, link-local, CGNAT e afins (SSRF).
func relayIPAllowed(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsValid() || a.Zone() != "" || a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast() ||
		a.IsMulticast() || a.IsUnspecified() || a.IsInterfaceLocalMulticast() {
		return false
	}
	for _, p := range []string{"100.64.0.0/10", "0.0.0.0/8", "192.0.0.0/24", "198.18.0.0/15", "240.0.0.0/4", "64:ff9b::/96", "64:ff9b:1::/48", "2001::/32", "2002::/16"} {
		if netip.MustParsePrefix(p).Contains(a) {
			return false
		}
	}
	return true
}

// relayTarget monta a URL final: só https na porta 443, caminho dentro da URL base.
func relayTarget(base, p string) (*url.URL, error) {
	b, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || b.Scheme != "https" || b.Host == "" || b.User != nil || b.RawQuery != "" || b.Fragment != "" {
		return nil, errors.New("URL base precisa ser https://")
	}
	if p := b.Port(); p != "" && p != "443" {
		return nil, errors.New("o repasse só fala com provedores na porta 443; tire a porta da URL base")
	}
	if len(p) > relayMaxPathLen || !strings.HasPrefix(p, "/") || strings.Contains(p, "..") || strings.ContainsAny(p, "?#\\%@") {
		return nil, errors.New("caminho inválido")
	}
	full := path.Clean(b.Path + p)
	if !strings.HasPrefix(full, b.Path+"/") {
		return nil, errors.New("caminho fora da URL base")
	}
	b.Path = full
	return b, nil
}

type relayLimiter struct {
	mu    sync.Mutex
	m     map[string][]time.Time
	busy  map[string]int // pedidos em curso por pessoa
	total int
}

// enter ocupa uma vaga até leave; mine diz se quem encheu foi a própria pessoa.
func (l *relayLimiter) enter(user string) (ok, mine bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.busy[user] >= relayPerUser {
		return false, true
	}
	if l.total >= relayTotal {
		return false, false
	}
	if l.busy == nil {
		l.busy = map[string]int{}
	}
	l.busy[user]++
	l.total++
	return true, false
}

func (l *relayLimiter) leave(user string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.total--
	if l.busy[user]--; l.busy[user] <= 0 {
		delete(l.busy, user)
	}
}

func (l *relayLimiter) allow(user string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil {
		l.m = map[string][]time.Time{}
	}
	keep := l.m[user][:0]
	for _, t := range l.m[user] {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	if len(keep) >= relayPerMinute {
		l.m[user] = keep
		return false
	}
	l.m[user] = append(keep, now)
	return true
}

var aiRelayLimit relayLimiter

// relayDialer resolve o host e confere porta e IP na própria conexão. Vale para o
// repasse de IA e para as notificações.
func relayDialer(allow func(netip.Addr) bool) func(ctx context.Context, network, addr string) (net.Conn, error) {
	d := &net.Dialer{Timeout: 10 * time.Second}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if port != "443" {
			return nil, fmt.Errorf("porta não permitida: %s", port)
		}
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			if !allow(ip) {
				return nil, fmt.Errorf("endereço bloqueado: %s", host)
			}
		}
		err = errors.New("host sem endereço")
		for _, ip := range ips { // o primeiro pode ser um IPv6 sem rota
			var c net.Conn
			if c, err = d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port)); err == nil {
				return c, nil
			}
		}
		return nil, err
	}
}

func newRelayClient(allow func(netip.Addr) bool) *http.Client {
	return &http.Client{
		Transport: &http.Transport{DialContext: relayDialer(allow), TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 60 * time.Second, Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

var defaultRelayClient = newRelayClient(relayIPAllowed)

func (s *Server) aiRelay(w http.ResponseWriter, r *http.Request) {
	s.aiRelayWith(w, r, defaultRelayClient, &aiRelayLimit)
}

func (s *Server) aiRelayWith(w http.ResponseWriter, r *http.Request, client *http.Client, lim *relayLimiter) {
	u := userFrom(r)
	if u.Name == "" {
		http.Error(w, "login necessário", http.StatusUnauthorized)
		return
	}
	if !lim.allow(u.Name, time.Now()) {
		http.Error(w, "muitos pedidos ao repasse; espere um minuto", http.StatusTooManyRequests)
		return
	}
	var b relayReq
	if err := json.NewDecoder(io.LimitReader(r.Body, relayMaxReq)).Decode(&b); err != nil {
		http.Error(w, "pedido inválido", http.StatusBadRequest)
		return
	}
	if b.Method == "" {
		b.Method = http.MethodPost
	}
	if b.Method != http.MethodGet && b.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusBadRequest)
		return
	}
	target, err := relayTarget(b.Base, b.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if ok, mine := lim.enter(u.Name); !ok {
		msg := "o projetor já está atendendo outros pedidos de IA; tente em instantes"
		if mine {
			msg = "você já tem um pedido de IA em andamento; espere ele terminar"
		}
		http.Error(w, msg, http.StatusTooManyRequests)
		return
	}
	defer lim.leave(u.Name)
	ctx, cancel := context.WithTimeout(r.Context(), relayTimeout)
	defer cancel()
	var body io.Reader
	if b.Method == http.MethodPost {
		body = bytes.NewReader([]byte(b.Body))
	}
	out, err := http.NewRequestWithContext(ctx, b.Method, target.String(), body)
	if err != nil {
		http.Error(w, "pedido inválido", http.StatusBadRequest)
		return
	}
	// só o necessário: nada de cookies ou cabeçalhos do navegador
	out.Header.Set("Accept", "application/json, text/event-stream")
	out.Header.Set("User-Agent", "exorcist-beam-relay")
	if b.Method == http.MethodPost {
		out.Header.Set("Content-Type", "application/json")
	}
	if b.Key != "" {
		out.Header.Set("Authorization", "Bearer "+b.Key)
	}
	resp, err := client.Do(out)
	if err != nil {
		log.Printf("ai-relay %s erro de rede", target.Host)
		http.Error(w, "o projetor não conseguiu falar com o provedor", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	log.Printf("ai-relay %s %d", target.Host, resp.StatusCode)
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-AI-Relay", "1")
	w.WriteHeader(resp.StatusCode)
	fl, _ := w.(http.Flusher)
	buf := make([]byte, 8<<10)
	src := io.LimitReader(resp.Body, relayMaxResp)
	for {
		n, rerr := src.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			if fl != nil {
				fl.Flush()
			}
		}
		if rerr != nil {
			return
		}
	}
}
