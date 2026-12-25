package api

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/tlsx"
	"rsc.io/qr"
)

// Autocadastro (#69): o celular ou o painel pede uma conta nova; o projetor mostra um codigo de
// 6 digitos e um QR (2 min). So quem esta na sala ve o codigo, entao isso prova presenca fisica.
// O mesmo fluxo loga um aparelho novo numa conta existente (modo "device", com a senha).

const (
	signupTTL      = 2 * time.Minute
	signupTries    = 5 // codigos errados antes de cancelar o pedido
	signupPerMin   = 3 // pedidos por IP por minuto
	signupLogLimit = 50
)

type signupReq struct {
	id, secret, code string
	name, pass       string
	device           bool // so logar (conta ja existe)
	ip, agent        string
	expires          time.Time
	tries            int
	alertID          string
}

// SignupEvent e uma linha do log que o admin ve em Usuarios.
type SignupEvent struct {
	At     time.Time `json:"at"`
	Name   string    `json:"name"`
	IP     string    `json:"ip"`
	Mode   string    `json:"mode"`   // "nova" ou "aparelho"
	Result string    `json:"result"` // pedido, criada, logado, recusado, expirado, codigo-errado, limite
}

type signups struct {
	mu      sync.Mutex
	pending *signupReq // um pedido por vez no projetor
	byIP    hits
	swept   time.Time
	log     []SignupEvent
}

func (g *signups) record(e SignupEvent) {
	g.log = append(g.log, e)
	if len(g.log) > signupLogLimit {
		g.log = g.log[len(g.log)-signupLogLimit:]
	}
}

// allowIP: no maximo signupPerMin pedidos por IP no ultimo minuto (chamar com mu).
func (g *signups) allowIP(ip string, now time.Time) bool {
	if g.byIP == nil {
		g.byIP = hits{}
	}
	if now.Sub(g.swept) >= time.Minute {
		g.swept = now
		g.byIP.prune(now, time.Minute)
	}
	keep := g.byIP[ip][:0]
	for _, t := range g.byIP[ip] {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	if len(keep) >= signupPerMin {
		g.byIP[ip] = keep
		return false
	}
	if !g.byIP.room(ip, now, time.Minute, signupPerMin) {
		return false
	}
	g.byIP[ip] = append(keep, now)
	return true
}

func sixDigits() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	return fmt.Sprintf("%06d", n.Int64())
}

func (s *Server) signupEnabled() bool {
	return s.Ask != nil && s.Config != nil && s.Config.Get().Server.SelfSignup
}

func (s *Server) signupRoutes(m *http.ServeMux) {
	m.HandleFunc("POST /api/auth/signup/start", s.signupStart)
	m.HandleFunc("POST /api/auth/signup/confirm", s.signupConfirm)
	m.HandleFunc("POST /api/auth/signup/cancel", s.signupCancel)
	m.HandleFunc("GET /api/admin/signups", func(w http.ResponseWriter, _ *http.Request) {
		s.signup.mu.Lock()
		out := append([]SignupEvent{}, s.signup.log...)
		s.signup.mu.Unlock()
		writeJSON(w, map[string]any{"enabled": s.signupEnabled(), "log": out})
	})
	m.HandleFunc("POST /api/admin/signups", func(w http.ResponseWriter, r *http.Request) { // PUT /api/settings nao mexe em Server
		var b struct{ Enabled bool }
		if !readJSON(w, r, &b) {
			return
		}
		if err := s.Config.Update(func(v *settings.Values) { v.Server.SelfSignup = b.Enabled }); err != nil {
			http.Error(w, "não deu para salvar: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (s *Server) signupStart(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name, Password string
		Device         bool
	}
	if !readJSON(w, r, &b) {
		return
	}
	if !s.signupEnabled() {
		http.Error(w, "o autocadastro está desligado neste projetor", http.StatusForbidden)
		return
	}
	ip, now := clientIP(r), s.Now()
	mode := "nova"
	if b.Device {
		mode = "aparelho"
	}
	g := &s.signup
	g.mu.Lock()
	if !g.allowIP(ip, now) {
		g.record(SignupEvent{now, b.Name, ip, mode, "limite"})
		g.mu.Unlock()
		http.Error(w, "muitos pedidos; aguarde um minuto", http.StatusTooManyRequests)
		return
	}
	if p := g.pending; p != nil && now.Before(p.expires) {
		g.mu.Unlock()
		http.Error(w, "já há um pedido aguardando no projetor; tente em instantes", http.StatusConflict)
		return
	}
	g.mu.Unlock()

	// so o aparelho novo confere senha: e so ai que a tentativa conta antes da resposta
	if b.Device && !s.lim.attempt(ip, now) || s.lim.blocked(ip, now) && !b.Device {
		http.Error(w, "muitas tentativas; aguarde alguns minutos", http.StatusTooManyRequests)
		return
	}
	if b.Device {
		if err := s.Auth.Authenticate(b.Name, b.Password); err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		s.lim.ok(ip, now)
	} else if err := s.Auth.CheckNew(b.Name, b.Password); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	p := &signupReq{id: randID(), secret: randID() + randID(), code: sixDigits(), name: b.Name, pass: b.Password,
		device: b.Device, ip: ip, agent: r.UserAgent(), expires: now.Add(signupTTL)}
	p.alertID = fmt.Sprintf("signup%x", p.id[:6])
	g.mu.Lock()
	if q := g.pending; q != nil && now.Before(q.expires) { // corrida com outro pedido
		g.mu.Unlock()
		http.Error(w, "já há um pedido aguardando no projetor; tente em instantes", http.StatusConflict)
		return
	}
	g.pending = p
	g.record(SignupEvent{now, b.Name, ip, mode, "pedido"})
	g.mu.Unlock()

	scheme := "http://"
	if s.TLS {
		scheme = "https://"
	}
	var png []byte
	if c, err := qr.Encode(scheme+s.qrHost(r.Host, tlsx.LocalIPs())+"/"+s.pinQuery()+"#signup="+p.secret, qr.M); err == nil {
		c.Scale = 8
		png = c.PNG()
	}
	title := "Novo usuário: " + b.Name
	if b.Device {
		title = "Novo aparelho: " + b.Name
	}
	al := guard.Alert{ID: p.alertID, Title: title,
		Message: "Código: " + p.code[:3] + " " + p.code[3:] + "\nLeia o QR pelo app ou digite o código no aparelho.\nExpira em 2 minutos.",
		Buttons: []string{"Recusar"}, TTL: int(signupTTL.Seconds()), Square: true, NoFocus: true}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), signupTTL+5*time.Second)
		defer cancel()
		res, err := s.Ask(ctx, al, png)
		if err != nil {
			log.Printf("autocadastro: o aviso nao abriu no projetor (%v)", err)
		}
		if err != nil || res.Button != 0 {
			return // sem resposta: o pedido vence sozinho (expires)
		}
		g.mu.Lock()
		defer g.mu.Unlock()
		if g.pending == p { // Recusar no projetor
			g.pending = nil
			g.record(SignupEvent{s.Now(), p.name, p.ip, mode, "recusado"})
		}
	}()
	writeJSON(w, map[string]any{"id": p.id, "expiresAt": p.expires})
}

