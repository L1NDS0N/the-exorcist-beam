package api

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/blobs"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
)

// Popup e uma mensagem na tela do projetor (#57): texto, imagem animada e/ou som de meme.
type Popup struct {
	ID    string
	From  string // quem enviou (nome de exibicao)
	Text  string
	Image string // URL https das fontes publicas ou /blob/<id> (mediaOK)
	Sound string // mp3 do MyInstants ou /blob/<id> (mediaOK)
	TTL   int    // segundos; 0 = ate fechar no controle ou pelo painel
	Big   bool   // texto grande
	Style string // "" ou "modal" = janela; "toast" = aviso discreto (guard.StyleToast)
}

// PopupFunc mostra o popup no projetor sem esperar resposta.
type PopupFunc func(ctx context.Context, p Popup) error

const (
	MaxPopupText = 500
	popupEvery   = 3 * time.Second // antiflood por conta
)

var popupTTLs = map[int]bool{0: true, 5: true, 10: true, 30: true}

type popupState struct {
	mu   sync.Mutex
	last map[string]time.Time
	id   string // popup aberto (para fechar pelo painel)
	seq  int
}

func (s *Server) screenRoutes(m *http.ServeMux) {
	m.HandleFunc("POST /api/screen/message", s.screenMessage)
	m.HandleFunc("DELETE /api/screen/message", s.screenMessageClose)
}

func (s *Server) screenMessage(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Text  string `json:"text"`
		Image string `json:"image"`
		Sound string `json:"sound"`
		TTL   int    `json:"ttl"`
		Big   bool   `json:"big"`
		Style string `json:"style"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	b.Text = strings.TrimSpace(b.Text)
	switch {
	case s.Popup == nil:
		http.Error(w, "popup indisponível", http.StatusServiceUnavailable)
		return
	case b.Text == "" && b.Image == "" && b.Sound == "":
		http.Error(w, "escreva um texto ou escolha uma imagem ou som", http.StatusBadRequest)
		return
	case len([]rune(b.Text)) > MaxPopupText:
		http.Error(w, "texto longo demais (máx. 500)", http.StatusBadRequest)
		return
	case strings.ContainsFunc(b.Text, func(c rune) bool { return unicode.IsControl(c) && c != '\n' }):
		http.Error(w, "texto com caracteres inválidos", http.StatusBadRequest)
		return
	case b.Image != "" && !s.mediaOK("img", b.Image):
		http.Error(w, "imagem não permitida", http.StatusBadRequest)
		return
	case b.Sound != "" && !s.mediaOK("sound", b.Sound):
		http.Error(w, "som não permitido", http.StatusBadRequest)
		return
	case b.Style != "" && b.Style != "modal" && b.Style != guard.StyleToast:
		http.Error(w, "tipo de aviso inválido", http.StatusBadRequest)
		return
	case !popupTTLs[b.TTL]:
		http.Error(w, "duração inválida", http.StatusBadRequest)
		return
	}
	u := userFrom(r)
	now := s.Now()
	s.popup.mu.Lock()
	if s.popup.last == nil {
		s.popup.last = map[string]time.Time{}
	}
	if t, ok := s.popup.last[u.Name]; ok && now.Sub(t) < popupEvery {
		s.popup.mu.Unlock()
		http.Error(w, "espere uns segundos antes de mandar outra", http.StatusTooManyRequests)
		return
	}
	s.popup.last[u.Name] = now
	s.popup.seq++
	id := "msg" + strconv.Itoa(s.popup.seq) + strconv.FormatInt(now.Unix(), 36)
	s.popup.mu.Unlock()

	from := u.Display
	if from == "" {
		from = u.Name
	}
	style := popupStyle(b.Style)
	if b.Text == "" && b.Image == "" && b.Sound != "" { // so som: vira status discreto ("Fulano enviou o som X"), nunca janela
		style, b.Text, b.TTL = guard.StyleToast, "🔊 enviou "+soundName(b.Sound), 4
	}
	if err := s.Popup(r.Context(), Popup{ID: id, From: from, Text: b.Text, Image: b.Image, Sound: b.Sound, TTL: b.TTL, Big: b.Big, Style: style}); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	s.popup.mu.Lock()
	s.popup.id = id
	s.popup.mu.Unlock()
	if s.Hub != nil { // a midia tambem fica no historico do chat global (so a referencia)
		if b.Image != "" {
			s.Hub.React(u.Name, "img", b.Image, "")
		}
		if b.Sound != "" {
			s.Hub.React(u.Name, "sound", b.Sound, soundName(b.Sound))
		}
	}
	log.Printf("popup: %s mandou uma mensagem para a tela (%d caracteres, imagem=%t, som=%t)", u.Name, len([]rune(b.Text)), b.Image != "", b.Sound != "")
	writeJSON(w, map[string]string{"id": id})
}

func (s *Server) screenMessageClose(w http.ResponseWriter, _ *http.Request) {
	s.popup.mu.Lock()
	id := s.popup.id
	s.popup.id = ""
	s.popup.mu.Unlock()
	if id != "" && s.Dismiss != nil {
		s.Dismiss(id)
	}
	w.WriteHeader(http.StatusNoContent)
}

// popupStyle normaliza o tipo escolhido no painel: so "toast" vira aviso discreto; o padrao e a janela.
func popupStyle(s string) string {
	if s == guard.StyleToast {
		return guard.StyleToast
	}
	return ""
}

// soundName: "…/sounds/bruh-sound-effect.mp3" -> "bruh sound effect".
func soundName(u string) string {
	if strings.HasPrefix(u, blobs.Prefix) {
		return "um áudio"
	}
	n := u[strings.LastIndex(u, "/")+1:]
	n = strings.TrimSuffix(n, ".mp3")
	n = strings.NewReplacer("-", " ", "_", " ").Replace(n)
	if n == "" {
		return "um som"
	}
	return n
}
