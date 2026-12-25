package hub

import (
	"cmp"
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
	Picture string    `json:"picture,omitempty"` // foto do perfil (so a URL)
	Display string    `json:"display,omitempty"` // nome de exibicao
	Since   time.Time `json:"since"`
}

type event struct {
	Type  string    `json:"type"` // presence | chat | reaction | error | history
	ID    int64     `json:"id,omitempty"`
	To    string    `json:"to,omitempty"` // chat privado: destinatario
	Msgs  []Msg     `json:"msgs,omitempty"`
	Users []Online  `json:"users,omitempty"`
	From  string    `json:"from,omitempty"`
	Text  string    `json:"text,omitempty"`
	Kind  string    `json:"kind,omitempty"` // reacao: emoji | img | sound
	URL   string    `json:"url,omitempty"`
	Label string    `json:"label,omitempty"`
	At    time.Time `json:"at"`
}

// Hub sabe quem esta online e repassa mensagens. Guarda so um historico curto na memoria.
type Hub struct {
	// Exists (opcional) confere se o destinatario de um DM e uma conta de verdade.
	Exists func(name string) bool
	// OnChat (opcional) recebe cada mensagem aceita, para o aviso na tela do projetor.
	OnChat func(from, to, text string)
	// MediaOK (opcional) aceita reacoes com midia (img/som) vindas do navegador; sem ele, so emojis rapidos.
	MediaOK func(kind, url string) bool
	now     func() time.Time
	mu      sync.Mutex
	peers   map[*Peer]Online
	sent    map[string][]time.Time // envios do ultimo segundo, por usuario
	convs   map[string]*ring
	seq     int64
}

// New comeca a numeracao pelo relogio: se voltasse a 1 a cada reinicio, a aba que ficou aberta
// tomaria as mensagens novas por repetidas e nao as mostraria.
func New(now func() time.Time) *Hub {
	return &Hub{now: now, seq: now().UnixMilli(), peers: map[*Peer]Online{}, sent: map[string][]time.Time{}, convs: map[string]*ring{}}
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
	p.SendJSON(event{Type: "history", Msgs: h.historyLocked(who.Name), At: h.now()})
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

// Handle trata uma mensagem do navegador: {"type":"chat"|"reaction","text":"...","to":"bia"}.
// Sem "to" vai para todos; com "to" so para as abas dos dois participantes.
func (h *Hub) Handle(p *Peer, raw []byte) {
	var m struct{ Type, Text, To, Kind, URL, Label string }
	if json.Unmarshal(raw, &m) != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	from, ok := h.peers[p]
	if !ok {
		return
	}
	refuse := func(why string) { p.SendJSON(event{Type: "error", Text: why, To: m.To, At: h.now()}) }
	if m.To != "" && (m.To == from.Name || (h.Exists != nil && !h.Exists(m.To))) {
		refuse("destinatário inválido")
		return
	}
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
		if m.Kind == "img" || m.Kind == "sound" { // midia do seletor compartilhado (emoji Noto, meme, GIF, som)
			if h.MediaOK == nil || len(m.URL) > 2048 || !h.MediaOK(m.Kind, m.URL) {
				refuse("reação inválida")
				return
			}
			m.Text, m.Label = "", clean(m.Label)
			if r := []rune(m.Label); len(r) > 60 {
				m.Label = string(r[:60])
			}
		} else if slices.Contains(Reactions, m.Text) {
			m.Kind, m.URL, m.Label = "emoji", "", ""
		} else {
			return
		}
	default:
		return
	}
	if !h.allowLocked(from.Name) {
		refuse("calma! Muitas mensagens de uma vez")
		return
	}
	e := event{Type: m.Type, From: from.Name, To: m.To, Text: m.Text, At: h.now()}
	if m.Type == "reaction" {
		e.Kind, e.URL, e.Label = m.Kind, m.URL, m.Label
	}
	h.seq++
	e.ID = h.seq
	h.storeLocked(Msg{ID: e.ID, From: e.From, To: e.To, Text: e.Text, Kind: e.Kind, URL: e.URL, Label: e.Label, At: e.At})
	if m.Type == "chat" {
		if h.OnChat != nil {
			go h.OnChat(e.From, e.To, e.Text)
		}
	}
	if m.To == "" {
		h.sendLocked(e)
		return
	}
	b, _ := json.Marshal(e)
	for q, o := range h.peers {
		if o.Name == from.Name || o.Name == m.To {
			q.Send(b)
		}
	}
}

// React poe no chat global uma reacao com midia (imagem ou som da "Mensagem na tela").
// Quem chama ja validou a URL na lista de fontes (games.ReactionImageOK / sounds.Valid);
// fica so a referencia, no mesmo historico curto (e limite) das mensagens.
func (h *Hub) React(from, kind, url, label string) bool {
	if (kind != "img" && kind != "sound") || !(strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "/blob/")) || len(url) > 2048 {
		return false
	}
	label = clean(label)
	if r := []rune(label); len(r) > 60 {
		label = string(r[:60])
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.seq++
	e := event{Type: "reaction", ID: h.seq, From: from, Kind: kind, URL: url, Label: label, At: h.now()}
	h.storeLocked(Msg{ID: e.ID, From: from, Kind: kind, URL: url, Label: label, At: e.At})
	h.sendLocked(e)
	return true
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

func slicesSortByID(m []Msg) {
	slices.SortFunc(m, func(a, b Msg) int { return cmp.Compare(a.ID, b.ID) })
}
