package games

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Perguntas "alimentadas" pelo navegador (Quiz de Bandeiras e Escada Assombrada).
// O repertorio fica no repositorio (data/quiz), nao no projetor: um celular da sala
// baixa o banco (jsDelivr, com cache por versao), escolhe a proxima pergunta e a
// manda com kind "feed". O agente valida, embaralha as opcoes, guarda a resposta e
// so a revela no fim da rodada. Um quadro do websocket tem no maximo 4 KB, entao vai
// uma pergunta por vez. Repetidas na mesma sala sao ignoradas (o celular manda outra).

const (
	feedWait   = 15 * time.Second // sem pergunta nesse tempo: a partida acaba
	feedReveal = 5 * time.Second
)

// fedIn e o que o celular manda.
type fedIn struct {
	N       int      `json:"n"`  // numero da pergunta que esta sendo pedida
	ID      string   `json:"id"` // id estavel no banco (nao repetir)
	Q       string   `json:"q"`
	Img     string   `json:"img,omitempty"`
	Credit  string   `json:"credit,omitempty"`
	A       []string `json:"a,omitempty"`       // multipla escolha: a[0] e a certa
	Answers []string `json:"answers,omitempty"` // digitar: variantes aceitas
	Label   string   `json:"label,omitempty"`   // resposta "bonita" no modo digitar
}

// fedQ e a pergunta pronta para a rodada.
type fedQ struct {
	ID, Q, Img, Credit, Label string
	Opts                      []string // embaralhadas; vazio = digitar
	Right                     int
	Answers                   []string // ja dobradas (fold, sem espacos)
}

// ImageOK: so https de fontes sem chave usadas pelos quizzes.
func quizImageOK(u string) bool {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" || len(u) > 300 {
		return false
	}
	switch p.Hostname() {
	case "flagcdn.com", "upload.wikimedia.org":
		return true
	}
	return false
}

func short(s string, n int) bool { return s != "" && utf8.RuneCountInString(s) <= n }

func compact(s string) string { return strings.ReplaceAll(fold(s), " ", "") }

// parseFeed valida a pergunta. choice diz se a rodada e de multipla escolha.
func parseFeed(data json.RawMessage, choice bool) (fedIn, fedQ, error) {
	var in fedIn
	if json.Unmarshal(data, &in) != nil || !short(in.ID, 60) || !short(in.Q, 240) {
		return in, fedQ{}, errors.New("pergunta inválida")
	}
	if in.Img != "" && !quizImageOK(in.Img) {
		return in, fedQ{}, errors.New("imagem de fonte não permitida")
	}
	q := fedQ{ID: in.ID, Q: tidy(in.Q, 240), Img: in.Img, Credit: tidy(in.Credit, 120)}
	if choice {
		if len(in.A) != 4 {
			return in, fedQ{}, errors.New("precisa de 4 opções")
		}
		seen := map[string]bool{}
		for _, a := range in.A {
			if !short(a, 80) || seen[compact(a)] {
				return in, fedQ{}, errors.New("opções inválidas")
			}
			seen[compact(a)] = true
		}
		order := []int{0, 1, 2, 3}
		for i := 3; i > 0; i-- {
			j := pick(i + 1)
			order[i], order[j] = order[j], order[i]
		}
		for i, k := range order {
			q.Opts = append(q.Opts, tidy(in.A[k], 80))
			if k == 0 {
				q.Right = i
			}
		}
		q.Label = q.Opts[q.Right]
		return in, q, nil
	}
	if len(in.Answers) == 0 || len(in.Answers) > 12 || !short(in.Label, 80) {
		return in, fedQ{}, errors.New("respostas inválidas")
	}
	for _, a := range in.Answers {
		if !short(a, 80) || compact(a) == "" {
			return in, fedQ{}, errors.New("respostas inválidas")
		}
		q.Answers = append(q.Answers, compact(a))
	}
	q.Label = tidy(in.Label, 80)
	return in, q, nil
}

// typedOK confere uma resposta digitada (sem acento, maiusculas nem espacos).
func (q fedQ) typedOK(s string) bool {
	w := compact(s)
	for _, a := range q.Answers {
		if w != "" && w == a {
			return true
		}
	}
	return false
}

// fresh marca o id como usado na sala; false = ja saiu (pede outra).
func (r *Room) fresh(id string) bool {
	key := "quiz:" + id
	if r.drawn[key] {
		return false
	}
	if r.drawn == nil {
		r.drawn = map[string]bool{}
	}
	r.drawn[key] = true
	r.seen().Add("quiz", id)
	return true
}

// fedView e a parte comum da pergunta enviada as telas.
type fedView struct {
	ID     string   `json:"id,omitempty"`
	Q      string   `json:"q,omitempty"`
	Img    string   `json:"img,omitempty"`
	Credit string   `json:"credit,omitempty"`
	Opts   []string `json:"opts,omitempty"`
}

func (q fedQ) view() *fedView {
	if q.ID == "" {
		return nil
	}
	return &fedView{q.ID, q.Q, q.Img, q.Credit, q.Opts}
}

// speedPoints: 2 a 10 pelo tempo que sobrou.
func speedPoints(r *Room, start time.Time, total time.Duration) int {
	left := max(total-r.m.now().Sub(start), 0)
	return 2 + int(8*left/total)
}
