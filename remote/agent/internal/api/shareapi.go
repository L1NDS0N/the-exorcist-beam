package api

import (
	"context"
	_ "embed"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/blobs"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

// Compartilhar tela (como no Meet): o navegador captura a tela/janela (getDisplayMedia) e manda
// por WebRTC direto ao projetor, na rede local. O agente so repassa a sinalizacao (offer/answer/ice)
// entre quem compartilha e a tela do projetor (ShareActivity, um WebView em 127.0.0.1:8301/share).
// O video nao passa pelo agente.

//go:embed share.html
var shareHTML []byte

const ShareActivity = "io.hy300.painel/.ShareActivity"

type shareRelay struct {
	mu     sync.Mutex
	sender *hub.Peer
	who    string
	tv     *hub.Peer
}

func (x *shareRelay) other(p *hub.Peer) *hub.Peer {
	x.mu.Lock()
	defer x.mu.Unlock()
	if p == x.sender {
		return x.tv
	}
	return x.sender
}

// shareSender: WebSocket de quem compartilha (logado). Um por vez: o novo assume.
func (s *Server) shareSender(w http.ResponseWriter, r *http.Request) {
	sock, err := hub.Upgrade(w, r)
	if err != nil {
		return
	}
	sock.Max = 64 << 10 // SDP do WebRTC
	p := hub.NewPeer()
	x := &s.share
	x.mu.Lock()
	if x.sender != nil {
		x.sender.SendJSON(map[string]string{"t": "taken", "by": userFrom(r).Name})
		x.sender.Close()
	}
	x.sender, x.who = p, userFrom(r).Name
	log.Printf("compartilhar: %s comecou", x.who)
	tv := x.tv
	x.mu.Unlock()
	if tv != nil {
		tv.SendJSON(map[string]string{"t": "reset"}) // tela ja aberta: recomeca com o novo
		p.SendJSON(map[string]string{"t": "ready"})
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		s.Runner.Run(ctx, "am", "start", "-n", ShareActivity)
		cancel()
	}
	hub.Run(sock, p, s.WSTiming, s.stillAllowed(r), func(b []byte) {
		if o := x.other(p); o != nil {
			o.Send(b)
		}
	})
	x.mu.Lock()
	log.Printf("compartilhar: %s parou", x.who)
	if x.sender == p {
		x.sender = nil
		if x.tv != nil {
			x.tv.SendJSON(map[string]string{"t": "bye"})
		}
	}
	x.mu.Unlock()
}

// shareTV: WebSocket da tela do projetor (so no servidor local 127.0.0.1).
func (s *Server) shareTV(w http.ResponseWriter, r *http.Request) {
	sock, err := hub.Upgrade(w, r)
	if err != nil {
		return
	}
	sock.Max = 64 << 10 // SDP do WebRTC
	p := hub.NewPeer()
	x := &s.share
	x.mu.Lock()
	if x.tv != nil {
		x.tv.Close()
	}
	x.tv = p
	snd := x.sender
	log.Printf("compartilhar: tela do projetor conectou (alguem compartilhando: %v)", snd != nil)
	x.mu.Unlock()
	if snd != nil {
		snd.SendJSON(map[string]string{"t": "ready"})
	} else {
		p.SendJSON(map[string]string{"t": "bye"}) // ninguem compartilhando: fecha
	}
	hub.Run(sock, p, s.WSTiming, nil, func(b []byte) {
		if o := x.other(p); o != nil {
			o.Send(b)
		}
	})
	x.mu.Lock()
	if x.tv == p {
		x.tv = nil
	}
	x.mu.Unlock()
}

// LocalHandler: servidor so-local (127.0.0.1:8301): arquivos de midia e a tela de compartilhamento.
func (s *Server) LocalHandler(media http.Handler) http.Handler {
	m := http.NewServeMux()
	if media != nil {
		m.Handle("/media/", media)
	}
	if s.Cast != nil {
		m.HandleFunc("POST /player/ended", s.playerEnded)
	}
	m.HandleFunc("GET /share", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(shareHTML)
	})
	m.HandleFunc("GET /share/ws", s.shareTV)
	m.HandleFunc("GET "+blobs.Prefix+"{id}", s.blobGet) // aviso na tela com midia do aparelho (#113)
	m.HandleFunc("GET /talk/stream", s.talkStream)
	m.HandleFunc("GET /access", s.accessHandler) // tela inicial do APK (#29)
	s.adminRoutes(m)                             // painel de administracao do APK (#37)
	return m
}
