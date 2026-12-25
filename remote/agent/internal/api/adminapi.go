package api

// Painel de administracao do app do projetor (issue #37). So no servidor local (127.0.0.1:8301)
// e, no aparelho, so para o APK: o agente confere o dono da conexao em /proc/net/tcp.

import (
	"bufio"
	"encoding/hex"
	"errors"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
	"rsc.io/qr"
)

// AdminStatus e o resumo do servidor para a aba Servidor.
type AdminStatus struct {
	Version   string  `json:"version"`
	UptimeSec float64 `json:"uptimeSec"`
	Port      string  `json:"port"`
	HTTPS     bool    `json:"https"`
	Pin       string  `json:"pin,omitempty"` // SHA-256 do certificado: o app do celular mostra o mesmo codigo
	Root      string  `json:"root"`
	Users     int     `json:"users"`
	Online    int     `json:"online"`
	Sessions  int     `json:"sessions"`

	WantPort      int  `json:"wantPort"` // porta salva no app; 0 = a padrao
	ReadOnly      bool `json:"readOnly"`
	ApproveLogins bool `json:"approveLogins"`

	DuckDNS    string          `json:"duckdns"` // dominio salvo (vazio = nao configurado)
	DuckDNSOff bool            `json:"duckdnsOff"`
	Guest      bool            `json:"guest"`
	Notify     settings.Notify `json:"notify"`
	Update     *UpdateInfo     `json:"update,omitempty"` // achada pela verificacao automatica
	AutoUpdate bool            `json:"autoUpdate"`       // instala sozinho quando o projetor esta parado
}

func (s *Server) adminRoutes(m *http.ServeMux) {
	h := func(pat string, f http.HandlerFunc) { m.Handle(pat, s.adminOnly(f)) }
	h("GET /admin/status", s.adminStatus)
	h("GET /admin/online", s.adminOnline)
	h("GET /admin/users", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Auth.AdminUsers()) })
	h("POST /admin/users/{name}/block", s.adminBlock)
	h("POST /admin/users/{name}/disconnect", s.adminDisconnect)
	h("GET /admin/sessions", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Auth.Sessions()) })
	h("DELETE /admin/sessions/{id}", s.adminRevoke)
	h("POST /admin/sessions/revoke-all", func(w http.ResponseWriter, _ *http.Request) {
		s.appr.drop("")
		writeJSON(w, map[string]int{"revoked": s.Auth.RevokeAll()})
	})
	h("GET /admin/history", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Auth.History()) })
	h("POST /admin/root/password", s.adminRootPassword)
	h("POST /admin/root/regenerate", s.adminRootRegenerate)
	h("POST /admin/server/stop", s.adminStop)
	h("POST /admin/server", s.adminServer)
	h("GET /admin/logins", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.appr.pending(s.Now())) })
	h("POST /admin/logins/{id}", s.adminApprove)
	h("GET /admin/logs", s.adminLogs)
	h("GET /admin/update", s.adminUpdateCheck)
	h("POST /admin/update", s.adminUpdateInstall)
	h("POST /admin/update/apk", s.adminUpdateAPK)
	h("GET /admin/diag", s.adminDiag)
}

