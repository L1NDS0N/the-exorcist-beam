package api

import (
	"net/http"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

func (s *Server) wsRoutes(m *http.ServeMux) {
	if s.Hub == nil {
		s.Hub = hub.New(s.Now)
	}
	s.Hub.Exists = s.Auth.Exists
	m.HandleFunc("GET /api/ws", s.ws)
}

// ws: presenca e chat. O guard ja exigiu a sessao; ela e conferida de novo a cada ping,
// entao sair da conta (ou ser removido) derruba a conexao.
func (s *Server) ws(w http.ResponseWriter, r *http.Request) {
	sock, err := hub.Upgrade(w, r)
	if err != nil {
		return
	}
	u, p := userFrom(r), hub.NewPeer()
	if !s.Hub.Join(p, hub.Online{Name: u.Name, Device: hub.Device(r.UserAgent()), Picture: u.Picture, Display: u.Display}) {
		sock.Close()
		return
	}
	defer s.Hub.Leave(p)
	c, _ := r.Cookie(cookieName)
	alive := func() bool { _, ok := s.Auth.Check(c.Value); return ok }
	hub.Run(sock, p, s.WSTiming, alive, func(b []byte) { s.Hub.Handle(p, b) })
}
