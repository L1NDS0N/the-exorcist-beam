package api

import (
	"context"
	"net/http"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/webpush"
)

// Push junta a chave VAPID, as inscricoes e o cliente HTTP de saida.
type Push struct {
	VAPID *webpush.VAPID
	Subs  *webpush.Store
	HTTP  *http.Client
}

// Notify envia para todos os aparelhos inscritos, sem bloquear quem chamou.
func (s *Server) Notify(n webpush.Notification) {
	if s.Push == nil || len(s.Push.Subs.All()) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		webpush.Broadcast(ctx, s.Push.VAPID, s.Push.Subs, s.Push.HTTP, n, s.Auth.IsBlocked)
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
		n := webpush.Broadcast(r.Context(), s.Push.VAPID, s.Push.Subs, s.Push.HTTP, webpush.Notification{
			Title: "👻 The Exorcist Beam", Body: "Notificações funcionando! Toque em Apagar luz para testar a ação.", Tag: "teste",
			Actions: []webpush.Action{{Action: "sleep", Title: "Apagar luz"}},
		}, s.Auth.IsBlocked)
		writeJSON(w, map[string]int{"sent": n})
	})
}