// adminOnly barra quem nao e o APK (LocalPeer nil = sem conferencia, modo simulado e testes).
func (s *Server) adminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.LocalPeer != nil && !s.LocalPeer(r) {
			http.Error(w, "só o app do projetor", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) port() string {
	if _, p, err := net.SplitHostPort(s.Addr); err == nil && p != "" {
		return p
	}
	return "8300"
}

func (s *Server) adminStatus(w http.ResponseWriter, _ *http.Request) {
	cfg := s.serverCfg()
	st := AdminStatus{WantPort: cfg.Port, ReadOnly: cfg.ReadOnly, ApproveLogins: cfg.ApproveLogins,
		Version: s.Version, Port: s.port(), HTTPS: s.TLS, Pin: s.CertPin, Root: s.Auth.Root(),
		Users: len(s.Auth.Users()), Sessions: len(s.Auth.Sessions())}
	st.DuckDNSOff, st.Guest, st.Notify, st.Update = cfg.DuckDNSOff, cfg.Guest, cfg.Notify, s.updateAvail()
	st.AutoUpdate = cfg.AutoUpdate
	if s.Config != nil && s.Config.Get().DuckDNS.HasToken {
		st.DuckDNS = s.Config.Get().DuckDNS.Domain
	}
	if !s.Started.IsZero() {
		st.UptimeSec = s.Now().Sub(s.Started).Seconds()
	}
	if s.Hub != nil {
		st.Online = len(s.Hub.List())
	}
	writeJSON(w, st)
}

func (s *Server) adminOnline(w http.ResponseWriter, _ *http.Request) {
	out := []hub.Online{}
	if s.Hub != nil {
		out = append(out, s.Hub.List()...)
	}
	writeJSON(w, out)
}

func authErr(w http.ResponseWriter, err error) {
	code := http.StatusBadRequest
	if errors.Is(err, auth.ErrNotFound) {
		code = http.StatusNotFound
	}
	http.Error(w, err.Error(), code)
}

func (s *Server) adminBlock(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Blocked bool `json:"blocked"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	if b.Blocked && r.PathValue("name") == userFrom(r).Name {
		http.Error(w, "você não pode bloquear a sua própria conta", http.StatusBadRequest)
		return
	}
	if err := s.Auth.SetBlocked(r.PathValue("name"), b.Blocked); err != nil {
		authErr(w, err)
		return
	}
	if b.Blocked {
		s.appr.drop(r.PathValue("name"))
	}
	w.WriteHeader(http.StatusNoContent)
}

// adminDisconnect encerra as sessoes do usuario; o WebSocket cai no proximo sinal de vida.
func (s *Server) adminDisconnect(w http.ResponseWriter, r *http.Request) {
	n, err := s.Auth.RevokeUser(r.PathValue("name"))
	if err != nil {
		authErr(w, err)
		return
	}
	writeJSON(w, map[string]int{"revoked": n})
}

func (s *Server) adminRevoke(w http.ResponseWriter, r *http.Request) {
	if err := s.Auth.RevokeSession(r.PathValue("id")); err != nil {
		authErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) adminRootPassword(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Password string `json:"password"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	name, err := s.Auth.SetRootPassword(b.Password)
	if err != nil {
		authErr(w, err)
		return
	}
	s.appr.drop(name)
	writeJSON(w, map[string]string{"name": name})
}

// adminRootRegenerate: senha aleatoria nova, mostrada uma unica vez na tela (com QR do texto).
func (s *Server) adminRootRegenerate(w http.ResponseWriter, _ *http.Request) {
	name, pass, err := s.Auth.RegenerateRoot()
	if err != nil {
		authErr(w, err)
		return
	}
	s.appr.drop(name)
	rows, _ := qrRows("usuário: " + name + "\nsenha: " + pass)
	writeJSON(w, map[string]string{"name": name, "password": pass, "qr": rows})
}

// adminStop desliga o agente (nunca o aparelho). O APK liga de novo pelo adbd local.
func (s *Server) adminStop(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusAccepted)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	go func() { time.Sleep(300 * time.Millisecond); s.exit() }()
}

func (s *Server) exit() {
	if s.Exit != nil {
		s.Exit()
		return
	}
	os.Exit(0)
}

// qrRows codifica o texto como linhas da matriz ("0101,1100,...").
func qrRows(text string) (string, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for y := 0; y < code.Size; y++ {
		if y > 0 {
			b.WriteByte(',')
		}
		for x := 0; x < code.Size; x++ {
			if code.Black(x, y) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String(), nil
}

// PeerUID acha o uid do dono da conexao aberta de client para a porta local do servidor, lendo o
// formato de /proc/net/tcp e tcp6. Confere o endereco inteiro e so conexao estabelecida: o kernel
// mostra uid 0 nas que estao fechando (TIME_WAIT), e outro app poderia repetir a porta a partir de
// 127.0.0.2 para se passar pelo root.
func PeerUID(table string, client netip.AddrPort, serverPort int) (int, bool) {
	client = netip.AddrPortFrom(client.Addr().Unmap(), client.Port())
	sc := bufio.NewScanner(strings.NewReader(table))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 8 || f[3] != "01" {
			continue
		}
		l, ok1 := procAddr(f[1])
		r, ok2 := procAddr(f[2])
		if ok1 && ok2 && l == client && int(r.Port()) == serverPort {
			uid, err := strconv.Atoi(f[7])
			return uid, err == nil
		}
	}
	return 0, false
}

// procAddr le "0100007F:B4C2": palavras de 32 bits na ordem da CPU (little-endian) e a porta em hexa.
func procAddr(s string) (netip.AddrPort, bool) {
	h, p, _ := strings.Cut(s, ":")
	b, err := hex.DecodeString(h)
	port, err2 := strconv.ParseUint(p, 16, 16)
	if err != nil || err2 != nil || len(b)%4 != 0 {
		return netip.AddrPort{}, false
	}
	for i := 0; i < len(b); i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	a, ok := netip.AddrFromSlice(b)
	return netip.AddrPortFrom(a.Unmap(), uint16(port)), ok
}
