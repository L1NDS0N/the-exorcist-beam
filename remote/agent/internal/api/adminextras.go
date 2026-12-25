package api

// App do projetor, parte 3 (issue #37): modo convidado, avisos na tela (alguem conectou, chat,
// atualizacao), verificacao automatica de atualizacao, atualizacao do APK e diagnostico de rede.

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/tlsx"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/update"
)

const guestMsg = "Modo convidado: só o controle remoto e a mídia estão liberados"

// guestLimited: o modo convidado esta ligado e vale para esta pessoa. O painel esconde o que nao pode.
func (s *Server) guestLimited(u auth.UserInfo) bool {
	return s.serverCfg().Guest && u.Role != auth.Admin
}

// guestBlocks: no modo convidado quem nao e admin so usa o controle, a voz, abrir apps e a midia.
// Nega por padrao, como o modo so-leitura.
func (s *Server) guestBlocks(r *http.Request, u auth.UserInfo) bool {
	if !s.guestLimited(u) {
		return false
	}
	p := r.URL.Path
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return r.Header.Get("Upgrade") != "" && p != "/api/ws"
	}
	for _, ok := range []string{"/api/input/", "/api/cast/", "/api/me/", "/api/push/"} {
		if strings.HasPrefix(p, ok) {
			return false
		}
	}
	if p == "/api/voice" || (strings.HasPrefix(p, "/api/apps/") && strings.HasSuffix(p, "/open")) {
		return false
	}
	return true
}

// notice mostra um aviso rapido na tela, sem tirar o app da frente (Toast nil = desligado).
func (s *Server) notice(title, msg string) {
	if s.Toast != nil {
		go s.Toast(title, msg)
	}
}

func (s *Server) online(name string) bool {
	if s.Hub == nil {
		return false
	}
	for _, o := range s.Hub.List() {
		if o.Name == name {
			return true
		}
	}
	return false
}

func displayName(u auth.UserInfo) string {
	if u.Display != "" {
		return u.Display
	}
	return u.Name
}

// connectNotice: so a primeira aba de cada pessoa avisa.
func (s *Server) connectNotice(u auth.UserInfo) {
	if s.serverCfg().Notify.Connect {
		s.notice("Alguém conectou", displayName(u)+" abriu o painel")
	}
}

// chatNotice segue a privacidade escolhida. Mensagem privada nunca aparece na tela.
func (s *Server) chatNotice(from, to, text string) {
	mode := s.serverCfg().Notify.Chat
	if to != "" || mode == "off" || mode == "" {
		return
	}
	if mode == "full" {
		s.notice("Chat: "+from, text)
		return
	}
	s.notice("Chat", from+" mandou mensagem")
}

// UpdateInfo e a versao nova achada pela verificacao automatica.
type UpdateInfo struct {
	Tag   string `json:"tag"`
	Notes string `json:"notes"`
}

func (s *Server) updateAvail() *UpdateInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.avail
}

// WatchUpdates consulta a release estavel ao ligar (depois de 2 min, com a rede de pe) e 1 vez por dia.
// Com a atualizacao automatica ligada, instala quando o projetor ficar parado (autoupdate.go); desligada,
// so avisa, e a instalacao espera o OK no app do projetor, com as notas na tela.
func (s *Server) WatchUpdates(ctx context.Context) {
	if s.Auto != nil {
		s.autoFinish(ctx)
	}
	wait := 2 * time.Minute
	notified := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = 24 * time.Hour
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		rel, newer, err := s.latest(c)
		cancel()
		if err != nil {
			log.Printf("atualizacao automatica: %v", err)
			wait = time.Hour // sem rede no boot: tenta de novo mais cedo
			continue
		}
		s.mu.Lock()
		s.avail = nil
		if newer {
			s.avail = &UpdateInfo{Tag: rel.Tag, Notes: rel.Notes}
		}
		s.mu.Unlock()
		if newer && s.autoOn() {
			c, cancel := context.WithTimeout(ctx, wait) // sem parada em 1 dia: consulta a release de novo
			if err := s.autoInstall(c, rel); err != nil {
				log.Printf("atualizacao automatica: %v", err)
				wait = time.Hour
			} else if c.Err() != nil {
				wait = time.Second
			}
			cancel()
			continue
		}
		if newer && rel.Tag != notified && s.serverCfg().Notify.Updates {
			notified = rel.Tag
			s.notice("Atualização disponível", "Versão "+rel.Tag+". Abra The Exorcist Beam, aba Servidor, para ver as notas e instalar.")
		}
	}
}

// apkFetcher e o Updater de verdade (o falso dos testes nao baixa APK).
type apkFetcher interface {
	FetchAPK(ctx context.Context, rel update.Release, dst string) (string, error)
}

