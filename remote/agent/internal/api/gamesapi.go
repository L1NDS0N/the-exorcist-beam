package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/games"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/sounds"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/tlsx"
	"rsc.io/qr"
)

const (
	guestCookie = "hy300_g"
	guestPrefix = "/api/games/room/" // aberto a convidados: vale quem sabe o codigo da sala
)

func (s *Server) gamesRoutes(m *http.ServeMux) {
	if s.Games == nil {
		path := ""
		if d := s.Config.Dir(); d != "" {
			path = filepath.Join(d, "games.json")
		}
		s.Games = games.New(path, s.Now, games.Catalog)
	}
	s.roomLim.fails = map[string][]time.Time{}
	m.HandleFunc("GET /api/games", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"games": s.Games.Defs(), "rooms": s.Games.List(), "ranking": s.Games.Scores.Top(20)})
	})
	m.HandleFunc("POST /api/games/rooms", func(w http.ResponseWriter, r *http.Request) {
		room, err := s.Games.Create(userFrom(r).Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, map[string]string{"code": room.Code})
	})
	m.HandleFunc("GET "+guestPrefix+"{code}", s.withRoom(s.roomInfo))
	m.HandleFunc("GET "+guestPrefix+"{code}/qr", s.withRoom(s.roomQR))
	m.HandleFunc("POST "+guestPrefix+"{code}/join", s.withRoom(s.roomJoin))
	m.HandleFunc("GET "+guestPrefix+"{code}/ws", s.withRoom(s.roomWS))
	m.HandleFunc("POST "+guestPrefix+"{code}/project", s.withRoom(s.roomProject))
	// sons de meme (#68): logado pela rota normal; convidado so de dentro da sala
	if s.Sounds == nil {
		s.Sounds = sounds.New()
	}
	m.HandleFunc("GET /api/sounds/search", s.soundSearch)
	m.HandleFunc("GET "+guestPrefix+"{code}/sounds", s.withRoom(func(w http.ResponseWriter, r *http.Request, room *games.Room) {
		if s.roomUser(r) == "" && s.roomGuest(r, room) == nil {
			http.Error(w, "entre na sala primeiro", http.StatusUnauthorized)
			return
		}
		s.soundSearch(w, r)
	}))
}

// soundSearch busca sons no MyInstants (cache curto e limite no pacote sounds).
func (s *Server) soundSearch(w http.ResponseWriter, r *http.Request) {
	hits, err := s.Sounds.Search(r.Context(), r.URL.Query().Get("q"))
	if errors.Is(err, sounds.ErrBusy) {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{"sounds": hits})
}

// withRoom acha a sala. Codigos errados contam por IP, para ninguem sair adivinhando.
func (s *Server) withRoom(h func(http.ResponseWriter, *http.Request, *games.Room)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if s.roomLim.blocked(ip, s.Now()) {
			http.Error(w, "muitas tentativas; aguarde alguns minutos", http.StatusTooManyRequests)
			return
		}
		room, err := s.Games.Room(r.PathValue("code"))
		if err != nil {
			s.roomLim.fail(ip, s.Now())
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		h(w, r, room)
	}
}

// roomUser devolve o usuario logado, se houver (estas rotas nao passam pela exigencia do guard).
func (s *Server) roomUser(r *http.Request) string {
	u, _ := s.Auth.Check(s.token(r))
	return u.Name
}

func (s *Server) roomGuest(r *http.Request, room *games.Room) *games.Player {
	if c, _ := r.Cookie(guestCookie); c != nil {
		return room.Guest(c.Value)
	}
	return nil
}

// roomInfo diz se este navegador ja pode entrar (usuario ou convidado conhecido).
func (s *Server) roomInfo(w http.ResponseWriter, r *http.Request, room *games.Room) {
	writeJSON(w, map[string]any{"code": room.Code, "known": s.roomUser(r) != "" || s.roomGuest(r, room) != nil})
}

func (s *Server) roomJoin(w http.ResponseWriter, r *http.Request, room *games.Room) {
	var b struct{ Nick string }
	if !readJSON(w, r, &b) {
		return
	}
	tok, err := room.JoinGuest(b.Nick)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: guestCookie, Value: tok, Path: guestPrefix, MaxAge: 12 * 3600, HttpOnly: true, Secure: s.TLS, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}

// maxHostMsg: ao comecar a partida, o navegador do anfitriao manda o monte sorteado (ate maxWebCards
// cartas, ~40 KB no repertorio atual). Com o limite comum de 4 KB o WebSocket caia e o jogo nao abria.
// Convidado, que entra sem conta, continua no limite comum.
const maxHostMsg = 256 << 10

