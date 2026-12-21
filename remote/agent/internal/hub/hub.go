package hub

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	MaxText   = 500 // caracteres por mensagem
	perSecond = 5   // mensagens por segundo, por usuario
	maxPeers  = 64  // conexoes ao mesmo tempo (protege a RAM do projetor)
)

// Reactions sao as reacoes rapidas aceitas ("⏸️" = "pausa aí").
var Reactions = []string{"👍", "😂", "⏸️"}

// Online e uma pessoa com o painel aberto (uma linha por aparelho).
type Online struct {
	Name    string    `json:"name"`
	Device  string    `json:"device"`            // "celular" ou "pc"
	Picture string    `json:"picture,omitempty"` // foto da conta Google
	Since   time.Time `json:"since"`
}

type event struct {
	Type  string    `json:"type"` // presence | chat | reaction | error
	Users []Online  `json:"users,omitempty"`
	From  string    `json:"from,omitempty"`
	Text  string    `json:"text,omitempty"`
	At    time.Time `json:"at"`
}

// Hub sabe quem esta online e repassa mensagens. Nao guarda nenhuma.
type Hub struct {
	now   func() time.Time
	mu    sync.Mutex
	peers map[*Peer]Online
	sent  map[string][]time.Time // envios do ultimo segundo, por usuario
}

func New(now func() time.Time) *Hub {
	return &Hub{now: now, peers: map[*Peer]Online{}, sent: map[string][]time.Time{}}
}

// Join poe a conexao na lista e avisa todos. false = lotado.
func (h *Hub) Join(p *Peer, who Online) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.peers) >= maxPeers {
		return false
	}
	who.Since = h.now()
	h.peers[p] = who
	h.presenceLocked()
	return true
}

// Leave tira a conexao e avisa quem ficou.
func (h *Hub) Leave(p *Peer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	o, ok := h.peers[p]
	if !ok {
		return
	}
	delete(h.peers, p)
	if !slices.ContainsFunc(h.listLocked(), func(x Online) bool { return x.Name == o.Name }) {
		delete(h.sent, o.Name)
	}
	h.presenceLocked()
}

// List devolve quem esta online, em ordem de chegada.
func (h *Hub) List() []Online {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.listLocked()
}

// listLocked junta as abas do mesmo aparelho (vale a mais antiga).
func (h *Hub) listLocked() []Online {
	type key struct{ name, device string }
	first := map[key]Online{}
	for _, o := range h.peers {
		k := key{o.Name, o.Device}
		if old, ok := first[k]; !ok || o.Since.Before(old.Since) {
			first[k] = o
		}
	}
	out := make([]Online, 0, len(first))
	for _, o := range first {
		out = append(out, o)
	}
	slices.SortFunc(out, func(a, b Online) int {
		if c := a.Since.Compare(b.Since); c != 0 {
			return c
		}
		return strings.Compare(a.Name+a.Device, b.Name+b.Device)
	})
	return out
}

func (h *Hub) presenceLocked() {
	h.sendLocked(event{Type: "presence", Users: h.listLocked(), At: h.now()})
}

func (h *Hub) sendLocked(e event) {
	b, _ := json.Marshal(e)
	for p := range h.peers {
		p.Send(b)
	}
}

// Handle trata uma mensagem do navegador: {"type":"chat"|"reaction","text":"..."}.
func (h *Hub) Handle(p *Peer, raw []byte) {
	var m struct{ Type, Text string }
	if json.Unmarshal(raw, &m) != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	from, ok := h.peers[p]
	if !ok {
		return
	}
	refuse := func(why string) { p.SendJSON(event{Type: "error", Text: why, At: h.now()}) }
	switch m.Type {
	case "chat":
		m.Text = clean(m.Text)
		if m.Text == "" {
			return
		}
		if len([]rune(m.Text)) > MaxText {
			refuse("mensagem longa demais (máx. 500 caracteres)")
			return
		}
	case "reaction":
		if !slices.Contains(Reactions, m.Text) {
			return
		}
	default:
		return
	}
	if !h.allowLocked(from.Name) {
		refuse("calma! Muitas mensagens de uma vez")
		return
	}
	h.sendLocked(event{Type: m.Type, From: from.Name, Text: m.Text, At: h.now()})
}

func (h *Hub) allowLocked(name string) bool {
	now := h.now()
	recent := slices.DeleteFunc(h.sent[name], func(t time.Time) bool { return now.Sub(t) >= time.Second })
	ok := len(recent) < perSecond
	if ok {
		recent = append(recent, now)
	}
	h.sent[name] = recent
	return ok
}

// clean tira espacos das pontas e caracteres de controle (menos quebra de linha).
func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, s))
}

// Device resume o User-Agent em "celular" ou "pc".
func Device(userAgent string) string {
	for _, m := range []string{"Mobi", "Android", "iPhone", "iPad"} {
		if strings.Contains(userAgent, m) {
			return "celular"
		}
	}
	return "pc"
}
