package api

import (
	"net/http"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/games"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/sounds"
)

func (s *Server) wsRoutes(m *http.ServeMux) {
	if s.Hub == nil {
		s.Hub = hub.New(s.Now)
	}
	s.Hub.Exists = s.Auth.Exists
	s.Hub.OnChat = s.chatNotice
	s.Hub.MediaOK = func(kind, u string) bool { // mesmas fontes das reacoes dos jogos
		if kind == "img" {
			return games.ReactionImageOK(u)
		}
		return sounds.Valid(u)
	}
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
	first := !s.online(u.Name)
	if !s.Hub.Join(p, hub.Online{Name: u.Name, Device: hub.Device(r.UserAgent()), Picture: u.Picture, Display: u.Display}) {
		sock.Close()
		return
	}
	defer s.Hub.Leave(p)
	if first {
		s.connectNotice(u)
	}
	tok := s.token(r)
	alive := func() bool { _, ok := s.Auth.Check(tok); return ok }
	hub.Run(sock, p, s.WSTiming, alive, func(b []byte) { s.Hub.Handle(p, b) })
}
