package api

import (
	"net"
	"net/http"
	"strings"

	"rsc.io/qr"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/tlsx"
)

// Access: endereco do painel para a tela inicial do APK (issue #29). So no servidor local.
type Access struct {
	Link string `json:"link"`           // o que vai no QR
	Host string `json:"host"`           // IP da rede (ou dominio)
	Port string `json:"port"`           // porta do painel
	Alt  string `json:"alt,omitempty"`  // endereco pelo IP quando o QR usa o dominio
	QR   string `json:"qr"`             // linhas da matriz ("0101,1100,...")
}

func (s *Server) access(ips []net.IP) (Access, error) {
	port := "8300"
	if _, p, err := net.SplitHostPort(s.Addr); err == nil && p != "" {
		port = p
	}
	scheme := "http://"
	if s.TLS {
		scheme = "https://"
	}
	ip := "127.0.0.1"
	if len(ips) > 0 {
		ip = ips[0].String()
	}
	a := Access{Host: ip, Port: port, Link: scheme + net.JoinHostPort(ip, port)}
	if s.Config != nil && s.TLS && !s.serverCfg().DuckDNSOff {
		if d := strings.TrimSpace(s.Config.Get().DuckDNS.Domain); d != "" {
			a.Alt = a.Link
			a.Host = d + ".duckdns.org"
			a.Link = "https://" + net.JoinHostPort(a.Host, port)
		}
	}
	code, err := qr.Encode(a.Link, qr.M)
	if err != nil {
		return a, err
	}
	var rows strings.Builder
	for y := 0; y < code.Size; y++ {
		if y > 0 {
			rows.WriteByte(',')
		}
		for x := 0; x < code.Size; x++ {
			if code.Black(x, y) {
				rows.WriteByte('1')
			} else {
				rows.WriteByte('0')
			}
		}
	}
	a.QR = rows.String()
	return a, nil
}

func (s *Server) accessHandler(w http.ResponseWriter, _ *http.Request) {
	a, err := s.access(tlsx.LocalIPs())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, a)
}