// adminUpdateAPK baixa o APK da release, confere o hash e instala se for diferente do instalado.
// A instalacao fecha o app, por isso responde antes e reabre o app depois.
func (s *Server) adminUpdateAPK(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.Update.(apkFetcher); !ok || s.Runner == nil {
		http.Error(w, "atualização do app indisponível", http.StatusNotImplemented)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	rel, err := s.Update.Latest(ctx)
	if err != nil {
		http.Error(w, "não deu para consultar o GitHub: "+err.Error(), http.StatusBadGateway)
		return
	}
	dst, err := s.fetchAPK(ctx, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{"same": dst == "", "version": rel.Tag})
	if dst == "" {
		return
	}
	go func() {
		time.Sleep(time.Second)
		defer os.Remove(dst)
		if err := s.installAPK(dst); err != nil {
			log.Printf("atualizacao do app falhou: %v", err)
			s.notice("Atualização do app", "Não deu para instalar o app novo. O atual continua.")
			return
		}
		log.Printf("atualizacao: app da %s instalado", rel.Tag)
		c, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = s.Runner.Run(c, "am", "start", "-n", "io.hy300.painel/.MainActivity")
		if s.serverCfg().Notify.Updates {
			s.notice("Atualizado para a "+rel.Tag, firstLines(rel.Notes, 6))
		}
	}()
}

func fileSum(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

func firstLines(s string, n int) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	if len(l) > n {
		l = append(l[:n], "…")
	}
	return strings.Join(l, "\n")
}

// Probe e um teste de conexao: o painel responde por este endereco?
type Probe struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	OK   bool   `json:"ok"`
	Ms   int64  `json:"ms"`
	Err  string `json:"err,omitempty"`
}

// adminDiag testa o painel pelo IP da rede e pelo DuckDNS (se ligado). O Wi-Fi o APK le sozinho.
func (s *Server) adminDiag(w http.ResponseWriter, r *http.Request) {
	scheme := "http://"
	if s.TLS {
		scheme = "https://"
	}
	var probes []Probe
	if ips := tlsx.LocalIPs(); len(ips) > 0 {
		probes = append(probes, Probe{Name: "Rede local (IP)", URL: scheme + net.JoinHostPort(ips[0].String(), s.port())})
	} else {
		probes = append(probes, Probe{Name: "Rede local (IP)", Err: "sem IP na rede"})
	}
	if d := s.Config.Get().DuckDNS; d.Domain != "" && s.TLS && !s.serverCfg().DuckDNSOff {
		probes = append(probes, Probe{Name: "DuckDNS", URL: "https://" + net.JoinHostPort(d.Domain+".duckdns.org", s.port())})
	}
	// so confere se o painel responde; o certificado proprio do IP nao e validado aqui
	c := &http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	for i := range probes {
		p := &probes[i]
		if p.URL == "" {
			continue
		}
		t := time.Now()
		req, _ := http.NewRequestWithContext(r.Context(), "GET", p.URL+"/api/health", nil)
		resp, err := c.Do(req)
		p.Ms = time.Since(t).Milliseconds()
		if err != nil {
			p.Err = err.Error()
			continue
		}
		resp.Body.Close()
		p.OK = resp.StatusCode == http.StatusOK
		if !p.OK {
			p.Err = resp.Status
		}
	}
	writeJSON(w, map[string]any{"wifi": s.wifi(), "probes": probes})
}

// WiFi e o sinal lido de /proc/net/wireless e as quedas contadas desde que o agente ligou.
type WiFi struct {
	Iface  string `json:"iface"`
	Up     bool   `json:"up"`
	Signal int    `json:"signal"` // dBm (0 = desconhecido)
	Drops  int64  `json:"drops"`
}

var wifiDrops atomic.Int64

const wifiIface = "wlan0"

func (s *Server) wifiUp() bool {
	if s.Sys == nil {
		return false
	}
	b, err := fs.ReadFile(s.Sys, "class/net/"+wifiIface+"/operstate")
	return err == nil && strings.TrimSpace(string(b)) == "up"
}

func (s *Server) wifi() WiFi {
	w := WiFi{Iface: wifiIface, Up: s.wifiUp(), Drops: wifiDrops.Load()}
	if s.Proc == nil {
		return w
	}
	b, _ := fs.ReadFile(s.Proc, "net/wireless")
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) >= 4 && strings.TrimSuffix(f[0], ":") == wifiIface {
			if v, err := strconv.ParseFloat(strings.TrimSuffix(f[3], "."), 64); err == nil {
				w.Signal = int(v)
			}
		}
	}
	return w
}

// WatchWiFi conta as quedas do Wi-Fi (le um arquivo do /sys a cada 10 s; custo desprezivel).
func (s *Server) WatchWiFi(ctx context.Context) {
	was := s.wifiUp()
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		up := s.wifiUp()
		if was && !up {
			wifiDrops.Add(1)
			log.Printf("wi-fi caiu (%d desde que o servidor ligou)", wifiDrops.Load())
		}
		was = up
	}
}

// NoticeAlert monta o aviso so informativo (alguem conectou, chat, atualizacao): toast no canto,
// sem foco nem toque, some em ~4 s. Decisoes (Permitir/Negar, login Google etc.) seguem modais.
func NoticeAlert(id, title, msg string) guard.Alert {
	return guard.Alert{ID: id, Title: title, Message: msg, Buttons: []string{"OK"}, TTL: 4, NoFocus: true, Style: guard.StyleToast}
}
