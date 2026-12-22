package api

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
)

// EqService e o servico do app do projetor que prende os efeitos de audio na sessao global (0).
// Com o perfil "off" ele solta os efeitos e para: nada fica rodando.
const EqService = "io.hy300.painel/.EqService"

func (s *Server) audioRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/audio", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"audio": s.Config.Get().Audio, "bands": settings.AudioBands})
	})
	m.HandleFunc("PUT /api/audio", s.putAudio)
}

func (s *Server) putAudio(w http.ResponseWriter, r *http.Request) {
	if !s.admin(w, r) {
		return
	}
	var a settings.Audio
	if !readJSON(w, r, &a) {
		return
	}
	if !settings.AudioProfiles[a.Profile] {
		http.Error(w, "perfil desconhecido", http.StatusBadRequest)
		return
	}
	a.Validate()
	if err := s.Config.Update(func(v *settings.Values) { v.Audio = a }); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := s.ApplyAudio(ctx); err != nil {
		http.Error(w, "salvo, mas o projetor não aplicou: "+err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{"audio": s.Config.Get().Audio, "bands": settings.AudioBands})
}

// AudioArgs monta o `am start-foreground-service` que entrega o perfil ao app do projetor.
func AudioArgs(a settings.Audio) []string {
	args := []string{"start-foreground-service", "-n", EqService, "--es", "profile", a.Profile}
	if a.Profile == "custom" {
		bs := make([]string, len(a.Bands))
		for i, b := range a.Bands {
			bs[i] = strconv.FormatFloat(b, 'f', 1, 64)
		}
		hz := make([]string, len(settings.AudioBands))
		for i, f := range settings.AudioBands {
			hz[i] = strconv.Itoa(f)
		}
		args = append(args, "--es", "bands", strings.Join(bs, ","), "--es", "hz", strings.Join(hz, ","),
			"--es", "pre", strconv.FormatFloat(a.Pre, 'f', 1, 64))
	}
	return args
}

// ApplyAudio envia o perfil salvo ao projetor (no PUT e na subida do agente, que acontece no boot).
func (s *Server) ApplyAudio(ctx context.Context) error {
	out, err := s.Runner.Run(ctx, "am", AudioArgs(s.Config.Get().Audio)...)
	if err == nil && strings.Contains(string(out), "Error") {
		err = errString(strings.TrimSpace(string(out)))
	}
	if err != nil {
		log.Printf("som: o projetor nao aplicou o perfil: %v", err)
	}
	return err
}
