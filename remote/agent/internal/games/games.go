// Package games: salas de jogos em familia (issue #17). O projetor e o tabuleiro
// (/tv) e cada celular e o controle.
//
// As salas vivem so na memoria; o placar da familia fica em games.json. Nada roda
// sem uma sala aberta: o unico relogio e o da rodada em andamento.
package games

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	maxRooms   = 4
	MaxPlayers = 12
	maxScreens = 4                // teloes por sala
	emptyFor   = 10 * time.Minute // sala sem ninguem por este tempo e fechada
)

var (
	ErrNoRoom    = errors.New("sala não encontrada; confira o código")
	ErrFull      = errors.New("a sala está cheia")
	ErrBadNick   = errors.New("apelido: de 1 a 16 letras ou números")
	ErrNickTaken = errors.New("já tem alguém com esse apelido na sala")
	ErrTooMany   = errors.New("já existem salas demais abertas; encerre uma")
)

// Game sao as regras de um jogo. A sala chama tudo com a trava dela segurada,
// entao um jogo nunca precisa de sincronizacao propria.
type Game interface {
	Start(r *Room)
	// Act trata uma jogada; o erro volta so para quem jogou.
	Act(r *Room, p *Player, kind string, data json.RawMessage) error
	// Timeout e chamado quando o tempo pedido com r.Timer acaba.
	Timeout(r *Room)
	// View e o que p enxerga; p nil = telao (nunca devolver segredos ali).
	View(r *Room, p *Player) any
	// Left avisa que p saiu da sala no meio da partida (ja fora de r.Players).
	Left(r *Room, p *Player)
}

// Def descreve um jogo do catalogo.
type Def struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
	Min   int    `json:"min"` // jogadores para comecar
	// Setup (#104): modos aceitos, regras, exemplos e as opcoes com padroes.
	Setup
	// New valida as opcoes vindas do celular e cria a partida.
	New func(options json.RawMessage) (Game, error) `json:"-"`
}

// Manager guarda as salas abertas e o placar.
type Manager struct {
	Scores *Scores
	// Seen: palavras ja sorteadas pela familia (nao repetir entre partidas).
	Seen *Seen
	// LocalMedia (opcional) aceita a midia mandada do aparelho de alguem (#113).
	LocalMedia func(kind, u string) bool

	defs  []Def
	now   func() time.Time
	after func(time.Duration, func()) (stop func())
	mu    sync.Mutex
	rooms map[string]*Room
}

// New cria o gerenciador. path e o games.json ("" = so memoria).
func New(path string, now func() time.Time, defs []Def) *Manager {
	return &Manager{
		Scores: loadScores(path), Seen: loadSeen(seenPath(path)), defs: defs, now: now, rooms: map[string]*Room{},
		after: func(d time.Duration, f func()) func() { t := time.AfterFunc(d, f); return func() { t.Stop() } },
	}
}

// Defs devolve o catalogo.
func (m *Manager) Defs() []Def { return m.defs }

// Create abre uma sala com user como anfitriao. Quem ja tem uma sala volta para ela.
func (m *Manager) Create(user string) (*Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.rooms {
		if r.owner == user {
			return r, nil
		}
	}
	if len(m.rooms) >= maxRooms {
		return nil, ErrTooMany
	}
	code := newCode()
	for m.rooms[code] != nil {
		code = newCode()
	}
	r := &Room{Code: code, m: m, owner: user, created: m.now(), phase: lobby, tokens: map[string]*Player{}}
	r.mu.Lock()
	r.host = r.addLocked(user, false)
	r.watchEmptyLocked()
	r.mu.Unlock()
	m.rooms[code] = r
	return r, nil
}

// Room acha uma sala pelo codigo (sem diferenciar maiusculas).
func (m *Manager) Room(code string) (*Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r := m.rooms[strings.ToUpper(strings.TrimSpace(code))]; r != nil {
		return r, nil
	}
	return nil, ErrNoRoom
}

// RoomInfo resume uma sala para a lista do painel.
type RoomInfo struct {
	Code    string `json:"code"`
	Host    string `json:"host"`
	Players int    `json:"players"`
	Game    string `json:"game,omitempty"`
}

// List devolve as salas abertas, a mais nova primeiro.
func (m *Manager) List() []RoomInfo {
	m.mu.Lock()
	rs := make([]*Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		rs = append(rs, r)
	}
	m.mu.Unlock()
	slices.SortFunc(rs, func(a, b *Room) int { return b.created.Compare(a.created) })
	out := make([]RoomInfo, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.info())
	}
	return out
}

func (m *Manager) remove(r *Room) {
	m.mu.Lock()
	delete(m.rooms, r.Code)
	m.mu.Unlock()
}

// newCode sorteia 4 letras sem as que se confundem na tela (I, L, O, Q).
func newCode() string {
	const abc = "ABCDEFGHJKMNPRSTUVWXYZ"
	b := make([]byte, 4)
	for i := range b {
		b[i] = abc[pick(len(abc))]
	}
	return string(b)
}

// pick sorteia um numero de 0 a n-1.
func pick(n int) int {
	v, _ := rand.Int(rand.Reader, big.NewInt(int64(n)))
	return int(v.Int64())
}

func newToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func seenPath(path string) string {
	if path == "" {
		return ""
	}
	return strings.TrimSuffix(path, ".json") + "-palavras.bin"
}
