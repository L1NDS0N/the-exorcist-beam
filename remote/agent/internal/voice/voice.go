// Package voice entende frases faladas no painel (transcritas pelo navegador) e as traduz em
// uma acao no projetor. So texto chega aqui: o audio fica no navegador.
package voice

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Kind e o tipo de acao.
type Kind string

const (
	Key    Kind = "key"    // tecla do controle (Key, Times)
	Open   Kind = "open"   // abrir app (Package, Label)
	Text   Kind = "text"   // digitar (Text)
	Volume Kind = "volume" // volume em porcentagem (Level)
)

// Intent e a acao entendida.
type Intent struct {
	Kind    Kind
	Key     string
	Times   int
	Package string
	Label   string
	Text    string
	Level   int
}

// App e o minimo de um app instalado para achar pelo nome.
type App struct{ Package, Label string }

// ErrNotUnderstood: frase fora do vocabulario.
var ErrNotUnderstood = errors.New("não entendi")

// ErrNoApp: pediu para abrir um app que nao esta instalado.
var ErrNoApp = errors.New("app não encontrado")

// frases fixas -> tecla. A frase inteira (normalizada) tem que bater.
var keyPhrases = map[string]string{
	"pausar": "pause", "pausa": "pause", "pause": "pause", "parar": "pause", "para": "pause",
	"continuar": "playpause", "continua": "playpause", "play": "playpause", "tocar": "playpause", "toca": "playpause", "retomar": "playpause", "dar play": "playpause", "da play": "playpause",
	"voltar": "back", "volta": "back", "volte": "back",
	"inicio": "home", "tela inicial": "home", "home": "home", "ir para o inicio": "home",
	"mudo": "mute", "silenciar": "mute", "silencio": "mute", "tirar o som": "mute", "tira o som": "mute",
	"ok": "ok", "confirmar": "ok", "confirma": "ok", "selecionar": "ok", "entrar": "ok",
	"cima": "up", "pra cima": "up", "para cima": "up", "sobe": "up", "subir": "up",
	"baixo": "down", "pra baixo": "down", "para baixo": "down", "desce": "down", "descer": "down",
	"esquerda": "left", "pra esquerda": "left", "para a esquerda": "left",
	"direita": "right", "pra direita": "right", "para a direita": "right",
	"menu":         "menu",
	"apagar a luz": "sleep", "apaga a luz": "sleep", "desligar a tela": "sleep", "desliga a tela": "sleep",
}

var (
	reOpen    = regexp.MustCompile(`^(?:abrir|abre|abra|abri|iniciar|inicia|executar|executa|entrar no|entrar na|entra no|entra na|ir para o|ir para a|vai para o|vai para a|colocar|coloca|bota|botar)\s+(?:o\s+|a\s+|no\s+|na\s+)?(?:app\s+|aplicativo\s+)?(?:do\s+|da\s+)?(.+)$`)
	reType    = regexp.MustCompile(`^(?:digitar|digita|digite|escrever|escreve|escreva|pesquisar|pesquisa|pesquise|buscar|busca|busque|procurar|procura|procure)\s+(?:por\s+)?(.+)$`)
	reVolume  = regexp.MustCompile(`^(?:volume|som)\s+(?:no\s+|em\s+|para\s+|pra\s+|a\s+)?(\d{1,3})(?:\s*%|\s+por\s*cento)?$`)
	reVolUp   = regexp.MustCompile(`^(?:aumentar|aumenta|aumente|subir|sobe|suba|mais)\s+(?:o\s+)?(?:volume|som)$|^(?:volume|som)\s+(?:mais alto|acima|mais)$`)
	reVolDown = regexp.MustCompile(`^(?:abaixar|abaixa|abaixe|diminuir|diminui|diminua|baixar|baixa|baixe|menos)\s+(?:o\s+)?(?:volume|som)$|^(?:volume|som)\s+(?:mais baixo|abaixo|menos)$`)
)

// Parse entende uma frase. apps e a lista de apps abriveis (para "abrir X").
func Parse(phrase string, apps []App) (Intent, error) {
	raw := strings.TrimSpace(phrase)
	p := normalize(raw)
	if p == "" {
		return Intent{}, ErrNotUnderstood
	}
	// "digitar" mantem o texto como foi falado (acentos e maiusculas)
	if m := reType.FindStringSubmatch(p); m != nil {
		return Intent{Kind: Text, Text: tail(raw, len(strings.Fields(p))-len(strings.Fields(m[1])))}, nil
	}
	if k, ok := keyPhrases[p]; ok {
		return Intent{Kind: Key, Key: k, Times: 1}, nil
	}
	if m := reVolume.FindStringSubmatch(p); m != nil {
		n, _ := strconv.Atoi(m[1])
		return Intent{Kind: Volume, Level: min(n, 100)}, nil
	}
	if reVolUp.MatchString(p) {
		return Intent{Kind: Key, Key: "volup", Times: 3}, nil
	}
	if reVolDown.MatchString(p) {
		return Intent{Kind: Key, Key: "voldown", Times: 3}, nil
	}
	if m := reOpen.FindStringSubmatch(p); m != nil {
		a, ok := Find(m[1], apps)
		if !ok {
			return Intent{Kind: Open, Label: m[1]}, ErrNoApp
		}
		return Intent{Kind: Open, Package: a.Package, Label: a.Label}, nil
	}
	return Intent{}, ErrNotUnderstood
}

// Find acha o app pelo nome falado: nome igual, depois comeco do nome, depois palavra contida.
// Em empate fica o nome mais curto ("prime" -> "Prime Video", nao "Prime Video Kids").
func Find(name string, apps []App) (App, bool) {
	q := normalize(name)
	if q == "" {
		return App{}, false
	}
	var best App
	bestRank, bestLen := 0, 0
	for _, a := range apps {
		l := normalize(a.Label)
		rank := 0
		switch {
		case l == q:
			rank = 3
		case strings.HasPrefix(l, q+" ") || strings.HasPrefix(l, q):
			rank = 2
		case strings.Contains(" "+l+" ", " "+q+" "):
			rank = 1
		}
		if rank > bestRank || rank == bestRank && rank > 0 && len(l) < bestLen {
			best, bestRank, bestLen = a, rank, len(l)
		}
	}
	return best, bestRank > 0
}

// normalize: minusculas, sem acento, sem pontuacao, espacos simples.
func normalize(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '%':
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// tail devolve s sem as n primeiras palavras.
func tail(s string, n int) string {
	f := strings.Fields(s)
	if n >= len(f) {
		return ""
	}
	return strings.Join(f[n:], " ")
}
