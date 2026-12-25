package api

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/webpush"
)

// Push junta a chave VAPID, as inscricoes e o cliente HTTP de saida.
type Push struct {
	VAPID *webpush.VAPID
	Subs  *webpush.Store
	HTTP  *http.Client

	once   sync.Once
	out    *http.Client // clone de HTTP que confere o destino na conexao
	mu     sync.Mutex
	tested map[string]time.Time // ultimo teste de cada conta
}

// pushTestEvery: intervalo minimo entre testes da mesma conta.
const pushTestEvery = 10 * time.Second

// client devolve o cliente das notificacoes, com a mesma conferencia de porta e IP do repasse de IA.
func (p *Push) client() *http.Client {
	p.once.Do(func() {
		if p.out != nil { // trocado nos testes
			return
		}
		c := http.Client{Timeout: 20 * time.Second}
		if p.HTTP != nil {
			c = *p.HTTP
		}
		c.Transport = &http.Transport{DialContext: relayDialer(relayIPAllowed), ForceAttemptHTTP2: true,
			TLSHandshakeTimeout: 10 * time.Second, IdleConnTimeout: 30 * time.Second}
		p.out = &c
	})
	return p.out
}

// allowTest reserva o teste da conta; as entradas vencidas saem junto.
func (p *Push) allowTest(user string, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for u, t := range p.tested {
		if now.Sub(t) >= pushTestEvery {
			delete(p.tested, u)
		}
	}
	if _, wait := p.tested[user]; wait {
		return false
	}
	if p.tested == nil {
		p.tested = map[string]time.Time{}
	}
	p.tested[user] = now
	return true
}

// Notify envia para todos os aparelhos inscritos, sem bloquear quem chamou.
func (s *Server) Notify(n webpush.Notification) {
	if s.Push == nil || len(s.Push.Subs.All()) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		webpush.Broadcast(ctx, s.Push.VAPID, s.Push.Subs, s.Push.client(), n, s.Auth.IsBlocked)
	}()
}

func (s *Server) pushRoutes(m *http.ServeMux) {
	if s.Push == nil {
		return
	}
	m.HandleFunc("GET /api/push/key", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"key": s.Push.VAPID.Public()})
	})
	m.HandleFunc("POST /api/push/subscribe", func(w http.ResponseWriter, r *http.Request) {
		var sub webpush.Subscription
		if !readJSON(w, r, &sub) {
			return
		}
		if !sub.Valid() {
			http.Error(w, "inscrição inválida", http.StatusBadRequest)
			return
		}
		sub.User = userFrom(r).Name
		s.Push.Subs.Add(sub)
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("POST /api/push/unsubscribe", func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Endpoint string }
		if !readJSON(w, r, &b) {
			return
		}
		s.Push.Subs.Remove(b.Endpoint)
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("POST /api/push/test", func(w http.ResponseWriter, r *http.Request) {
		me := userFrom(r).Name
		if !s.Push.allowTest(me, s.Now()) {
			http.Error(w, "aguarde alguns segundos para testar de novo", http.StatusTooManyRequests)
			return
		}
		n := webpush.Broadcast(r.Context(), s.Push.VAPID, s.Push.Subs, s.Push.client(), webpush.Notification{
			Title: "👻 The Exorcist Beam", Body: "Notificações funcionando! Toque em Apagar luz para testar a ação.", Tag: "teste",
			Actions: []webpush.Action{{Action: "sleep", Title: "Apagar luz"}},
		}, func(user string) bool { return user != me || s.Auth.IsBlocked(user) })
		writeJSON(w, map[string]int{"sent": n})
	})
}
