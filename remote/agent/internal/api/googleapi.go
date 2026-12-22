package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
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
	gApproval = "approval" // esperando Autorizar no projetor
	gWaiting  = "waiting"  // ninguem respondeu: pendente no app do projetor
	gOK       = "ok"
	gDenied   = "denied"
	gBlocked  = "blocked"
	gExpired  = "expired"
	gError    = "error"
)

type gflow struct {
	mu       sync.Mutex
	status   string
	code     string
	url      string
	expires  time.Time
	name     string
	picture  string
	token    string
	msg      string
	consumed bool
	link     string // vincular: usuario ja logado que recebe a conta Google (sem sessao nova)
}

type googleFlows struct {
	mu sync.Mutex
	m  map[string]*gflow
}

func (g *googleFlows) active() int {
	n := 0
	for _, f := range g.m {
		f.mu.Lock()
		if f.status == gPending || f.status == gApproval {
			n++
		}
		f.mu.Unlock()
	}
	return n
}

func (s *Server) googleStart(w http.ResponseWriter, r *http.Request) { s.startGoogle(w, r, "") }

// startGoogle abre um fluxo de dispositivo; link != "" vincula a conta Google a esse usuario.
func (s *Server) startGoogle(w http.ResponseWriter, r *http.Request, link string) {
	s.gflows.mu.Lock()
	if s.gflows.m == nil {
		s.gflows.m = map[string]*gflow{}
	}
	for id, f := range s.gflows.m { // limpa antigos
		if s.Now().After(f.expires.Add(time.Minute)) {
			delete(s.gflows.m, id)
		}
	}
	busy := s.gflows.active() >= 3
	s.gflows.mu.Unlock()
	if busy {
		http.Error(w, "muitos logins em andamento; tente em instantes", http.StatusTooManyRequests)
		return
	}
	d, err := s.Google.Start(r.Context())
	if err != nil {
		http.Error(w, "não deu para falar com o Google: "+err.Error(), http.StatusBadGateway)
		return
	}
	b := make([]byte, 16)
	rand.Read(b)
	id := hex.EncodeToString(b)
	f := &gflow{status: gPending, code: d.UserCode, url: d.VerificationURL, expires: s.Now().Add(time.Duration(d.ExpiresIn) * time.Second), link: link}
	s.gflows.mu.Lock()
	s.gflows.m[id] = f
	s.gflows.mu.Unlock()
	go s.googleRun(f, d, r.UserAgent())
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
func (s *Server) googleRun(f *gflow, d gauth.Device, agent string) {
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
	tok, err := s.Auth.SessionFor(name, agent)
	if err != nil {
		f.set(gError, err.Error())
		return
	}
	f.mu.Lock()
	f.token, f.status = tok, gOK
	f.mu.Unlock()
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
	if err != nil || r.StatusCode != 200 {
		return nil
	}
	defer r.Body.Close()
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
