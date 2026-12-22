package games

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Jogar sem celular para todos (#104).
//
// O anfitriao cadastra jogadores sem celular (nome + emoji + cor). Eles contam no
// minimo de jogadores e no placar como qualquer um. Na partida:
//   - jogo com ModeShared: um celular (o "dono do assento", padrao o anfitriao)
//     joga por eles, com a tela "vez de Fulano, passe o celular";
//   - jogo so com ModeManual: o anfitriao marca quem acertou/pontuou (adjust);
//   - jogo so com ModeOwn: nao comeca com jogador sem celular na sala.
// Os modos se misturam: quem tem celular usa o seu.

var (
	ErrNoManual = errors.New("esse jogador não está mais na sala")
	manualMax   = MaxPlayers
)

// seatView e o que o celular que reveza ve de um jogador sem celular.
type seatView struct {
	ID   string `json:"id"`
	View any    `json:"view,omitempty"`
}

// manualLocked cadastra um jogador sem celular: {"name":"Vó","emoji":"👵","color":"#f80"}.
func (r *Room) manualLocked(raw json.RawMessage) error {
	var b struct{ Name, Emoji, Color string }
	_ = json.Unmarshal(raw, &b)
	name := strings.Join(strings.Fields(b.Name), " ")
	if !nickRe.MatchString(name) {
		return ErrBadNick
	}
	if len(r.players) >= manualMax {
		return ErrFull
	}
	for _, x := range r.players {
		if strings.EqualFold(x.Name, name) || strings.EqualFold(x.Shown(), name) {
			return ErrNickTaken
		}
	}
	p := r.addLocked(name, true)
	p.Manual = true
	if utf8.RuneCountInString(b.Emoji) <= 8 {
		p.Emoji = b.Emoji
	}
	if len(b.Color) <= 9 && strings.HasPrefix(b.Color, "#") {
		p.Color = b.Color
	}
	p.Acts = r.phase == playing && r.def != nil && r.def.HasMode(ModeShared)
	return nil
}

// seatLocked escolhe qual celular joga por um jogador sem celular ("" = anfitriao).
func (r *Room) seatLocked(id string, raw json.RawMessage) error {
	x := r.byID(id)
	if x == nil || !x.Manual {
		return ErrNoManual
	}
	var holder string
	_ = json.Unmarshal(raw, &holder)
	if h := r.byID(holder); holder != "" && (h == nil || h.Manual || h.AI) {
		return errors.New("escolha alguém com celular")
	}
	x.Holder = holder
	return nil
}

// holderOf e o celular que joga por x agora: o escolhido, se estiver conectado; senao o anfitriao.
func (r *Room) holderOf(x *Player) *Player {
	if h := r.byID(x.Holder); h != nil && len(h.peers) > 0 {
		return h
	}
	return r.host
}

// asLocked: p joga pelo jogador sem celular id (celular revezando).
func (r *Room) asLocked(p *Player, id, kind string, data json.RawMessage) error {
	x := r.byID(id)
	if x == nil || !x.Manual {
		return ErrNoManual
	}
	if r.phase != playing {
		return nil
	}
	if !x.Acts {
		return errors.New(r.def.Name + ": quem está sem celular é marcado pelo anfitrião")
	}
	if r.holderOf(x) != p && !r.controls(p) {
		return errors.New("o celular de " + x.Shown() + " está com outra pessoa")
	}
	return r.game.Act(r, x, kind, data)
}

// adjustLocked: o anfitriao decide na hora (aceita, recusa, "chegou mais perto" ou marca ponto).
// {"delta":1,"why":"aceita"|"recusa"|"perto"|"ponto"}.
func (r *Room) adjustLocked(by *Player, id string, raw json.RawMessage) error {
	if r.phase != playing {
		return errors.New("só durante a partida")
	}
	x := r.byID(id)
	if x == nil {
		return ErrNoManual
	}
	var b struct {
		Delta int    `json:"delta"`
		Why   string `json:"why"`
	}
	_ = json.Unmarshal(raw, &b)
	if b.Delta == 0 || b.Delta < -5 || b.Delta > 5 {
		return errors.New("ajuste de -5 a +5 pontos")
	}
	if j, ok := r.game.(interface {
		Judge(r *Room, target *Player, delta int, why string) bool
	}); ok && j.Judge(r, x, b.Delta, b.Why) {
		// o jogo tratou (ex.: desfez uma resposta)
	} else {
		x.Score = max(x.Score+b.Delta, 0)
	}
	pts := strconv.Itoa(b.Delta)
	if b.Delta > 0 {
		pts = "+" + pts
	}
	text := map[string]string{
		"aceita": "⚖️ O anfitrião aceitou a resposta de %s (%p)",
		"recusa": "⚖️ O anfitrião recusou a resposta de %s (%p)",
		"perto":  "🎯 %s chegou mais perto! (%p)",
	}[b.Why]
	if text == "" {
		text = "✍️ O anfitrião marcou %p para %s"
	}
	text = strings.NewReplacer("%s", x.Shown(), "%p", pts).Replace(text)
	r.systemChatLocked(by, text)
	return nil
}

// systemChatLocked poe um aviso no chat sem passar pelo limite de mensagens.
func (r *Room) systemChatLocked(from *Player, text string) {
	r.chatID++
	r.chat = append(r.chat, ChatLine{ID: r.chatID, From: from.ID, Text: text, At: r.m.now().UnixMilli()})
	if len(r.chat) > chatKeep {
		r.chat = append([]ChatLine(nil), r.chat[len(r.chat)-chatKeep:]...)
	}
}

// checkModesLocked: jogador sem celular so entra em jogo que aceita.
func (r *Room) checkModesLocked(d *Def) error {
	n := 0
	for _, p := range r.players {
		if p.Manual {
			n++
		}
	}
	if n > 0 && !d.Phoneless() {
		return errors.New(d.Name + " precisa que cada um jogue no próprio celular (segredos ao mesmo tempo); tire os jogadores sem celular")
	}
	if n > 0 && n == len(r.players) {
		return errors.New("precisa de pelo menos um celular na sala")
	}
	return nil
}

// seatsLocked: os jogadores sem celular por quem p joga agora (e o que cada um ve).
func (r *Room) seatsLocked(p *Player) []seatView {
	if p == nil || r.game == nil || r.phase != playing {
		return nil
	}
	var out []seatView
	for _, x := range r.players {
		if x.Manual && x.Acts && r.holderOf(x) == p {
			out = append(out, seatView{ID: x.ID, View: r.game.View(r, x)})
		}
	}
	return out
}
