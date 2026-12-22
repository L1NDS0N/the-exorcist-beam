package games

import (
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Mestre de jogo com IA: uma aventura curta em capitulos. A IA configurada no
// navegador do anfitriao narra (a chave nunca sai de la, como no modo IA da #68): o
// navegador dele le a cena e devolve a narracao com "narrate". Os jogadores escolhem
// uma das opcoes ou escrevem a propria acao no celular; o telao mostra a historia.
// O mestre da ate 3 pontos por acao criativa. Sem IA, o anfitriao narra a mao, e se
// ninguem narrar a tempo entra um narrador de reserva para a historia nao travar.

const (
	mgNarrate  = 75 * time.Second // espera pela narracao
	mgEpilogue = 25 * time.Second // ultima cena na tela antes do placar
	mgMaxPts   = 3
	mgStory    = 8 // paragrafos guardados
)

var mgThemes = map[string]string{
	"castelo":  "um castelo mal-assombrado",
	"espaco":   "uma nave perdida no espaço",
	"piratas":  "um navio pirata atrás de um tesouro",
	"floresta": "uma floresta encantada",
	"cidade":   "uma cidade onde os brinquedos ganharam vida",
}

type mgOptions struct {
	Theme    string `json:"theme"`
	Chapters int    `json:"chapters"`
	Seconds  int    `json:"seconds"` // para escolher a acao
}

type mgAction struct {
	Who  string `json:"who"`
	Text string `json:"text"`
	Pts  int    `json:"pts,omitempty"`
}

type mestre struct {
	opt     mgOptions
	phase   string // narrate | act | epilogue
	chapter int    // 1..Chapters
	story   []string
	options []string
	acts    map[string]string
	last    []mgAction // acoes do capitulo anterior (com os pontos dados)
	backup  int        // quantas vezes o narrador de reserva entrou
}

func mestreDef() Def {
	return Def{ID: "mestre", Name: "Mestre de jogo com IA", Min: 1,
		About: "A IA do anfitrião narra uma aventura curta e cada um decide o que fazer pelo celular.",
		New: func(raw json.RawMessage) (Game, error) {
			o := mgOptions{Theme: "castelo", Chapters: 4, Seconds: 60}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if _, ok := mgThemes[o.Theme]; !ok {
				return nil, errors.New("tema desconhecido")
			}
			o.Chapters, o.Seconds = min(max(o.Chapters, 2), 6), min(max(o.Seconds, 20), 120)
			return &mestre{opt: o}, nil
		}}
}

func (g *mestre) Start(r *Room) {
	g.chapter, g.phase, g.acts = 1, "narrate", map[string]string{}
	r.Timer(mgNarrate)
}

func (g *mestre) final() bool { return g.chapter > g.opt.Chapters }

// narration e o que o navegador do anfitriao manda.
type mgNarration struct {
	Text    string         `json:"text"`
	Options []string       `json:"options"`
	Points  map[string]int `json:"points"`
}

func (g *mestre) apply(r *Room, n mgNarration) error {
	text := tidy(n.Text, 700)
	if len([]rune(text)) < 10 {
		return errors.New("a narração está curta demais")
	}
	var opts []string
	for _, o := range n.Options {
		if o = tidy(o, 70); o != "" && !slices.Contains(opts, o) && len(opts) < 4 {
			opts = append(opts, o)
		}
	}
	if !g.final() && len(opts) < 2 {
		return errors.New("mande de 2 a 4 opções de ação")
	}
	for i := range g.last {
		a := &g.last[i]
		if pts := min(max(n.Points[a.Who], 0), mgMaxPts); pts > 0 {
			if p := r.byID(a.Who); p != nil {
				p.Score += pts
				a.Pts = pts
			}
		}
	}
	g.story = append(g.story, text)
	if len(g.story) > mgStory {
		g.story = g.story[len(g.story)-mgStory:]
	}
	if g.final() {
		g.phase, g.options = "epilogue", nil
		r.Timer(mgEpilogue)
		return nil
	}
	g.phase, g.options, g.acts = "act", opts, map[string]string{}
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	return nil
}

// endChapter fecha as acoes do capitulo e pede a proxima narracao.
func (g *mestre) endChapter(r *Room) {
	g.last = nil
	for _, p := range r.Players() {
		if a, ok := g.acts[p.ID]; ok {
			g.last = append(g.last, mgAction{Who: p.ID, Text: a})
		}
	}
	g.chapter++
	g.phase, g.options = "narrate", nil
	r.Timer(mgNarrate)
}

// backupNarration: ninguem narrou a tempo; a historia segue sem pontos.
func (g *mestre) backupNarration(r *Room) {
	g.backup++
	g.last = nil // sem mestre, sem pontos
	if g.final() {
		_ = g.apply(r, mgNarration{Text: "E assim, entre sustos e risadas, o grupo encontrou o caminho de casa. Fim da aventura!"})
		return
	}
	scenes := []string{
		"Uma porta range sozinha e um vento frio apaga as velas. No escuro, alguma coisa se mexe.",
		"Vocês encontram um mapa rasgado no chão. Metade aponta para cima, metade para baixo.",
		"Um barulho de passos ecoa atrás do grupo, mas quando olham, não há ninguém.",
		"Uma voz baixinha pede ajuda de dentro de um baú trancado.",
	}
	_ = g.apply(r, mgNarration{Text: scenes[(g.chapter+g.backup)%len(scenes)],
		Options: []string{"Avançar com cuidado", "Investigar o barulho", "Chamar quem está aí", "Correr!"}})
}

func (g *mestre) Timeout(r *Room) {
	switch g.phase {
	case "narrate":
		g.backupNarration(r)
	case "act":
		g.endChapter(r)
	case "epilogue":
		r.Finish()
	}
}

func (g *mestre) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	switch kind {
	case "narrate":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "narrate" {
			return errors.New("não é hora de narrar")
		}
		var n mgNarration
		if json.Unmarshal(data, &n) != nil {
			return errors.New("narração inválida")
		}
		return g.apply(r, n)
	case "action":
		if p.AI {
			return errors.New("a IA é a mestra, não joga")
		}
		if g.phase != "act" {
			return errors.New("espere o mestre terminar de narrar")
		}
		var a struct {
			Choice *int   `json:"choice"`
			Text   string `json:"text"`
		}
		if json.Unmarshal(data, &a) != nil {
			return errors.New("ação inválida")
		}
		text := tidy(a.Text, 120)
		if a.Choice != nil {
			if *a.Choice < 0 || *a.Choice >= len(g.options) {
				return errors.New("opção inválida")
			}
			text = g.options[*a.Choice]
		}
		if text == "" {
			return errors.New("escolha ou escreva uma ação")
		}
		g.acts[p.ID] = text
		if !slices.ContainsFunc(r.Players(), func(x *Player) bool { _, ok := g.acts[x.ID]; return !ok && !x.AI }) {
			g.endChapter(r)
		}
		return nil
	case "skip": // anfitriao encerra a espera
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase == "act" {
			g.endChapter(r)
		}
		return nil
	}
	return errors.New("jogada inválida")
}