// signupConfirm: o aparelho manda o codigo digitado ou o segredo do QR. Comparacao em tempo constante.
func (s *Server) signupConfirm(w http.ResponseWriter, r *http.Request) {
	var b struct{ ID, Code, Secret string }
	if !readJSON(w, r, &b) {
		return
	}
	ip, now := clientIP(r), s.Now()
	if s.lim.blocked(ip, now) {
		http.Error(w, "muitas tentativas; aguarde alguns minutos", http.StatusTooManyRequests)
		return
	}
	g := &s.signup
	g.mu.Lock()
	p := g.pending
	if p == nil || !now.Before(p.expires) || (b.ID != "" && subtle.ConstantTimeCompare([]byte(b.ID), []byte(p.id)) != 1) {
		if p != nil && !now.Before(p.expires) {
			g.pending = nil
		}
		g.mu.Unlock()
		s.lim.fail(ip, now)
		http.Error(w, "pedido expirado ou inexistente; comece de novo", http.StatusGone)
		return
	}
	ok := false
	switch {
	case b.Secret != "":
		ok = subtle.ConstantTimeCompare([]byte(b.Secret), []byte(p.secret)) == 1
	case b.ID != "" && len(b.Code) == 6:
		ok = subtle.ConstantTimeCompare([]byte(b.Code), []byte(p.code)) == 1
	}
	mode := map[bool]string{true: "aparelho", false: "nova"}[p.device]
	if !ok {
		p.tries++
		left := signupTries - p.tries
		if left <= 0 {
			g.pending = nil
		}
		g.record(SignupEvent{now, p.name, ip, mode, "codigo-errado"})
		g.mu.Unlock()
		s.lim.fail(ip, now)
		if left <= 0 {
			s.dismissAlert(p.alertID)
			http.Error(w, "código errado demais; pedido cancelado", http.StatusGone)
			return
		}
		http.Error(w, fmt.Sprintf("código incorreto (%d tentativas restantes)", left), http.StatusUnauthorized)
		return
	}
	g.pending = nil
	name, pass, device := p.name, p.pass, p.device
	p.pass = ""
	g.mu.Unlock()
	s.dismissAlert(p.alertID)

	method := "autocadastro"
	if device {
		method = "aparelho"
	} else if err := s.Auth.AddUser(name, pass, auth.User, true); err != nil { // sempre usuario comum, ja entra pelo QR
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	tok, err := s.Auth.SessionBy(name, p.agent, method)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	g.mu.Lock()
	g.record(SignupEvent{now, name, ip, mode, map[bool]string{true: "logado", false: "criada"}[device]})
	g.mu.Unlock()
	s.setCookie(w, tok, int(auth.SessionTTL.Seconds()))
	s.remember(w, r, name)
	writeJSON(w, map[string]any{"name": name})
}

func (s *Server) signupCancel(w http.ResponseWriter, r *http.Request) {
	var b struct{ ID string }
	if !readJSON(w, r, &b) {
		return
	}
	g := &s.signup
	g.mu.Lock()
	p := g.pending
	if p != nil && b.ID != "" && subtle.ConstantTimeCompare([]byte(b.ID), []byte(p.id)) == 1 {
		g.pending = nil
	} else {
		p = nil
	}
	g.mu.Unlock()
	if p != nil {
		s.dismissAlert(p.alertID)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) dismissAlert(id string) {
	if s.Dismiss != nil {
		go s.Dismiss(id)
	}
}

// randID: 18 bytes aleatorios em base64url (24 caracteres).
func randID() string {
	b := make([]byte, 18)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
