// Package input injeta teclas e texto no Android.
package input

import "sort"

// Key liga um nome usado pela API ao codigo Linux (uinput, mapeado pelo
// Generic.kl do Android) e ao KEYCODE do Android (fallback via `input keyevent`).
// Linux 0 = tecla sem codigo seguro no uinput: vai sempre por `input keyevent`.
type Key struct {
	Linux   uint16
	Android int
}

// Keys e o vocabulario aceito em POST /api/input/key.
var Keys = map[string]Key{
	"up":        {103, 19},
	"down":      {108, 20},
	"left":      {105, 21},
	"right":     {106, 22},
	"ok":        {0, 23}, // DPAD_CENTER direto: o KEY_SELECT (353) depende do Generic.kl do firmware e sumia calado no HY300 (#46)
	"back":      {158, 4},
	"home":      {172, 3},
	"menu":      {139, 82},
	// teclas de midia vao por "input keyevent": o KEY_PLAYPAUSE do uinput sumia calado no HY300
	// (o botao de pausa do painel nunca fazia nada); o keyevent chega na sessao de midia ativa
	"playpause": {0, 85},
	"pause":     {0, 127},
	"play":      {0, 126},
	"next":      {0, 87},
	"previous":  {0, 88},
	"volup":     {115, 24},
	"voldown":   {114, 25},
	"mute":      {113, 164},
	"sleep":     {142, 223},
	"wakeup":    {143, 224},
	"enter":     {28, 66},
	"del":       {14, 67},
	"tab":       {15, 61},
}

// Names devolve os nomes de tecla ordenados (util para docs/erros).
func Names() []string {
	out := make([]string, 0, len(Keys))
	for k := range Keys {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// EscapeText prepara texto para `input text`: espaco vira %s e caracteres
// que o comando interpreta sao escapados. Recebido como argumento unico
// (sem shell), entao nao ha risco de injecao; o escape e so para o `input`.
func EscapeText(s string) string {
	out := make([]rune, 0, len(s)*2)
	for _, r := range s {
		switch r {
		case ' ':
			out = append(out, '%', 's')
		case '%', '\\', '"', '\'', '`', '$', '&', '|', ';', '<', '>', '(', ')', '*', '~', '#', '?', '!':
			out = append(out, '\\', r)
		default:
			out = append(out, r)
		}
	}
	return string(out)
}