func (g *mestre) Left(r *Room, p *Player) {
	delete(g.acts, p.ID)
	if len(r.Players()) == 0 {
		return
	}
	if g.phase == "act" && !slices.ContainsFunc(r.Players(), func(x *Player) bool { _, ok := g.acts[x.ID]; return !ok && !x.AI }) {
		g.endChapter(r)
	}
}

type mgView struct {
	Phase    string     `json:"phase"`
	Theme    string     `json:"theme"`
	Setting  string     `json:"setting"`
	Chapter  int        `json:"chapter"`
	Chapters int        `json:"chapters"`
	Story    []string   `json:"story"`
	Options  []string   `json:"options,omitempty"`
	Acts     []mgAction `json:"acts,omitempty"`  // acoes deste capitulo (abertas: nada secreto)
	Last     []mgAction `json:"last,omitempty"`  // acoes que o mestre esta narrando
	Final    bool       `json:"final,omitempty"` // a proxima narracao encerra a historia
}

func (g *mestre) View(r *Room, _ *Player) any {
	v := mgView{Phase: g.phase, Theme: g.opt.Theme, Setting: mgThemes[g.opt.Theme], Chapter: min(g.chapter, g.opt.Chapters),
		Chapters: g.opt.Chapters, Story: g.story, Options: g.options, Last: g.last, Final: g.final()}
	for _, p := range r.Players() {
		if a, ok := g.acts[p.ID]; ok {
			v.Acts = append(v.Acts, mgAction{Who: p.ID, Text: a})
		}
	}
	return v
}
