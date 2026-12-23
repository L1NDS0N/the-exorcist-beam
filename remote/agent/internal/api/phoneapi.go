package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Espelhar a tela do celular (app nativo io.exorcist.beam, com video + audio).
//
// O navegador do celular nao tem getDisplayMedia, entao o painel entrega um "ticket" de uso unico ao
// app emissor (deep link). O app troca o ticket por uma chave de sessao; o agente abre o receptor do
// APK (MirrorService, uma sobreposicao que nao derruba o app da frente) ouvindo na porta PhonePort.
// O celular manda H.264 + AAC direto ao receptor por TCP na rede local: o agente so autentica e sinaliza,
// o video nao passa por ele e nada e transcodificado no projetor.

const (
	PhoneMirrorService = "io.hy300.painel/.MirrorService"
	PhonePort          = 8302
	phoneTicketTTL     = 2 * time.Minute
)

type phoneTickets struct {
	mu sync.Mutex
	m  map[string]phoneTicket
}

type phoneTicket struct {
	user string
	exp  time.Time
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// phoneTicket: POST /api/phone/ticket (logado) -> ticket curto para o app emissor.
func (s *Server) phoneTicket(w http.ResponseWriter, r *http.Request) {
	t := randHex(16)
	now := s.Now()
	x := &s.phone
	x.mu.Lock()
	if x.m == nil {
		x.m = map[string]phoneTicket{}
	}
	for k, v := range x.m {
		if now.After(v.exp) {
			delete(x.m, k)
		}
	}
	x.m[t] = phoneTicket{user: userFrom(r).Name, exp: now.Add(phoneTicketTTL)}
	x.mu.Unlock()
	writeJSON(w, map[string]any{"ticket": t, "ttl": int(phoneTicketTTL.Seconds())})
}

// phoneClaim: POST /api/auth/phone/claim {ticket} (sem cookie: o app nao tem a sessao do navegador).
// Ticket de uso unico; abre o receptor e devolve a porta e a chave da sessao de video.
func (s *Server) phoneClaim(w http.ResponseWriter, r *http.Request) {
	var b struct{ Ticket string }
	if !readJSON(w, r, &b) {
		return
	}
	ip, now := clientIP(r), s.Now()
	if s.lim.blocked(ip, now) {
		http.Error(w, "muitas tentativas; aguarde alguns minutos", http.StatusTooManyRequests)
		return
	}
	x := &s.phone
	x.mu.Lock()
	t, ok := x.m[b.Ticket]
	delete(x.m, b.Ticket)
	x.mu.Unlock()
	if !ok || b.Ticket == "" || now.After(t.exp) {
		s.lim.fail(ip, now)
		http.Error(w, "link de espelhamento inválido ou expirado; toque em Espelhar de novo no painel", http.StatusUnauthorized)
		return
	}
	key := randHex(16)
	ip, _, _ = strings.Cut(ip, "%") // o receptor so ouve o celular que trouxe o ticket
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, _ = s.Runner.Run(ctx, "appops", "set", "io.hy300.painel", "SYSTEM_ALERT_WINDOW", "allow")
	out, err := s.Runner.Run(ctx, "am", "start-foreground-service", "-n", PhoneMirrorService, "--es", "key", key, "--es", "who", t.user, "--es", "from", ip)
	if err == nil && strings.Contains(string(out), "Error") {
		err = errString(strings.TrimSpace(string(out)))
	}
	if err != nil {
		log.Printf("espelho do celular: receptor nao abriu: %v", err)
		http.Error(w, "o projetor não abriu o receptor (atualize o app do projetor)", http.StatusBadGateway)
		return
	}
	log.Printf("espelho do celular: %s comecou", t.user)
	writeJSON(w, map[string]any{"port": PhonePort, "key": key, "user": t.user, "enc": s.sealedMirror(ctx)})
}

// sealedMirror: o APK instalado entende o espelho cifrado? (o agente pode ser atualizado antes dele)
func (s *Server) sealedMirror(ctx context.Context) bool {
	out, err := s.Runner.Run(ctx, "pm", "list", "packages", "--show-versioncode", "io.hy300.painel")
	if err != nil {
		return false
	}
	_, v, _ := strings.Cut(string(out), "package:io.hy300.painel versionCode:")
	f := strings.Fields(v)
	if len(f) == 0 {
		return false
	}
	n, _ := strconv.Atoi(f[0])
	return n >= sealedAPK
}

const sealedAPK = 21 // primeiro versionCode com BEAM2

type errString string

func (e errString) Error() string { return string(e) }
