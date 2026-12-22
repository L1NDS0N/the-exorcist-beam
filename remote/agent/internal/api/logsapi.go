package api

import (
	"context"
	"net/http"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/logcat"
)

// maxLogViewers: cada tela de logs aberta roda um logcat no projetor.
const maxLogViewers = 3

// logs: logcat ao vivo por WebSocket. Fica em /api/admin/ porque o log mostra o que os apps
// fazem (o guard exige admin). ?level=V|D|I|W|E|F e, para retomar, ?since=<hora da ultima linha>.
func (s *Server) logs(w http.ResponseWriter, r *http.Request) {
	args, err := logcat.Args(r.URL.Query().Get("level"), r.URL.Query().Get("since"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.logViewers.Add(1) > maxLogViewers {
		s.logViewers.Add(-1)
		http.Error(w, "logs abertos em telas demais; feche uma delas", http.StatusTooManyRequests)
		return
	}
	defer s.logViewers.Add(-1)
	sock, err := hub.Upgrade(w, r)
	if err != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out, err := s.Logcat(ctx, args...)
	if err != nil {
		sock.Close()
		return
	}
	defer out.Close()
	p := hub.NewPeer()
	go func() {
		defer p.Close() // logcat acabou: o painel reconecta de onde parou
		logcat.Stream(ctx, out, s.Proc, func(l []logcat.Line) { p.SendJSON(l) })
	}()
	c, _ := r.Cookie(cookieName)
	alive := func() bool { u, ok := s.Auth.Check(c.Value); return ok && u.Role == userFrom(r).Role }
	hub.Run(sock, p, s.WSTiming, alive, func([]byte) {})
}
