package games

import (
	"cmp"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

const (
	lobby   = "lobby"   // esperando jogadores
	playing = "playing" // partida em andamento
	over    = "over"    // resultado na tela

	msgsPerSecond = 15 // por jogador
)

var nickRe = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ._-]{0,15}$`)

// Player e alguem na sala. Convidados entram so com apelido.
type Player struct {
	ID    string
	Name  string
	Guest bool
	Score int    // pontos da partida atual
	Nick  string // como quer ser chamado nos jogos ("" = Name); o ranking segue pelo Name
	// Picture e a foto (Google ou perfil) mostrada no telao; "" = emoji.
	Picture string
	// Again: no fim da partida, pediu "jogar de novo".
	Again bool

	// AI: a IA do anfitriao (#68). Nao tem conexao propria: joga pelo navegador dele.
	AI bool
	// Muted: o anfitriao silenciou (sem chat nem reacoes).
	Muted bool
	// Manual: sem celular (#104), cadastrado pelo anfitriao. Emoji/Color: a cara dele.
	// Holder: id do celular que joga por ele ("" = anfitriao). Acts: o jogo atual deixa
	// esse celular jogar por ele (senao o anfitriao marca os pontos).
	Manual bool
	Emoji  string
	Color  string
	Holder string
	Acts   bool

	peers  []*hub.Peer // uma por aba aberta
	msgs   []time.Time
	chats  []time.Time
	reacts []time.Time
}

func (p *Player) online() bool { return len(p.peers) > 0 || p.AI || p.Manual && p.Acts }

// Shown e o nome que aparece nas telas: o apelido de jogo, se houver.
func (p *Player) Shown() string {
	if p.Nick != "" {
		return p.Nick
	}
	return p.Name
}

// Owner e o usuario que abriu a sala.
func (r *Room) Owner() string { return r.owner }

// setNickLocked troca (ou limpa, com "") o apelido de jogo de p.
func (r *Room) setNickLocked(p *Player, raw json.RawMessage) error {
	var nick string
	_ = json.Unmarshal(raw, &nick)
	nick = strings.Join(strings.Fields(nick), " ")
	if nick == "" || nick == p.Name {
		p.Nick = ""
		return nil
	}
	if !nickRe.MatchString(nick) {
		return ErrBadNick
	}
	for _, x := range r.players {
		if x != p && (strings.EqualFold(x.Shown(), nick) || strings.EqualFold(x.Name, nick)) {
			return ErrNickTaken
		}
	}
	p.Nick = nick
	return nil
}

// Room e uma sala: jogadores, teloes e a partida em andamento.
type Room struct {
	Code string

	m       *Manager
	owner   string // usuario que abriu
	created time.Time

	mu       sync.Mutex
	closed   bool
	seq      int
	phase    string
	host     *Player
	players  []*Player
	tokens   map[string]*Player // cookie de convidado -> jogador
	screens  []*hub.Peer        // teloes
	def      *Def
	game     Game
	winners  []string
	deadline time.Time
	stop     func() // relogio da rodada
	timerGen int
	stopIdle func() // relogio da sala vazia
	drawn    map[string]bool
	// streak: vitorias seguidas de cada jogador nesta sala (atravessa jogos).
	streak map[string]int
	// night: placar da noite por jogo (id do jogo -> id do jogador).
	night map[string]map[string]*NightRank
	// chat: as ultimas mensagens da sala (aparecem no telao).
	chat   []ChatLine
	chatID int
	// aiMood: personalidade da IA (zoeira | narrador | dificil).
	aiMood string
	// memo: lembrancas dos jogos entre partidas da sala (ex.: quem ja foi mestre).
	memo map[string][]string
	// party: a Noite de Jogos em andamento (nil = nenhuma).
	party *party
}

// Memo devolve o que um jogo guardou nesta sala em partidas anteriores.
func (r *Room) Memo(key string) []string { return r.memo[key] }

// SetMemo guarda algo para as proximas partidas da sala (so na memoria).
func (r *Room) SetMemo(key string, v []string) {
	if r.memo == nil {
		r.memo = map[string][]string{}
	}
	r.memo[key] = v
}

// NightRank e a linha de alguem no ranking de um jogo nesta sala.
type NightRank struct {
	ID     string `json:"id"`
	Wins   int    `json:"wins"`
	Points int    `json:"points"`
}

// SetPicture troca a foto que aparece no telao.
func (r *Room) SetPicture(p *Player, pic string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p.Picture != pic {
		p.Picture = pic
		r.pushLocked()
	}
}

// Streak devolve as vitorias seguidas de p nesta sala.
func (r *Room) Streak(p *Player) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.streak[p.ID]
}

// ---- usado pelas regras dos jogos (com a trava segurada) ----

// Players devolve quem esta na sala, em ordem de chegada (a ordem do rodizio).
func (r *Room) Players() []*Player { return r.players }

// Timer (re)inicia o relogio unico da rodada; ao acabar, chama Game.Timeout.
func (r *Room) Timer(d time.Duration) {
	r.StopTimer()
	gen := r.timerGen
	r.deadline = r.m.now().Add(d)
	r.stop = r.m.after(d, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.closed || r.phase != playing || gen != r.timerGen {
			return
		}
		r.deadline = time.Time{}
		r.game.Timeout(r)
		r.pushLocked()
	})
}

// StopTimer para o relogio.
func (r *Room) StopTimer() {
	r.timerGen++
	r.deadline = time.Time{}
	if r.stop != nil {
		r.stop()
		r.stop = nil
	}
}

// cardKeys: a palavra e suas variantes, normalizadas (sem acento, caixa ou hifen).
// Duas cartas que dividem uma chave sao a mesma resposta.
func cardKeys(c card) []string {
	keys := []string{fold(c.Word)}
	for _, a := range c.Alt {
		if k := fold(a); k != "" && !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	return keys
}

// Draw sorteia uma carta "do saco": sem reposicao dentro da sala (nem variante de
// uma que ja saiu); quando o saco esvazia, ele e reabastecido. Entre partidas e
// reinicios, a familia nao ve de novo nada dos ~80% mais recentes do baralho
// (categoria) da carta. maxLevel > 0 limita a dificuldade (rampa do "misto"), se der.
func (r *Room) Draw(pool []card) card { return r.DrawUpTo(pool, 0) }

// DrawUpTo e o Draw com teto de dificuldade (1 a 3; 0 = sem teto).
func (r *Room) DrawUpTo(pool []card, maxLevel int) card {
	if r.drawn == nil {
		r.drawn = map[string]bool{}
	}
	used := func(c card) bool { return slices.ContainsFunc(cardKeys(c), func(k string) bool { return r.drawn[k] }) }
	left := slices.DeleteFunc(slices.Clone(pool), used)
	if len(left) == 0 { // saco vazio: reabastece
		for _, c := range pool {
			for _, k := range cardKeys(c) {
				delete(r.drawn, k)
			}
		}
		left = slices.Clone(pool)
	}
	if maxLevel > 0 {
		if easy := slices.DeleteFunc(slices.Clone(left), func(c card) bool { return c.Level > maxLevel }); len(easy) > 0 {
			left = easy
		}
	}
	size := map[string]int{}
	for _, c := range pool {
		size[c.Theme]++
	}
	if fresh := slices.DeleteFunc(slices.Clone(left), func(c card) bool {
		return r.seen().Recent(c.Theme, c.Word, seenWin(size[c.Theme]))
	}); len(fresh) > 0 {
		left = fresh
	}
	c := left[pick(len(left))]
	// Marca a carta e as do monte que dividem resposta com ela (variantes).
	ck := cardKeys(c)
	for _, x := range pool {
		if xk := cardKeys(x); slices.ContainsFunc(xk, func(k string) bool { return slices.Contains(ck, k) }) {
			for _, k := range xk {
				r.drawn[k] = true
			}
		}
	}
	r.seen().Add(c.Theme, c.Word)
	return c
}

// rampLevel: no "misto", a dificuldade sobe ao longo da partida (fácil, médio, difícil).
func rampLevel(level string, done, total int) int {
	if level != "" || total <= 0 {
		return 0
	}
	return min(3, 1+3*done/total)
}

// Finish encerra a partida: maior pontuacao vence (empate = todos) e vai para o placar.
func (r *Room) Finish() {
	r.StopTimer()
	r.phase, r.winners = over, nil
	best := 1 // ninguem vence com zero
	for _, p := range r.players {
		best = max(best, p.Score)
	}
	var res []Result
	if r.streak == nil {
		r.streak = map[string]int{}
	}
	if r.night == nil {
		r.night = map[string]map[string]*NightRank{}
	}
	night := r.night[r.def.ID]
	if night == nil {
		night = map[string]*NightRank{}
		r.night[r.def.ID] = night
	}
	for _, p := range r.players {
		p.Again = false
		won := p.Score == best
		n := night[p.ID]
		if n == nil {
			n = &NightRank{ID: p.ID}
			night[p.ID] = n
		}
		n.Points += p.Score
		if won {
			r.winners = append(r.winners, p.ID)
			r.streak[p.ID]++
			n.Wins++
		} else {
			r.streak[p.ID] = 0
		}
		res = append(res, Result{Game: r.def.ID, Name: p.Name, Guest: p.Guest, Points: p.Score, Won: won})
	}
	r.partyFinishLocked()
	r.m.Scores.Add(r.m.now(), res)
}

// ---- entrada e saida ----

func (r *Room) addLocked(name string, guest bool) *Player {
	r.seq++
	p := &Player{ID: "p" + strconv.Itoa(r.seq), Name: name, Guest: guest}
	r.players = append(r.players, p)
	return p
}

// JoinUser poe um usuario logado na sala (ou o reencontra).
func (r *Room) JoinUser(name string) (*Player, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.players {
		if !p.Guest && p.Name == name {
			return p, nil
		}
	}
	if r.closed {
		return nil, ErrNoRoom
	}
	if len(r.players) >= MaxPlayers {
		return nil, ErrFull
	}
	p := r.addLocked(name, false)
	r.pushLocked()
	return p, nil
}

// JoinGuest cria um convidado e devolve o segredo que o identifica (vai no cookie).
func (r *Room) JoinGuest(nick string) (string, error) {
	nick = strings.Join(strings.Fields(nick), " ")
	if !nickRe.MatchString(nick) {
		return "", ErrBadNick
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return "", ErrNoRoom
	}
	if len(r.players) >= MaxPlayers {
		return "", ErrFull
	}
	for _, p := range r.players {
		if strings.EqualFold(p.Name, nick) || strings.EqualFold(p.Shown(), nick) {
			return "", ErrNickTaken
		}
	}
	tok := newToken()
	r.tokens[tok] = r.addLocked(nick, true)
	r.pushLocked()
	return tok, nil
}

// Guest acha o convidado dono do segredo.
func (r *Room) Guest(token string) *Player {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.tokens[token]
}

// Attach liga uma conexao ao jogador p (nil = telao). false = conexoes demais.
func (r *Room) Attach(p *Player, c *hub.Peer) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.closed || p != nil && !slices.Contains(r.players, p):
		return false
	case p == nil && len(r.screens) >= maxScreens, p != nil && len(p.peers) >= 4:
		return false
	case p == nil:
		r.screens = append(r.screens, c)
	default:
		p.peers = append(p.peers, c)
	}
	r.watchEmptyLocked()
	r.pushLocked()
	return true
}

// Detach desliga a conexao; o jogador continua na sala e pode voltar.
func (r *Room) Detach(p *Player, c *hub.Peer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	is := func(x *hub.Peer) bool { return x == c }
	if p == nil {
		r.screens = slices.DeleteFunc(r.screens, is)
	} else {
		p.peers = slices.DeleteFunc(p.peers, is)
	}
	r.watchEmptyLocked()
	r.pushLocked()
}

// Alive diz se a conexao de p ainda faz sentido (sala aberta e jogador dentro).
func (r *Room) Alive(p *Player) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return !r.closed && (p == nil || slices.Contains(r.players, p))
}

func (r *Room) emptyLocked() bool {
	return len(r.screens) == 0 && !slices.ContainsFunc(r.players, func(p *Player) bool { return len(p.peers) > 0 })
}

// watchEmptyLocked fecha a sala se ela ficar vazia por emptyFor.
func (r *Room) watchEmptyLocked() {
	if r.stopIdle != nil {
		r.stopIdle()
		r.stopIdle = nil
	}
	if r.closed || !r.emptyLocked() {
		return
	}
	r.stopIdle = r.m.after(emptyFor, func() {
		r.mu.Lock()
		empty := r.emptyLocked()
		r.mu.Unlock()
		if empty {
			r.Close()
		}
	})
}

// Close encerra a sala para todos.
func (r *Room) Close() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	r.StopTimer()
	if r.stopIdle != nil {
		r.stopIdle()
	}
	for _, c := range r.peersLocked() {
		c.SendJSON(map[string]string{"type": "closed", "text": "A sala foi encerrada."})
	}
	r.mu.Unlock()
	r.m.remove(r)
}

func (r *Room) peersLocked() []*hub.Peer {
	out := slices.Clone(r.screens)
	for _, p := range r.players {
		out = append(out, p.peers...)
	}
	return out
}

func (r *Room) removeLocked(p *Player) {
	r.players = slices.DeleteFunc(r.players, func(x *Player) bool { return x == p })
	for t, x := range r.tokens {
		if x == p {
			delete(r.tokens, t)
		}
	}
	for _, c := range p.peers {
		c.SendJSON(map[string]string{"type": "closed", "text": "Você saiu da sala."})
	}
	if r.host == p && len(r.players) > 0 { // passa a sala adiante: de preferencia, a quem tem conta
		r.host = r.players[0]
		if i := slices.IndexFunc(r.players, func(x *Player) bool { return !x.AI && !x.Manual }); i >= 0 {
			r.host = r.players[i]
		}
		if i := slices.IndexFunc(r.players, func(x *Player) bool { return !x.Guest && !x.Manual }); i >= 0 {
			r.host = r.players[i]
		}
	}
	if r.phase == playing {
		r.game.Left(r, p)
	}
}

// controls: o anfitriao manda; se ele caiu, qualquer pessoa com conta assume.
func (r *Room) controls(p *Player) bool {
	return p == r.host || !p.Guest && !r.host.online()
}

// ---- mensagens do celular ----

type message struct {
	Type    string          `json:"type"` // start | lobby | end | leave | kick | act | nick | again | chat | react | mute | ai | as_ai | manual | seat | as | adjust | party
	Game    string          `json:"game"`
	Options json.RawMessage `json:"options"`
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	Data    json.RawMessage `json:"data"`
	Text    string          `json:"text"`
	URL     string          `json:"url"`
	Label   string          `json:"label"`
}

var errHostOnly = errors.New("só o anfitrião pode fazer isso")

// Handle trata uma mensagem de p. Erros voltam so para a conexao que mandou.
func (r *Room) Handle(p *Player, c *hub.Peer, raw []byte) {
	var m message
	if json.Unmarshal(raw, &m) != nil {
		return
	}
	r.mu.Lock()
	if r.closed || !slices.Contains(r.players, p) {
		r.mu.Unlock()
		return
	}
	now := r.m.now()
	p.msgs = slices.DeleteFunc(p.msgs, func(t time.Time) bool { return now.Sub(t) >= time.Second })
	if len(p.msgs) >= msgsPerSecond {
		r.mu.Unlock()
		return
	}
	p.msgs = append(p.msgs, now)
	end := false
	err := func() error {
		if !slices.Contains([]string{"act", "leave", "nick", "again", "chat", "react", "as"}, m.Type) && !r.controls(p) {
			return errHostOnly
		}
		switch m.Type {
		case "start":
			return r.startLocked(m.Game, m.Options)
		case "lobby":
			r.StopTimer()
			r.phase, r.game, r.def = lobby, nil, nil
		case "end":
			end = true
		case "leave":
			r.removeLocked(p)
			end = len(r.players) == 0
		case "kick":
			i := slices.IndexFunc(r.players, func(x *Player) bool { return x.ID == m.ID && x != p })
			if i < 0 {
				return errors.New("essa pessoa já saiu")
			}
			r.removeLocked(r.players[i])
		case "nick":
			return r.setNickLocked(p, m.Data)
		case "again":
			if r.phase == over {
				p.Again = !p.Again
			}
		case "act":
			if r.phase != playing {
				return nil // jogada atrasada: a partida ja acabou
			}
			return r.game.Act(r, p, m.Kind, m.Data)
		case "manual":
			return r.manualLocked(m.Data)
		case "seat":
			return r.seatLocked(m.ID, m.Data)
		case "as":
			return r.asLocked(p, m.ID, m.Kind, m.Data)
		case "adjust":
			return r.adjustLocked(p, m.ID, m.Data)
		case "chat":
			return r.chatLocked(p, m.Text)
		case "react":
			return r.reactLocked(p, m.Kind, m.URL, m.Label)
		case "party":
			return r.partyLocked(m.Kind, m.Data)
		case "mute":
			return r.muteLocked(p, m.ID)
		case "ai":
			return r.aiLocked(m.Data)
		case "as_ai": // erro da IA volta so para o navegador que joga por ela, sem aviso na tela
			if err := r.asAILocked(m.Data); err != nil {
				c.SendJSON(map[string]string{"type": "aiError", "text": err.Error()})
			}

		}
		return nil
	}()
	if err != nil {
		c.SendJSON(map[string]string{"type": "error", "text": err.Error()})
	} else if !end {
		r.watchEmptyLocked()
		r.pushLocked()
	}
	r.mu.Unlock()
	if end {
		r.Close()
	}
}

func (r *Room) startLocked(id string, options json.RawMessage) error {
	i := slices.IndexFunc(r.m.defs, func(d Def) bool { return d.ID == id })
	if i < 0 {
		return errors.New("jogo desconhecido")
	}
	if r.phase == playing {
		return errors.New("já tem uma partida em andamento")
	}
	d := &r.m.defs[i]
	if len(r.players) < d.Min {
		return errors.New(d.Name + " precisa de pelo menos " + strconv.Itoa(d.Min) + " jogadores")
	}
	if d.Max > 0 && len(r.players) > d.Max {
		return errors.New(d.Name + " aceita até " + strconv.Itoa(d.Max) + " jogadores")
	}
	if err := r.checkModesLocked(d); err != nil {
		return err
	}
	g, err := d.New(options)
	if err != nil {
		return err
	}
	if c, ok := g.(interface{ Check(players int) error }); ok { // limites que dependem das opcoes
		if err := c.Check(len(r.players)); err != nil {
			return err
		}
	}
	for _, p := range r.players {
		p.Score, p.Again = 0, false
		p.Acts = p.Manual && d.HasMode(ModeShared)
	}
	r.def, r.game, r.phase, r.winners = d, g, playing, nil
	r.partyStartLocked(d)
	g.Start(r)
	return nil
}

// ---- estado enviado a cada tela ----

type playerView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Guest  bool   `json:"guest"`
	Online bool   `json:"online"`
	Score  int    `json:"score"`
	// Picture: foto para o telao ("" = emoji). Streak: vitorias seguidas na sala.
	Picture string `json:"picture,omitempty"`
	Streak  int    `json:"streak,omitempty"`
	Again   bool   `json:"again,omitempty"`
	AI      bool   `json:"ai,omitempty"`
	Muted   bool   `json:"muted,omitempty"`
	Manual  bool   `json:"manual,omitempty"`
	Emoji   string `json:"emoji,omitempty"`
	Color   string `json:"color,omitempty"`
	Holder  string `json:"holder,omitempty"`
}

type snapshot struct {
	Type     string       `json:"type"`
	Code     string       `json:"code"`
	Phase    string       `json:"phase"`
	Host     string       `json:"host"`
	You      string       `json:"you,omitempty"` // vazio = telao
	Control  bool         `json:"control"`
	Players  []playerView `json:"players"`
	Game     *Def         `json:"game,omitempty"`
	Winners  []string     `json:"winners,omitempty"`
	Now      int64        `json:"now"`                // relogio do projetor (ms)
	Deadline int64        `json:"deadline,omitempty"` // fim da contagem (ms)
	View     any          `json:"view,omitempty"`     // estado do jogo, sob medida para quem ve
	Games    []Def        `json:"games,omitempty"`    // fora da partida
	Ranking  []Rank       `json:"ranking,omitempty"`  // fora da partida
	// Night: ranking do jogo atual nesta sala (so no fim da partida).
	Night []NightRank `json:"night,omitempty"`
	// Chat: as ultimas mensagens da sala. AIMood: personalidade da IA ("" = sem IA).
	Chat   []ChatLine `json:"chat,omitempty"`
	AIMood string     `json:"aiMood,omitempty"`
	// AIView: o que a IA ve do jogo; so vai ao anfitriao, cujo navegador joga por ela.
	AIView any    `json:"aiView,omitempty"`
	AIID   string `json:"aiId,omitempty"`
	// Seats: jogadores sem celular por quem este celular joga agora (celular revezando).
	Seats []seatView `json:"seats,omitempty"`
	// Party: a Noite de Jogos (classificacao geral e jogo da vez).
	Party *partyView `json:"party,omitempty"`
}

func (r *Room) snapshotLocked(p *Player) snapshot {
	s := snapshot{Type: "room", Code: r.Code, Phase: r.phase, Game: r.def, Winners: r.winners, Now: r.m.now().UnixMilli()}
	if r.host != nil {
		s.Host = r.host.ID
	}
	if p != nil {
		s.You, s.Control = p.ID, r.controls(p)
	}
	for _, x := range r.players {
		s.Players = append(s.Players, playerView{x.ID, x.Shown(), x.Guest, x.online(), x.Score, x.Picture, r.streak[x.ID], x.Again, x.AI, x.Muted, x.Manual, x.Emoji, x.Color, x.Holder})
	}
	s.Chat, s.Party = r.chat, r.partyViewLocked()
	if ai := r.aiPlayerLocked(); ai != nil {
		s.AIMood, s.AIID = r.aiMood, ai.ID
		if p != nil && p == r.host && r.game != nil {
			s.AIView = r.game.View(r, ai)
		}
	}

	if h, ok := r.game.(secretClock); !r.deadline.IsZero() && !(ok && h.SecretClock()) {
		s.Deadline = r.deadline.UnixMilli()
	}
	if r.game != nil {
		s.View = r.game.View(r, p)
		s.Seats = r.seatsLocked(p)
	}
	if r.phase != playing {
		s.Games, s.Ranking = r.m.defs, r.m.Scores.Top(8)
	}
	if r.phase == over && r.def != nil {
		for _, n := range r.night[r.def.ID] {
			if r.byID(n.ID) != nil {
				s.Night = append(s.Night, *n)
			}
		}
		slices.SortFunc(s.Night, func(a, b NightRank) int {
			return cmp.Or(cmp.Compare(b.Wins, a.Wins), cmp.Compare(b.Points, a.Points), strings.Compare(a.ID, b.ID))
		})
	}
	return s
}

// secretClock: jogo cujo relogio nao vai aos celulares (pavio secreto da batata).
type secretClock interface{ SecretClock() bool }

// pushLocked manda o estado inteiro a todos: simples, e quem reconecta ja volta em dia.
func (r *Room) pushLocked() {
	if r.closed {
		return
	}
	for _, p := range r.players {
		if !p.online() {
			continue
		}
		b, _ := json.Marshal(r.snapshotLocked(p))
		for _, c := range p.peers {
			c.Send(b)
		}
	}
	if len(r.screens) > 0 {
		b, _ := json.Marshal(r.snapshotLocked(nil))
		for _, c := range r.screens {
			c.Send(b)
		}
	}
}

func (r *Room) info() RoomInfo {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := RoomInfo{Code: r.Code, Host: r.owner, Players: len(r.players)}
	if r.phase == playing {
		i.Game = r.def.Name
	}
	return i
}

// byID acha um jogador da sala pelo id (nil = ja saiu).
func (r *Room) byID(id string) *Player {
	for _, p := range r.players {
		if p.ID == id {
			return p
		}
	}
	return nil
}
