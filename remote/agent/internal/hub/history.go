package hub

import "time"

// Historico curto, so na memoria (some ao reiniciar o agente): um ring buffer por
// conversa. Global = chave "". DM = os dois nomes em ordem, separados por \x00.
const (
	historyKeep = 50  // mensagens por conversa
	maxConvs    = 100 // conversas guardadas; acima disso sai a mais antiga
)

// Msg e uma mensagem guardada no historico.
type Msg struct {
	ID   int64     `json:"id"`
	From string    `json:"from"`
	To   string    `json:"to,omitempty"` // "" = chat global
	Text string    `json:"text"`
	At   time.Time `json:"at"`
	// Reacao guardada no historico: so a referencia (nunca os bytes da midia).
	Kind  string `json:"kind,omitempty"`  // "" = texto; "emoji" | "img" | "sound"
	URL   string `json:"url,omitempty"`   // imagem/som ja validados na lista de fontes
	Label string `json:"label,omitempty"` // nome curto (ex.: nome do som)
}

type ring struct {
	buf  [historyKeep]Msg
	next int // proxima posicao
	n    int
	last time.Time
}

func (r *ring) push(m Msg) {
	r.buf[r.next] = m
	r.next = (r.next + 1) % historyKeep
	if r.n < historyKeep {
		r.n++
	}
	r.last = m.At
}

// list devolve em ordem cronologica.
func (r *ring) list() []Msg {
	out := make([]Msg, 0, r.n)
	start := (r.next - r.n + historyKeep) % historyKeep
	for i := 0; i < r.n; i++ {
		out = append(out, r.buf[(start+i)%historyKeep])
	}
	return out
}

func convKey(a, b string) string {
	if b == "" {
		return ""
	}
	if b < a {
		a, b = b, a
	}
	return a + "\x00" + b
}

// storeLocked guarda m na conversa certa, descartando a conversa mais antiga se lotar.
func (h *Hub) storeLocked(m Msg) {
	k := convKey(m.From, m.To)
	r, ok := h.convs[k]
	if !ok {
		if len(h.convs) >= maxConvs {
			old, first := "", true
			for kk, rr := range h.convs {
				if kk != "" && (first || rr.last.Before(h.convs[old].last)) {
					old, first = kk, false
				}
			}
			delete(h.convs, old)
		}
		r = &ring{}
		h.convs[k] = r
	}
	r.push(m)
}

// historyLocked: global + DMs em que name participa. So os dois participantes leem um DM.
func (h *Hub) historyLocked(name string) []Msg {
	out := []Msg{}
	for _, r := range h.convs {
		for _, m := range r.list() {
			if m.To == "" || m.From == name || m.To == name {
				out = append(out, m)
			}
		}
	}
	slicesSortByID(out)
	return out
}

// Forget apaga as conversas privadas de um usuario removido.
func (h *Hub) Forget(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for k, r := range h.convs {
		if k == "" {
			continue
		}
		if l := r.list(); len(l) > 0 && (l[0].From == name || l[0].To == name) {
			delete(h.convs, k)
		}
	}
}
