package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Noite de Jogos: o anfitriao monta uma lista de jogos e a sala soma pontos por
// colocacao (cada jogo pontua numa escala). Vive so na memoria da sala.

const (
	partyMin = 2
	partyMax = 8
)

// partyPoints: pontos do 1o, 2o e 3o lugar. Empate divide a colocacao.
var partyPoints = [...]int{3, 2, 1}

type party struct {
	games []*Def
	at    int            // jogo da vez
	on    bool           // a partida em andamento e a do jogo da vez
	done  bool           // acabou: campeao na tela
	sum   map[string]int // pontos por pessoa (partyKey)
	gain  map[string]int // o que cada um ganhou no ultimo jogo
}

// partyKey e a pessoa, nao o lugar na sala: quem sai e volta continua com os pontos.
func partyKey(p *Player) string { return strconv.FormatBool(p.Guest) + ":" + strings.ToLower(p.Name) }

// partyLocked: {"type":"party","kind":"start","data":["quiz","velha"]} | "skip" (data = o jogo a pular) | "end".
func (r *Room) partyLocked(kind string, raw json.RawMessage) error {
	if r.phase == playing {
		return errors.New("espere a partida acabar")
	}
	n := r.party
	if kind == "start" {
		if n != nil && !n.done {
			return errors.New("já tem uma Noite de Jogos em andamento")
		}
		n, err := r.newPartyLocked(raw)
		if err == nil {
			r.party = n
		}
		return err
	}
	if n == nil {
		return errors.New("não tem Noite de Jogos em andamento")
	}
	switch kind {
	case "skip":
		var id string
		_ = json.Unmarshal(raw, &id)
		if !n.done && n.games[n.at].ID == id { // toque repetido nao pula dois
			n.gain = nil
			r.partyNextLocked()
		}
	case "end":
		if n.done {
			r.party = nil
		} else {
			r.partyDoneLocked()
		}
	default:
		return errors.New("pedido inválido")
	}
	return nil
}

func (r *Room) newPartyLocked(raw json.RawMessage) (*party, error) {
	var ids []string
	if json.Unmarshal(raw, &ids) != nil || len(ids) < partyMin || len(ids) > partyMax {
		return nil, errors.New("escolha de " + strconv.Itoa(partyMin) + " a " + strconv.Itoa(partyMax) + " jogos")
	}
	n := &party{sum: map[string]int{}}
	for _, id := range ids {
		i := slices.IndexFunc(r.m.defs, func(d Def) bool { return d.ID == id })
		if i < 0 {
			return nil, errors.New("jogo desconhecido")
		}
		if slices.Contains(n.games, &r.m.defs[i]) {
			return nil, errors.New("cada jogo entra uma vez só")
		}
		n.games = append(n.games, &r.m.defs[i])
	}
	return n, nil
}

// partyStartLocked: a partida d comecou. Jogo fora da vez e avulso: nao conta.
func (r *Room) partyStartLocked(d *Def) {
	if r.party != nil && r.party.done {
		r.party = nil
	}
	if n := r.party; n != nil {
		n.on, n.gain = n.games[n.at] == d, nil
	}
}

// partyFinishLocked soma a colocacao de cada um, se a partida era a do jogo da vez.
func (r *Room) partyFinishLocked() {
	n := r.party
	if n == nil || !n.on {
		return
	}
	n.gain = map[string]int{}
	for _, p := range r.players {
		place := 0
		for _, x := range r.players {
			if x.Score > p.Score {
				place++
			}
		}
		if p.Score > 0 && place < len(partyPoints) {
			n.gain[partyKey(p)] = partyPoints[place]
			n.sum[partyKey(p)] += partyPoints[place]
		}
	}
	r.partyNextLocked()
}

func (r *Room) partyNextLocked() {
	r.party.on = false
	r.party.at++
	if r.party.at == len(r.party.games) {
		r.partyDoneLocked()
	}
}

// partyDoneLocked fecha a noite; sem nenhum ponto, nao ha o que mostrar.
func (r *Room) partyDoneLocked() {
	if len(r.party.sum) == 0 {
		r.party = nil
		return
	}
	r.party.done = true
}

type partyGame struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type partyRow struct {
	ID     string `json:"id"`
	Points int    `json:"points"`
	Gain   int    `json:"gain,omitempty"`
}

type partyView struct {
	Games []partyGame `json:"games"`
	At    int         `json:"at"`
	On    bool        `json:"on,omitempty"`
	Done  bool        `json:"done,omitempty"`
	Table []partyRow  `json:"table"` // quem esta na sala, em ordem de chegada
}

func (r *Room) partyViewLocked() *partyView {
	n := r.party
	if n == nil {
		return nil
	}
	v := &partyView{At: n.at, On: n.on, Done: n.done}
	for _, d := range n.games {
		v.Games = append(v.Games, partyGame{d.ID, d.Name})
	}
	for _, p := range r.players {
		v.Table = append(v.Table, partyRow{p.ID, n.sum[partyKey(p)], n.gain[partyKey(p)]})
	}
	return v
}
