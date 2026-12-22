package api

// Aprovar novos logins no projetor (issue #37): aviso na tela com Negar em foco. Se ninguem
// responde, o pedido fica pendente e pode ser decidido depois, no app do projetor.
// Entrar pelo QR nao passa por aqui: quem le o QR ja esta vendo a tela.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

const (
	approvalTTL = 24 * time.Hour
	approvalMax = 10
)

// approval e um pedido de entrada. O ID e o segredo de quem pediu: com ele, o navegador
// busca a sessao depois do Autorizar. So o app do projetor lista os IDs.
type approval struct {
	ID     string    `json:"id"`
	User   string    `json:"user"` // conta (senha) ou nome no Google
	Detail string    `json:"detail,omitempty"`
	Device string    `json:"device"`
	IP     string    `json:"ip,omitempty"`
	Method string    `json:"method"`
	Time   time.Time `json:"time"`

	agent   string
	state   string        // gApproval, gOK, gDenied, gBlocked
	decided chan struct{} // fecha na decisao
}

type approvals struct {
	mu sync.Mutex
	m  map[string]*approval
}

var errManyApprovals = errors.New("muitos pedidos esperando aprovação no projetor")

func (x *approvals) pruneLocked(now time.Time) {
	for id, a := range x.m {
		if now.Sub(a.Time) > approvalTTL {
			delete(x.m, id)
		}
	}
}

// add registra o pedido. Pedir de novo do mesmo navegador substitui o pedido anterior.
func (x *approvals) add(a approval, now time.Time) (*approval, error) {
	id := make([]byte, 16)
	rand.Read(id)
	a.ID, a.Time, a.state, a.decided = hex.EncodeToString(id), now, gApproval, make(chan struct{})
	a.Device = hub.Device(a.agent)
	x.mu.Lock()
	defer x.mu.Unlock()
	x.pruneLocked(now)
	for k, o := range x.m {
		if o.User == a.User && o.Detail == a.Detail && o.IP == a.IP && o.agent == a.agent {
			x.forgetLocked(k)
		}
	}
	if len(x.m) >= approvalMax {
		return nil, errManyApprovals
	}
	if x.m == nil {
		x.m = map[string]*approval{}
	}
	x.m[a.ID] = &a
	return &a, nil
}

// decide grava a primeira decisao; as seguintes nao mudam nada.
func (x *approvals) decide(id, state string, now time.Time) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.pruneLocked(now)
	a := x.m[id]
	if a == nil || a.state != gApproval {
		return false
	}
	a.state = state
	close(a.decided)
	return true
}

// take le o estado; um pedido ja decidido sai da lista (a sessao e entregue uma unica vez).
func (x *approvals) take(id string, now time.Time) (approval, bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.pruneLocked(now)
	a := x.m[id]
	if a == nil {
		return approval{}, false
	}
	if a.state != gApproval {
		delete(x.m, id)
	}
	return *a, true
}

// drop esquece os pedidos de uma conta ("" = todos): senha trocada, conta bloqueada, sessoes encerradas.
func (x *approvals) drop(user string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	for id, a := range x.m {
		if user == "" || a.User == user && a.Method == "senha" {
			x.forgetLocked(id)
		}
	}
}

// forgetLocked tira o pedido da lista e solta quem estiver esperando a decisao.
func (x *approvals) forgetLocked(id string) {
	if a := x.m[id]; a.state == gApproval {
		a.state = gDenied
		close(a.decided)
	}
	delete(x.m, id)
}

// pending lista os pedidos sem decisao, do mais novo ao mais antigo.
func (x *approvals) pending(now time.Time) []approval {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.pruneLocked(now)
	out := []approval{}
	for _, a := range x.m {
		if a.state == gApproval {
			out = append(out, *a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	return out
}

// ask mostra o aviso e aplica a resposta: botao 0 nega, 1 autoriza, 2 bloqueia.
// Sem resposta, ou se o aviso nao abriu, o pedido continua pendente (devolve false).
func (s *Server) ask(a *approval, al guard.Alert, pic func(context.Context) []byte) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	al.ID, al.TTL = "login"+a.ID[:12], 60
	var img []byte
	if pic != nil {
		img = pic(ctx)
	}
	res, err := s.Ask(ctx, al, img)
	if err != nil {
		log.Printf("login: o aviso nao abriu no projetor (%v); pedido pendente no app", err)
		return false
	}
	states := []string{gDenied, gOK, gBlocked}
	if res.Button < 0 || res.Button >= len(states) {
		return false
	}
	s.appr.decide(a.ID, states[res.Button], s.Now())
	return true
}

// needsApproval: login por senha espera o Autorizar no projetor.
func (s *Server) needsApproval() bool {
	return s.Ask != nil && s.Config != nil && s.Config.Get().Server.ApproveLogins
}

// loginAsk responde 202 com o ID do pedido e mostra o aviso no projetor. A senha ja foi conferida.
func (s *Server) loginAsk(w http.ResponseWriter, r *http.Request, name string) {
	a, err := s.appr.add(approval{User: name, Method: "senha", IP: clientIP(r), agent: r.UserAgent()}, s.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	go s.ask(a, guard.Alert{Title: "Novo login no painel",
		Message: name + " quer entrar com a senha.\nAparelho: " + a.Device + "  ·  " + a.IP + "\nSem resposta, o pedido fica no app, em Usuários.",
		Buttons: []string{"Negar", "Autorizar"}}, nil)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	writeJSONBody(w, map[string]string{"id": a.ID})
}

// loginStatus: o navegador pergunta ate a decisao; no "ok" recebe o cookie, uma unica vez.
func (s *Server) loginStatus(w http.ResponseWriter, r *http.Request) {
	a, ok := s.appr.take(r.PathValue("id"), s.Now())
	if !ok || a.Method != "senha" {
		http.Error(w, "este pedido expirou; entre de novo", http.StatusNotFound)
		return
	}
	if a.state == gOK {
		tok, err := s.Auth.SessionBy(a.User, a.agent, a.Method)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		s.setCookie(w, tok, int(auth.SessionTTL.Seconds()))
		s.remember(w, r, a.User)
	}
	writeJSON(w, map[string]string{"status": a.state})
}

// adminApprove: Autorizar ou Negar um pedido pendente pelo app do projetor.
func (s *Server) adminApprove(w http.ResponseWriter, r *http.Request) {
	var b struct {
		OK bool `json:"ok"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	state := gDenied
	if b.OK {
		state = gOK
	}
	if !s.appr.decide(r.PathValue("id"), state, s.Now()) {
		http.Error(w, "este pedido já foi respondido ou expirou", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
