package api

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

// Falar no projetor ao vivo (#12), como interfone: o painel segura o botao e manda quadros Opus de
// 20 ms (WebCodecs) por WebSocket binario. O agente NAO decodifica: so repassa os quadros ao app do
// projetor (TalkService), que le um fluxo HTTP local (127.0.0.1:8301/talk/stream), decodifica com
// MediaCodec e toca num AudioTrack abaixando a midia (AudioFocus MAY_DUCK).
//
// Quadro do navegador (big-endian): [tipo u8][seq u16][ms u32][dados]. Tipos: 1 Opus 48 kHz mono,
// 2 PCM 16 bits 16 kHz mono (sem WebCodecs). O agente acrescenta 3 inicio (dados = nome UTF-8) e 4 fim.
// No fluxo local cada quadro vai precedido do tamanho (u16).
//
// Um locutor por vez; o servico do projetor so roda enquanto alguem esta com o painel de fala aberto.

const (
	TalkService   = "io.hy300.painel/.TalkService"
	talkOpus      = 1
	talkPCM       = 2
	talkStart     = 3
	talkStop      = 4
	talkMaxFrame  = 2048 // um quadro de 20 ms: Opus ~80 B, PCM 640 B
	talkMaxTurn   = 5 * time.Minute
	talkSinkQueue = 64 // ~1,3 s de audio; cheio = descarta (latencia baixa vale mais)
)

type talkRelay struct {
	mu      sync.Mutex
	peers   int         // paineis com o WebSocket de fala aberto
	speaker *hub.Peer   // quem esta com a palavra
	who     string      // nome de quem fala
	since   time.Time   // inicio da fala (limite de duracao)
	sink    chan []byte // fluxo para o app do projetor; nil = nao conectado
}

// canTalk: administradores sempre; usuarios comuns se a configuracao deixar.
func (s *Server) canTalk(u auth.UserInfo) bool {
	return u.Role == auth.Admin || s.Config.Get().Talk.Users
}

func talkFrame(typ byte, data []byte) []byte {
	b := make([]byte, 7+len(data))
	b[0] = typ
	binary.BigEndian.PutUint32(b[3:], uint32(time.Now().UnixMilli()))
	copy(b[7:], data)
	return b
}

// emitLocked manda um quadro ao app do projetor sem bloquear.
func (x *talkRelay) emitLocked(b []byte) {
	if x.sink == nil {
		return
	}
	select {
	case x.sink <- b:
	default: // app atrasado: descarta
	}
}

func (x *talkRelay) releaseLocked(p *hub.Peer) bool {
	if x.speaker != p || p == nil {
		return false
	}
	x.speaker, x.who = nil, ""
	x.emitLocked(talkFrame(talkStop, nil))
	return true
}

// talkSender: WebSocket de quem fala (logado e com permissao).
func (s *Server) talkSender(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if !s.canTalk(u) {
		http.Error(w, "sem permissão para falar no projetor", http.StatusForbidden)
		return
	}
	sock, err := hub.Upgrade(w, r)
	if err != nil {
		return
	}
	sock.Binary, sock.Max = true, talkMaxFrame
	name := u.Name
	p := hub.NewPeer()
	x := &s.talk
	x.mu.Lock()
	x.peers++
	open := x.sink == nil
	x.mu.Unlock()
	if open {
		go s.openTalkService()
	}
	log.Printf("falar: %s abriu o microfone do painel", name)
	allowed := s.stillAllowed(r)
	hub.Run(sock, p, s.WSTiming, func() bool {
		if !allowed() {
			return false
		}
		x.mu.Lock()
		defer x.mu.Unlock()
		if x.speaker == p && s.Now().Sub(x.since) > talkMaxTurn { // passou do limite: corta
			x.releaseLocked(p)
			p.SendJSON(map[string]string{"t": "limit"})
		}
		return true
	}, func(b []byte) {
		if len(b) == 0 {
			return
		}
		if b[0] == '{' {
			var m struct {
				T string `json:"t"`
			}
			if json.Unmarshal(b, &m) != nil {
				return
			}
			x.mu.Lock()
			defer x.mu.Unlock()
			switch m.T {
			case "start":
				if x.speaker != nil && x.speaker != p {
					p.SendJSON(map[string]any{"t": "busy", "by": x.who})
					return
				}
				if x.speaker == nil {
					x.speaker, x.who, x.since = p, name, s.Now()
					x.emitLocked(talkFrame(talkStart, []byte(name)))
				}
				p.SendJSON(map[string]any{"t": "floor", "ready": x.sink != nil})
			case "stop":
				x.releaseLocked(p)
			}
			return
		}
		if (b[0] != talkOpus && b[0] != talkPCM) || len(b) < 8 {
			return
		}
		x.mu.Lock()
		if x.speaker == p {
			x.emitLocked(b)
		}
		x.mu.Unlock()
	})
	x.mu.Lock()
	x.releaseLocked(p)
	x.peers--
	if x.peers == 0 && x.sink != nil { // ninguem mais com o painel de fala: o app do projetor fecha
		close(x.sink)
		x.sink = nil
	}
	x.mu.Unlock()
	log.Printf("falar: %s fechou o microfone do painel", name)
}

func (s *Server) openTalkService() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, _ = s.Runner.Run(ctx, "appops", "set", "io.hy300.painel", "SYSTEM_ALERT_WINDOW", "allow")
	if out, err := s.Runner.Run(ctx, "am", "start-foreground-service", "-n", TalkService); err != nil {
		log.Printf("falar: o projetor nao abriu o TalkService: %v %s", err, out)
	}
}

// talkStream: o app do projetor le os quadros por aqui (so no servidor local 127.0.0.1).
func (s *Server) talkStream(w http.ResponseWriter, r *http.Request) {
	x := &s.talk
	x.mu.Lock()
	if x.peers == 0 {
		x.mu.Unlock()
		w.WriteHeader(http.StatusNoContent) // ninguem falando: o servico fecha
		return
	}
	if x.sink != nil {
		close(x.sink) // um app por vez: o novo assume
	}
	ch := make(chan []byte, talkSinkQueue)
	x.sink = ch
	if x.speaker != nil { // alguem ja segurando o botao: ja abaixa a midia
		ch <- talkFrame(talkStart, []byte(x.who))
		x.speaker.SendJSON(map[string]any{"t": "floor", "ready": true})
	}
	x.mu.Unlock()
	defer func() { // tambem quando a escrita falha: sem isto o painel seguia achando que o app estava la
		x.mu.Lock()
		if x.sink == ch {
			x.sink = nil
		}
		x.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	fl, _ := w.(http.Flusher)
	if fl != nil {
		fl.Flush()
	}
	var hdr [2]byte
	for {
		select {
		case b, ok := <-ch:
			if !ok {
				return
			}
			binary.BigEndian.PutUint16(hdr[:], uint16(len(b)))
			if _, err := w.Write(hdr[:]); err != nil {
				return
			}
			if _, err := w.Write(b); err != nil {
				return
			}
			if fl != nil && len(ch) == 0 {
				fl.Flush()
			}
		case <-r.Context().Done():
			return
		}
	}
}
