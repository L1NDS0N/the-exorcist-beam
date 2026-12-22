package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Quem sou eu: a pessoa da vez fica de costas para a projecao. O telao mostra quem
// ela e para a sala; o celular dela nunca mostra. Os outros respondem sim, nao ou
// talvez; ela marca "acertei" (ponto) ou "passo". Acertou ou passou, vem a proxima
// carta ate o tempo acabar; ai a vez passa adiante.

const (
	qsReady  = 3 * time.Second // "vire de costas" com contagem
	qsReveal = 5 * time.Second // fim da vez: o que saiu
)

var qsDecks = []struct{ ID, Name, Words string }{
	{"famosos", "Famosos", "Pelé,Xuxa,Silvio Santos,Anitta,Neymar,Ivete Sangalo,Roberto Carlos,Faustão,Ayrton Senna,Gisele Bündchen," +
		"Ronaldinho,Marta,Gusttavo Lima,Luan Santana,Pabllo Vittar,Ludmilla,Fernanda Montenegro,Rodrigo Faro,Ana Maria Braga,Galvão Bueno," +
		"Michael Jackson,Albert Einstein,Madonna,Messi,Cristiano Ronaldo,Shakira,Papa Francisco,Leonardo DiCaprio,Taylor Swift,Elvis Presley"},
	{"personagens", "Personagens", "Mônica,Cebolinha,Cascão,Magali,Chaves,Chapolin,Seu Madruga,Mickey,Pato Donald,Bob Esponja," +
		"Homem-Aranha,Batman,Super-Homem,Mulher-Maravilha,Shrek,Pikachu,Mario,Harry Potter,Branca de Neve,Cinderela," +
		"Saci,Curupira,Emília,Visconde de Sabugosa,Papai Noel,Coelhinho da Páscoa,Peppa Pig,Elsa,Buzz Lightyear,Scooby-Doo"},
	{"animais", "Animais", "cachorro,gato,cavalo,vaca,porco,galinha,leão,macaco,elefante,coelho,cobra,sapo,girafa,jacaré,golfinho," +
		"coruja,morcego,tartaruga,pinguim,camelo,polvo,papagaio,canguru,tubarão,baleia,capivara,tamanduá,bicho-preguiça,abelha,borboleta"},
	{"objetos", "Objetos", "cadeira,geladeira,televisão,celular,guarda-chuva,óculos,escova de dente,tesoura,vassoura,travesseiro," +
		"bicicleta,violão,microfone,relógio,chave,lanterna,mochila,panela,liquidificador,espelho," +
		"martelo,bola,controle remoto,sapato,lápis,boné,ventilador,câmera,vela,ferro de passar"},
	{"profissoes", "Profissões", "médico,professor,policial,bombeiro,dentista,motorista,cantor,cozinheiro,pintor,jogador de futebol," +
		"palhaço,garçom,padeiro,advogado,engenheiro,carteiro,jornalista,mecânico,costureira,pescador," +
		"astronauta,detetive,fotógrafo,juiz,eletricista,veterinário,piloto de avião,mágico,cabeleireiro,agricultor"},
}

func qsCards(id string) []card {
	var out []card
	for _, d := range qsDecks {
		if id == "" || id == d.ID {
			for w := range strings.SplitSeq(d.Words, ",") {
				out = append(out, card{Word: w, Theme: d.Name})
			}
		}
	}
	return out
}

type qsOptions struct {
	Deck    string `json:"deck"`    // "" = todos
	Seconds int    `json:"seconds"` // por vez
	Laps    int    `json:"laps"`
	Level   string `json:"level"` // so com Cards; "" = misto (sobe ao longo da partida)
	// Cards: sorteio do repertorio estatico feito pelo navegador do anfitriao (#90).
	Cards []webCard `json:"cards,omitempty"`
}

type qsCard struct {
	Word string `json:"word"`
	Hit  bool   `json:"hit"`
}

type quemsou struct {
	opt     qsOptions
	pool    []card
	phase   string // ready | guess | reveal
	lap     int
	queue   []string
	guesser string
	card    card
	answers map[string]string // quem respondeu -> sim | nao | talvez (da carta atual)
	done    []qsCard          // cartas desta vez
	gained  int
}

