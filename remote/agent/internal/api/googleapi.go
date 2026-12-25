package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/gauth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
)

// GoogleAuth e o fluxo de dispositivo (trocavel nos testes).
type GoogleAuth interface {
	Start(ctx context.Context) (gauth.Device, error)
	Poll(ctx context.Context, deviceCode string) (gauth.Identity, error)
}

// Asker mostra um aviso no projetor e espera a resposta (img opcional: foto da pessoa).
type Asker func(ctx context.Context, a guard.Alert, img []byte) (guard.Result, error)

// Estados que o painel ve.
const (
	gPending  = "pending"  // esperando digitar o codigo no Google
	gPair     = "pair"     // Google ok; aparelho novo para a conta: falta o QR/codigo do projetor
	gApproval = "approval" // esperando Autorizar no projetor
	gWaiting  = "waiting"  // ninguem respondeu: pendente no app do projetor
	gOK       = "ok"
	gDenied   = "denied"
	gBlocked  = "blocked"
	gExpired  = "expired"
	gError    = "error"
)

const (
	googleTotal  = 3  // logins em andamento no projetor
	googlePerIP  = 2  // e por IP, para sobrar vaga aos outros
	googlePerMin = 10 // pedidos por IP por minuto
)

type gflow struct {
	mu       sync.Mutex
	ip       string
	status   string
	code     string
	url      string
	expires  time.Time
	name     string
	picture  string
	token    string
	msg      string
	consumed bool
	user     string // conta Google confirmada, esperando o QR (gPair)
	agent    string
	link     string // vincular: usuario ja logado que recebe a conta Google (sem sessao nova)
}

type googleFlows struct {
	mu   sync.Mutex
	m    map[string]*gflow
	byIP hits
}

// active conta os logins em andamento: todos e os deste IP (chamar com mu).
func (g *googleFlows) active(ip string) (n, mine int) {
	for _, f := range g.m {
		f.mu.Lock()
		if f.status == gPending || f.status == gApproval {
			n++
			if f.ip == ip {
				mine++
			}
		}
		f.mu.Unlock()
	}
	return n, mine
}

// reserve guarda a vaga antes de falar com o Google; devolve a mensagem de recusa, se houver.
func (g *googleFlows) reserve(id string, f *gflow, now time.Time) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.m == nil {
		g.m, g.byIP = map[string]*gflow{}, hits{}
	}
	for k, x := range g.m { // limpa antigos
		x.mu.Lock()
		old := now.After(x.expires.Add(time.Minute))
		x.mu.Unlock()
		if old {
			delete(g.m, k)
		}
	}
	g.byIP.prune(now, time.Minute)
	if len(g.byIP[f.ip]) >= googlePerMin || !g.byIP.room(f.ip, now, time.Minute, googlePerMin) {
		return "muitos pedidos; aguarde um minuto"
	}
	g.byIP[f.ip] = append(g.byIP[f.ip], now)
	n, mine := g.active(f.ip)
	if n >= googleTotal || mine >= googlePerIP {
		return "muitos logins em andamento; tente em instantes"
	}
	g.m[id] = f
	return ""
}

func (g *googleFlows) release(id string) {
	g.mu.Lock()
	delete(g.m, id)
	g.mu.Unlock()
}

func (s *Server) googleStart(w http.ResponseWriter, r *http.Request) { s.startGoogle(w, r, "") }