// roomWS liga o celular (jogador) ou, com ?tv=1, o telao.
func (s *Server) roomWS(w http.ResponseWriter, r *http.Request, room *games.Room) {
	var p *games.Player
	if r.URL.Query().Get("tv") != "1" {
		if u := s.roomUser(r); u != "" {
			var err error
			if p, err = room.JoinUser(u); err != nil {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			room.SetPicture(p, s.Auth.Picture(u))
		} else if p = s.roomGuest(r, room); p == nil {
			http.Error(w, "entre na sala primeiro", http.StatusUnauthorized)
			return
		}
	}
	sock, err := hub.Upgrade(w, r)
	if err != nil {
		return
	}
	if p != nil && !p.Guest {
		sock.Max = maxHostMsg
	}
	c := hub.NewPeer()
	if !room.Attach(p, c) {
		sock.Close()
		return
	}
	defer room.Detach(p, c)
	hub.Run(sock, c, s.WSTiming, func() bool { return room.Alive(p) }, func(b []byte) {
		if p == nil {
			return // o telao so assiste
		}
		s.panelSeen.Store(s.Now().UnixMilli()) // jogar conta como uso: a luz nao apaga no meio da partida
		room.Handle(p, c, b)
	})
}

// roomQR devolve o link da sala e o QR em linhas de 0 e 1 (o navegador desenha).
func (s *Server) roomQR(w http.ResponseWriter, r *http.Request, room *games.Room) {
	scheme := "http://"
	if s.TLS {
		scheme = "https://"
	}
	link := scheme + reachable(r.Host, tlsx.LocalIPs()) + "/sala/" + room.Code
	code, err := qr.Encode(link, qr.M)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rows := make([]string, code.Size)
	for y := range rows {
		var b strings.Builder
		for x := range code.Size {
			if code.Black(x, y) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
		rows[y] = b.String()
	}
	writeJSON(w, map[string]any{"link": link, "rows": rows})
}

// reachable troca o endereco local (telao aberto no proprio projetor) pelo IP da rede,
// que e o que os celulares alcancam.
func reachable(host string, ips []net.IP) string {
	h, port, err := net.SplitHostPort(host)
	if err != nil {
		h, port = host, ""
	}
	if ip := net.ParseIP(h); (h == "localhost" || ip != nil && ip.IsLoopback()) && len(ips) > 0 {
		h = ips[0].String()
	} else {
		return host
	}
	if port == "" {
		return h
	}
	return net.JoinHostPort(h, port)
}

// roomProject abre o telao desta sala na tela do projetor (o mesmo "am start VIEW"
// do Espelho/cast). So o anfitriao logado; o telao nunca recebe segredos do jogo.
func (s *Server) roomProject(w http.ResponseWriter, r *http.Request, room *games.Room) {
	u, ok := s.Auth.Check(s.token(r))
	if !ok || u.Name != room.Owner() {
		http.Error(w, "só o anfitrião pode projetar a sala", http.StatusForbidden)
		return
	}
	if s.readOnlyBlocks(r, u) { // as rotas da sala nao passam pelo guard
		http.Error(w, readOnlyMsg, http.StatusForbidden)
		return
	}
	if s.guestBlocks(r, u) {
		http.Error(w, guestMsg, http.StatusForbidden)
		return
	}
	if s.Runner == nil {
		http.Error(w, "projetor indisponível", http.StatusServiceUnavailable)
		return
	}
	a, _ := s.access(tlsx.LocalIPs())
	link := a.Link + "/tv?sala=" + room.Code
	if err := s.openTelao(r.Context(), a, room.Code); err != nil {
		log.Printf("telao: %v", err)
		http.Error(w, "não deu para abrir o telão no projetor: "+err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]string{"link": link})
}

// openTelao abre o telao no WebView proprio do APK (TelaoActivity), pelo IP local (o certificado
// autoassinado e conferido pela impressao digital). APK antigo sem a activity: cai no VIEW (navegador).
// O "am start" sai com 0 mesmo quando nada abre, entao a saida tambem e conferida.
func (s *Server) openTelao(ctx context.Context, a Access, code string) error {
	local := a.Link
	if a.Alt != "" {
		local = a.Alt
	}
	out, err := s.Runner.Run(ctx, "am", "start", "-n", "io.hy300.painel/.TelaoActivity",
		"--es", "url", local+"/tv?sala="+code, "--es", "pin", s.CertPin)
	if err == nil && !amFailed(out) {
		return nil
	}
	log.Printf("telao: TelaoActivity nao abriu (APK antigo?), tentando o navegador: %v %s", err, strings.TrimSpace(string(out)))
	out, err = s.Runner.Run(ctx, "am", "start", "-a", "android.intent.action.VIEW", "-d", a.Link+"/tv?sala="+code)
	if err != nil {
		return err
	}
	if amFailed(out) {
		return fmt.Errorf("nenhum app abriu o link (atualize o app do projetor)")
	}
	return nil
}

// amFailed: o "am start" imprime "Error:" (activity inexistente, intent sem destino) e sai com 0.
func amFailed(out []byte) bool { return strings.Contains(string(out), "Error") }
