package api

// Aba Servidor e Logs do app do projetor (issue #37, parte 2): porta, HTTPS, modo so-leitura,
// aprovacao de logins, logs do agente e atualizacao pela release do GitHub.

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/update"
)

func (s *Server) serverCfg() settings.Server {
	if s.Config == nil {
		return settings.Server{}
	}
	return s.Config.Get().Server
}

// adminServer muda so os campos enviados. Porta e HTTPS valem depois de reiniciar o agente.
func (s *Server) adminServer(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Port          *int  `json:"port"`
		HTTPS         *bool `json:"https"`
		ReadOnly      *bool `json:"readOnly"`
		ApproveLogins *bool `json:"approveLogins"`
		DuckDNS       *bool `json:"duckdns"`
		Guest         *bool `json:"guest"`
		AutoUpdate    *bool `json:"autoUpdate"`
		Notify        *struct {
			Connect *bool   `json:"connect"`
			Chat    *string `json:"chat"`
			Updates *bool   `json:"updates"`
		} `json:"notify"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	if b.Port != nil && strconv.Itoa(*b.Port) != s.port() {
		if err := s.portFree(*b.Port); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	err := s.Config.Update(func(v *settings.Values) {
		if b.Port != nil {
			v.Server.Port = *b.Port
		}
		if b.HTTPS != nil {
			v.Server.HTTPS = map[bool]string{true: "on", false: "off"}[*b.HTTPS]
		}
		if b.ReadOnly != nil {
			v.Server.ReadOnly = *b.ReadOnly
		}
		if b.DuckDNS != nil {
			v.Server.DuckDNSOff = !*b.DuckDNS
		}
		if b.Guest != nil {
			v.Server.Guest = *b.Guest
		}
		if b.AutoUpdate != nil {
			v.Server.AutoUpdate = *b.AutoUpdate
		}
		if n := b.Notify; n != nil {
			if n.Connect != nil {
				v.Server.Notify.Connect = *n.Connect
			}
			if n.Chat != nil {
				v.Server.Notify.Chat = *n.Chat
			}
			if n.Updates != nil {
				v.Server.Notify.Updates = *n.Updates
			}
		}
		if b.ApproveLogins != nil {
			v.Server.ApproveLogins = *b.ApproveLogins
		}
	})
	if err != nil {
		http.Error(w, "não deu para salvar: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if b.DuckDNS != nil && *b.DuckDNS && s.Cert != nil {
		d := s.Config.Get().DuckDNS
		s.Cert.Kick(d.Domain, d.Token, false)
	}
	w.WriteHeader(http.StatusNoContent)
}

// portFree abre e fecha a porta para descobrir agora, e nao no proximo boot, se ela serve.
func (s *Server) portFree(p int) error {
	if p < 1 || p > 65535 {
		return fmt.Errorf("a porta vai de 1 a 65535")
	}
	host, _, _ := net.SplitHostPort(s.Addr)
	ln, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(p)))
	if err != nil {
		return fmt.Errorf("a porta %d já está em uso ou não é permitida", p)
	}
	return ln.Close()
}

func (s *Server) adminLogs(w http.ResponseWriter, _ *http.Request) {
	lines := []string{}
	if s.Logs != nil {
		lines = s.Logs.Lines()
	}
	writeJSON(w, lines)
}

// Updater busca e instala a release (trocavel no modo simulado e nos testes).
type Updater interface {
	Latest(context.Context) (update.Release, error)
	Install(context.Context, update.Release) error
}

func (s *Server) latest(ctx context.Context) (rel update.Release, newer bool, err error) {
	if s.Update == nil {
		return rel, false, fmt.Errorf("atualização indisponível")
	}
	if rel, err = s.Update.Latest(ctx); err != nil {
		return rel, false, fmt.Errorf("não deu para consultar o GitHub: %w", err)
	}
	newer, err = update.Newer(rel.Tag, s.Version)
	return rel, newer, err
}

func (s *Server) adminUpdateCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	rel, newer, err := s.latest(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{"current": s.Version, "latest": rel.Tag, "newer": newer, "notes": rel.Notes})
}

// adminUpdateInstall baixa e troca o binario; quem chama reinicia o agente em seguida.
func (s *Server) adminUpdateInstall(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	rel, newer, err := s.latest(ctx)
	if err == nil && !newer {
		http.Error(w, "o agente já está na última versão", http.StatusConflict)
		return
	}
	if err == nil {
		log.Printf("atualizacao: baixando %s", rel.Tag)
		err = s.Update.Install(ctx, rel)
	}
	if err != nil {
		log.Printf("atualizacao: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	log.Printf("atualizacao: %s instalada; reiniciar para usar", rel.Tag)
	writeJSON(w, map[string]string{"version": rel.Tag})
}

const readOnlyMsg = "Modo só-leitura: só o root muda o projetor pelo painel"

// readOnlyBlocks nega por padrao: rota nova que grava algo ja nasce bloqueada para quem nao e o root.
// Passam a propria conta, as notificacoes, o chat e criar sala de jogo, que nao mexem no aparelho.
func (s *Server) readOnlyBlocks(r *http.Request, u auth.UserInfo) bool {
	if !s.serverCfg().ReadOnly || u.Name == s.Auth.Root() {
		return false
	}
	p := r.URL.Path
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return r.Header.Get("Upgrade") != "" && p != "/api/ws" // ex.: compartilhar a tela
	}
	return !strings.HasPrefix(p, "/api/me/") && !strings.HasPrefix(p, "/api/push/") && p != "/api/games/rooms"
}
