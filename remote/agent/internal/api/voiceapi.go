package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/voice"
)

// Comando de voz: o navegador transcreve (Web Speech API) e manda so o texto. O agente entende a
// frase e executa uma acao do controle. Nada de audio passa pelo projetor.

const voiceHelp = `Tente "abrir Prime", "volume 30", "pausar", "voltar" ou "digitar the boys".`

func (s *Server) voice(w http.ResponseWriter, r *http.Request) {
	var b struct{ Text string }
	if !readJSON(w, r, &b) {
		return
	}
	var list []voice.App
	if s.Apps != nil && looksLikeOpen(b.Text) {
		l, _ := s.Apps.List(r.Context())
		for _, a := range l {
			list = append(list, voice.App{Package: a.Package, Label: a.Label})
		}
	}
	in, err := voice.Parse(b.Text, list)
	switch {
	case errors.Is(err, voice.ErrNoApp):
		http.Error(w, fmt.Sprintf("Não achei o app %q no projetor. Confira o nome na aba Apps.", in.Label), http.StatusUnprocessableEntity)
		return
	case err != nil:
		http.Error(w, fmt.Sprintf("Não entendi %q. %s", strings.TrimSpace(b.Text), voiceHelp), http.StatusUnprocessableEntity)
		return
	}
	done, err := s.runIntent(r.Context(), in)
	if err != nil {
		http.Error(w, done+" não deu certo: "+err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]string{"done": done})
}

// looksLikeOpen evita ler a lista de apps (lenta na 1a vez) quando a frase nao e "abrir ...".
func looksLikeOpen(t string) bool {
	f := strings.Fields(strings.ToLower(t))
	return len(f) > 1 && !strings.HasPrefix(f[0], "digit") && !strings.HasPrefix(f[0], "escrev") &&
		!strings.HasPrefix(f[0], "pesquis") && !strings.HasPrefix(f[0], "busc") && !strings.HasPrefix(f[0], "procur")
}

var keyDone = map[string]string{
	"pause": "Pausando", "playpause": "Play/pausa", "back": "Voltando", "home": "Indo para o início",
	"mute": "Mudo", "ok": "OK", "up": "Cima", "down": "Baixo", "left": "Esquerda", "right": "Direita",
	"menu": "Menu", "sleep": "Apagando a luz", "volup": "Aumentando o volume", "voldown": "Abaixando o volume",
}

// runIntent executa a acao e devolve a frase do que foi feito.
func (s *Server) runIntent(ctx context.Context, in voice.Intent) (string, error) {
	switch in.Kind {
	case voice.Open:
		return "Abrindo " + in.Label, s.launch(ctx, in.Package)
	case voice.Text:
		return "Digitando " + strconv.Quote(in.Text), s.Input.Text(ctx, in.Text)
	case voice.Volume:
		return fmt.Sprintf("Volume em %d%%", in.Level), s.setVolume(ctx, in.Level)
	}
	for i := 0; i < in.Times; i++ {
		if err := s.press(ctx, in.Key); err != nil {
			return keyDone[in.Key], err
		}
	}
	return keyDone[in.Key], nil
}

// "volume is 7 in range [0..15]" (comando `media` do Android 11)
var reVolRange = regexp.MustCompile(`in range \[(\d+)\.\.(\d+)\]`)

// setVolume poe o volume de midia (STREAM_MUSIC) em porcentagem do maximo do aparelho.
func (s *Server) setVolume(ctx context.Context, pct int) error {
	out, err := s.Runner.Run(ctx, "media", "volume", "--stream", "3", "--get")
	m := reVolRange.FindStringSubmatch(string(out))
	if err != nil || m == nil {
		return errors.New("o projetor não informou a faixa de volume")
	}
	lo, _ := strconv.Atoi(m[1])
	hi, _ := strconv.Atoi(m[2])
	v := lo + (hi-lo)*pct/100
	_, err = s.Runner.Run(ctx, "media", "volume", "--stream", "3", "--set", strconv.Itoa(v))
	return err
}
