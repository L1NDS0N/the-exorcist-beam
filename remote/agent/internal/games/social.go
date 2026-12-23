package games

import (
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/sounds"
)

// Chat, reacoes e a IA da sala (#68).

const (
	chatKeep   = 30               // mensagens guardadas (e mandadas ao telao)
	chatMax    = 200              // letras por mensagem
	chatBurst  = 4                // mensagens por janela, por jogador
	chatWindow = 10 * time.Second //
	reactGap   = 3 * time.Second  // uma reacao a cada 3 s por jogador
	labelMax   = 60

	// AIName e o nome da IA na sala; AIPicture, o avatar (robo animado do Noto).
	AIName    = "IA"
	AIPicture = "https://fonts.gstatic.com/s/e/notoemoji/latest/1f916/512.webp"
)

var (
	ErrFlood = errors.New("calma! espere um pouco para mandar de novo")
	ErrMuted = errors.New("o anfitrião silenciou você")
	moods    = []string{"zoeira", "narrador", "dificil"}
)

// ChatLine e uma mensagem do chat da sala.
type ChatLine struct {
	ID   int    `json:"id"`
	From string `json:"from"`
	Text string `json:"text"`
	At   int64  `json:"at"`
	// Reacao no historico (so a referencia): "img" | "sound"; vazio = texto.
	Kind  string `json:"kind,omitempty"`
	URL   string `json:"url,omitempty"`
	Label string `json:"label,omitempty"`
}

// recent tira os horarios mais velhos que w e diz se ainda cabe mais um (ate n).
func recent(ts *[]time.Time, now time.Time, w time.Duration, n int) bool {
	*ts = slices.DeleteFunc(*ts, func(t time.Time) bool { return now.Sub(t) >= w })
	if len(*ts) >= n {
		return false
	}
	*ts = append(*ts, now)
	return true
}

func cleanText(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

func (r *Room) chatLocked(p *Player, text string) error {
	if p.Muted {
		return ErrMuted
	}
	text = cleanText(text, chatMax)
	if text == "" {
		return nil
	}
	if !recent(&p.chats, r.m.now(), chatWindow, chatBurst) {
		return ErrFlood
	}
	r.chatID++
	r.chat = append(r.chat, ChatLine{ID: r.chatID, From: p.ID, Text: text, At: r.m.now().UnixMilli()})
	if len(r.chat) > chatKeep {
		r.chat = slices.Clone(r.chat[len(r.chat)-chatKeep:])
	}
	return nil
}

// ReactionImageOK: fontes sem chave (Noto, memegen, Imgflip, Wikimedia), sempre https.
func ReactionImageOK(u string) bool {
	x, err := url.Parse(u)
	if err != nil || x.Scheme != "https" || strings.Contains(x.Path, "..") {
		return false
	}
	switch x.Host {
	case "fonts.gstatic.com":
		return strings.HasPrefix(x.Path, "/s/e/notoemoji/")
	case "api.memegen.link":
		return strings.HasPrefix(x.Path, "/images/")
	case "i.imgflip.com":
		return true
	case "upload.wikimedia.org":
		return strings.HasPrefix(x.Path, "/wikipedia/commons/")
	}
	return false
}

func (r *Room) localMedia(kind, u string) bool {
	return r.m.LocalMedia != nil && r.m.LocalMedia(kind, u)
}

// reactLocked manda a reacao (imagem ou som) a todas as telas; nao fica no estado.
func (r *Room) reactLocked(p *Player, kind, u, label string) error {
	if p.Muted {
		return ErrMuted
	}
	switch kind {
	case "img":
		if !ReactionImageOK(u) && !r.localMedia(kind, u) {
			return errors.New("reação inválida")
		}
	case "sound":
		if !sounds.Valid(u) && !r.localMedia(kind, u) {
			return errors.New("som inválido")
		}
	default:
		return errors.New("reação inválida")
	}
	if !recent(&p.reacts, r.m.now(), reactGap, 1) {
		return ErrFlood
	}
	label = cleanText(label, labelMax)
	at := r.m.now().UnixMilli()
	r.chatID++ // fica no historico da sala (so a referencia), com o mesmo limite das mensagens
	r.chat = append(r.chat, ChatLine{ID: r.chatID, From: p.ID, At: at, Kind: kind, URL: u, Label: label})
	if len(r.chat) > chatKeep {
		r.chat = slices.Clone(r.chat[len(r.chat)-chatKeep:])
	}
	ev := map[string]any{"type": "react", "from": p.ID, "name": p.Shown(), "picture": p.Picture, "kind": kind, "url": u, "label": label, "at": at}
	for _, c := range r.peersLocked() {
		c.SendJSON(ev)
	}
	return nil
}

func (r *Room) muteLocked(by *Player, id string) error {
	x := r.byID(id)
	if x == nil || x == by {
		return errors.New("essa pessoa já saiu")
	}
	x.Muted = !x.Muted
	return nil
}

func (r *Room) aiPlayerLocked() *Player {
	if i := slices.IndexFunc(r.players, func(x *Player) bool { return x.AI }); i >= 0 {
		return r.players[i]
	}
	return nil
}

// aiLocked liga/desliga a IA ou troca a personalidade: {"on":true,"mood":"zoeira"}.
func (r *Room) aiLocked(raw json.RawMessage) error {
	var b struct {
		On   bool   `json:"on"`
		Mood string `json:"mood"`
	}
	_ = json.Unmarshal(raw, &b)
	ai := r.aiPlayerLocked()
	if !b.On {
		if ai != nil {
			r.removeLocked(ai)
		}
		return nil
	}
	if !slices.Contains(moods, b.Mood) {
		b.Mood = moods[0]
	}
	r.aiMood = b.Mood
	if ai != nil {
		return nil
	}
	if len(r.players) >= MaxPlayers {
		return ErrFull
	}
	if r.phase == playing {
		return errors.New("ligue a IA entre uma partida e outra")
	}
	ai = r.addLocked(AIName, true)
	ai.AI, ai.Picture = true, AIPicture
	return nil
}

// asAILocked: o navegador do anfitriao fala ou joga pela IA ({"type":"chat"|"act",...}).
func (r *Room) asAILocked(raw json.RawMessage) error {
	ai := r.aiPlayerLocked()
	if ai == nil {
		return errors.New("a IA não está na sala")
	}
	var m message
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	switch m.Type {
	case "chat":
		return r.chatLocked(ai, m.Text)
	case "act":
		if r.phase != playing {
			return nil
		}
		return r.game.Act(r, ai, m.Kind, m.Data)
	}
	return errors.New("a IA só conversa e joga")
}