// startGoogle abre um fluxo de dispositivo; link != "" vincula a conta Google a esse usuario.
func (s *Server) startGoogle(w http.ResponseWriter, r *http.Request, link string) {
	b := make([]byte, 16)
	rand.Read(b)
	id := hex.EncodeToString(b)
	f := &gflow{status: gPending, ip: clientIP(r), expires: s.Now().Add(time.Minute), link: link}
	if msg := s.gflows.reserve(id, f, s.Now()); msg != "" {
		http.Error(w, msg, http.StatusTooManyRequests)
		return
	}
	d, err := s.Google.Start(r.Context())
	if err != nil {
		s.gflows.release(id)
		http.Error(w, "não deu para falar com o Google: "+err.Error(), http.StatusBadGateway)
		return
	}
	f.mu.Lock()
	f.code, f.url, f.expires = d.UserCode, d.VerificationURL, s.Now().Add(time.Duration(d.ExpiresIn)*time.Second)
	f.mu.Unlock()
	go s.googleRun(f, d, r.UserAgent(), s.deviceToken(r))
	writeJSON(w, map[string]any{"id": id, "code": d.UserCode, "url": d.VerificationURL, "expiresIn": d.ExpiresIn})
}

func (f *gflow) set(st, msg string) {
	f.mu.Lock()
	f.status, f.msg = st, msg
	f.mu.Unlock()
}

// hold: ninguem respondeu ao aviso; o pedido segue valendo e deixa de contar como login em andamento.
func (f *gflow) hold(until time.Time) {
	f.mu.Lock()
	if f.status == gApproval {
		f.status, f.expires = gWaiting, until
	}
	f.mu.Unlock()
}

// googleRun espera o usuario no Google, depois pede a confirmacao no projetor (contas novas).
func (s *Server) googleRun(f *gflow, d gauth.Device, agent, devTok string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(d.ExpiresIn)*time.Second) // relogio real (s.Now pode ser simulado)
	defer cancel()
	every := time.Duration(d.Interval) * time.Second
	var id gauth.Identity
	for {
		select {
		case <-ctx.Done():
			f.set(gExpired, "O código expirou. Tente de novo.")
			return
		case <-time.After(every):
		}
		var err error
		id, err = s.Google.Poll(ctx, d.DeviceCode)
		if errors.Is(err, gauth.ErrPending) {
			continue
		}
		if errors.Is(err, gauth.ErrSlowDown) {
			every += 5 * time.Second
			continue
		}
		if errors.Is(err, gauth.ErrDenied) {
			f.set(gDenied, "Você recusou no Google.")
			return
		}
		if errors.Is(err, gauth.ErrExpired) {
			f.set(gExpired, "O código expirou. Tente de novo.")
			return
		}
		if err != nil {
			f.set(gError, err.Error())
			return
		}
		break
	}
	if !id.Verified {
		f.set(gError, "Conta Google sem e-mail verificado.")
		return
	}
	f.mu.Lock()
	f.name, f.picture = id.Name, id.Picture
	f.mu.Unlock()
	if s.Auth.GoogleBlocked(id.Sub) {
		f.set(gBlocked, "Esta conta foi bloqueada neste projetor.")
		return
	}
	if f.link != "" { // vincular ao perfil: quem pediu ja esta logado, nao precisa do projetor
		if err := s.Auth.LinkGoogle(f.link, id.Sub, id.Email); err != nil {
			f.set(gError, err.Error())
			return
		}
		_ = s.Auth.SetPicture(f.link, id.Picture)
		f.set(gOK, "Conta Google vinculada.")
		return
	}
	name, known := s.Auth.GoogleUser(id.Sub)
	if !known {
		f.set(gApproval, "")
		a, err := s.appr.add(approval{User: id.Name, Detail: id.Email, Method: "google", agent: agent}, s.Now())
		if err != nil {
			f.set(gError, err.Error())
			return
		}
		go func() {
			if !s.ask(a, guard.Alert{Title: "Entrar com Google?",
				Message: id.Name + "\n" + id.Email + "\nquer acessar este projetor.",
				Buttons: []string{"Cancelar", "Autorizar", "Bloquear"},
			}, func(ctx context.Context) []byte { return s.picture(ctx, id.Picture) }) {
				f.hold(s.Now().Add(approvalTTL))
			}
		}()
		select {
		case <-a.decided:
		case <-time.After(approvalTTL):
		}
		a2, _ := s.appr.take(a.ID, s.Now())
		switch a2.state {
		case gOK:
		case gBlocked:
			_ = s.Auth.BlockGoogle(id.Sub, id.Email)
			f.set(gBlocked, "Acesso bloqueado no projetor.")
			return
		default:
			f.set(gDenied, "Cancelado no projetor.")
			return
		}
		if name, err = s.Auth.AddGoogle(id.Sub, id.Email, id.Name); err != nil {
			f.set(gError, err.Error())
			return
		}
	}
	_ = s.Auth.SetPicture(name, id.Picture)
	if !s.Auth.DeviceHas(devTok, name) { // 2o fator: Google prova quem e, o QR prova que esta na sala
		f.mu.Lock()
		f.user, f.agent, f.status, f.expires = name, agent, gPair, s.Now().Add(5*time.Minute)
		f.mu.Unlock()
		return
	}
	tok, err := s.Auth.SessionFor(name, agent)
	if err != nil {
		f.set(gError, err.Error())
		return
	}
	f.mu.Lock()
	f.token, f.status = tok, gOK
	f.mu.Unlock()
}