func quemsouDef() Def {
	return Def{ID: "quemsou", Name: "Quem sou eu?", Min: 2,
		About: "Um fica de costas para o telão e adivinha quem é com perguntas de sim ou não.",
		New: func(raw json.RawMessage) (Game, error) {
			o := qsOptions{Seconds: 60, Laps: 1}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Seconds, o.Laps = min(max(o.Seconds, 30), 180), min(max(o.Laps, 1), 5)
			g := &quemsou{opt: o, pool: qsCards(o.Deck)}
			if p := webPool(o.Cards, 40); p != nil {
				g.pool = p
			}
			if len(g.pool) == 0 {
				return nil, errors.New("baralho desconhecido")
			}
			return g, nil
		}}
}

func (g *quemsou) Start(r *Room) { g.nextGuesser(r) }

// nextGuesser passa a vez, como o dealer da Megasenha: quem caiu perde a vez.
func (g *quemsou) nextGuesser(r *Room) {
	for {
		for len(g.queue) > 0 {
			id := g.queue[0]
			g.queue = g.queue[1:]
			if slices.ContainsFunc(r.Players(), func(p *Player) bool { return p.ID == id && p.online() }) {
				g.guesser, g.phase, g.done, g.gained = id, "ready", nil, 0
				g.card, g.answers = card{}, map[string]string{}
				r.Timer(qsReady)
				return
			}
		}
		if g.lap >= g.opt.Laps {
			r.Finish()
			return
		}
		g.lap++
		for _, p := range r.Players() {
			g.queue = append(g.queue, p.ID)
		}
	}
}

func (g *quemsou) draw(r *Room) {
	g.card, g.answers = r.DrawUpTo(g.pool, rampLevel(g.opt.Level, g.lap-1, g.opt.Laps)), map[string]string{}
}

func (g *quemsou) Timeout(r *Room) {
	switch g.phase {
	case "ready":
		g.phase = "guess"
		g.draw(r)
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	case "guess":
		g.done = append(g.done, qsCard{g.card.Word, false})
		g.phase = "reveal"
		r.Timer(qsReveal)
	default:
		g.nextGuesser(r)
	}
}

func (g *quemsou) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if g.phase != "guess" {
		return nil
	}
	me := p.ID == g.guesser
	switch kind {
	case "hit", "pass":
		if !me && !(kind == "pass" && r.controls(p)) {
			return errors.New("só quem está adivinhando marca")
		}
		hit := kind == "hit"
		g.done = append(g.done, qsCard{g.card.Word, hit})
		if hit {
			p.Score++
			g.gained++
		}
		g.draw(r)
	case "answer":
		if me {
			return errors.New("você é quem pergunta")
		}
		var a string
		_ = json.Unmarshal(data, &a)
		if a != "sim" && a != "nao" && a != "talvez" {
			return errors.New("responda sim, não ou talvez")
		}
		g.answers[p.ID] = a
	}
	return nil
}

func (g *quemsou) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	delete(g.answers, p.ID)
	if p.ID == g.guesser && g.phase != "reveal" {
		g.nextGuesser(r)
	}
}

type qsView struct {
	Phase   string         `json:"phase"`
	Lap     int            `json:"lap"`
	Laps    int            `json:"laps"`
	Guesser string         `json:"guesser"`
	Theme   string         `json:"theme,omitempty"`
	Word    string         `json:"word,omitempty"` // nunca para quem adivinha, ate o fim da vez
	Answers map[string]int `json:"answers"`        // sim | nao | talvez -> quantos
	Mine    string         `json:"mine,omitempty"` // a resposta deste celular
	Hits    int            `json:"hits"`
	Count   int            `json:"count"` // cartas que ja passaram nesta vez
	Done    []qsCard       `json:"done,omitempty"`
}

func (g *quemsou) View(_ *Room, p *Player) any {
	v := qsView{Phase: g.phase, Lap: g.lap, Laps: g.opt.Laps, Guesser: g.guesser, Hits: g.gained, Count: len(g.done),
		Answers: map[string]int{"sim": 0, "nao": 0, "talvez": 0}}
	for _, a := range g.answers {
		v.Answers[a]++
	}
	me := p != nil && p.ID == g.guesser
	if p != nil {
		v.Mine = g.answers[p.ID]
	}
	if g.phase == "guess" && !me {
		v.Word, v.Theme = g.card.Word, g.card.Theme
	}
	if g.phase == "reveal" || !me {
		v.Done = g.done
	}
	return v
}