// googlePair: depois do Google, o QR ou codigo da tela do projetor fecha o login num aparelho novo.
func (s *Server) googlePair(w http.ResponseWriter, r *http.Request) {
	var b pairBody
	if !readJSON(w, r, &b) {
		return
	}
	ip, now := clientIP(r), s.Now()
	if !s.lim.attempt(ip, now) {
		http.Error(w, "muitas tentativas; aguarde alguns minutos", http.StatusTooManyRequests)
		return
	}
	s.gflows.mu.Lock()
	f := s.gflows.m[r.PathValue("id")]
	s.gflows.mu.Unlock()
	if f == nil {
		http.Error(w, "pedido não encontrado", http.StatusNotFound)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.status != gPair || f.link != "" || now.After(f.expires) {
		http.Error(w, "pedido não encontrado", http.StatusNotFound)
		return
	}
	if !s.Auth.CheckPair(b.Secret, b.Code) {
		log.Printf("auth: Google certo, codigo do projetor errado conta=%q ip=%s", f.user, ip)
		http.Error(w, "código incorreto ou expirado", http.StatusUnauthorized)
		return
	}
	s.lim.ok(ip, now)
	tok, err := s.Auth.SessionBy(f.user, f.agent, "google")
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	f.status, f.consumed = gOK, true
	s.hidePairing()
	s.loggedIn(w, r, tok, "Google + QR")
}

// picture baixa a foto em alta resolucao para a confirmacao no projetor (limite 2 MB).
func (s *Server) picture(ctx context.Context, u string) []byte {
	if u == "" || s.HTTP == nil {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, "GET", gauth.BigPicture(u), nil)
	if err != nil {
		return nil
	}
	r, err := s.HTTP.Do(req)
	if err != nil {
		return nil
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil
	}
	b, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	return b
}

// googleStatus: o painel pergunta (a cada 2 s) ate terminar; no "ok" recebe o cookie uma unica vez.
func (s *Server) googleStatus(w http.ResponseWriter, r *http.Request) {
	s.gflows.mu.Lock()
	f := s.gflows.m[r.PathValue("id")]
	s.gflows.mu.Unlock()
	if f == nil {
		http.Error(w, "pedido não encontrado", http.StatusNotFound)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.link != "" && f.link != userFrom(r).Name {
		http.Error(w, "pedido não encontrado", http.StatusNotFound)
		return
	}
	if f.status == gOK && f.link == "" {
		if f.consumed {
			http.Error(w, "já usado", http.StatusGone)
			return
		}
		f.consumed = true
		s.setCookie(w, f.token, int(auth.SessionTTL.Seconds()))
		if u, ok := s.Auth.Check(f.token); ok {
			s.remember(w, r, u.Name)
		}
	}
	writeJSON(w, map[string]any{"status": f.status, "message": f.msg, "name": f.name, "picture": f.picture})
}
