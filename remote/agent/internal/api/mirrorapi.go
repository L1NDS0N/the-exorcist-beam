package api

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/input"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/mirror"
)

// mirrorStream envia o H.264 cru (Annex B) em resposta HTTP continua.
// O navegador le com fetch + ReadableStream e decodifica com WebCodecs.
func (s *Server) mirrorStream(w http.ResponseWriter, r *http.Request) {
	q, ok := mirror.Presets[r.URL.Query().Get("q")]
	if !ok {
		q = mirror.Presets["media"]
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming indisponivel", http.StatusInternalServerError)
		return
	}
	ch, leave := s.Mirror.Subscribe(q)
	defer leave()
	w.Header().Set("Content-Type", "video/h264")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	fl.Flush()
	allowed := s.stillAllowed(r)
	every := s.WSTiming.Ping
	if every == 0 {
		every = 10 * time.Second
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			if !allowed() {
				return
			}
		case b, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write(b); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

// tap/swipe: coordenadas normalizadas (0..1) sobre a tela do projetor.
func (s *Server) tap(w http.ResponseWriter, r *http.Request) {
	var b struct {
		X, Y, X2, Y2 float64
		Ms           int
		Swipe        bool
	}
	if !readJSON(w, r, &b) {
		return
	}
	px := func(v float64, max int) string {
		if math.IsNaN(v) {
			v = 0
		}
		return strconv.Itoa(int(math.Round(math.Min(1, math.Max(0, v)) * float64(max-1))))
	}
	args := []string{"tap", px(b.X, s.ScreenW), px(b.Y, s.ScreenH)}
	if b.Swipe {
		ms := min(max(b.Ms, 50), 2000)
		args = []string{"swipe", px(b.X, s.ScreenW), px(b.Y, s.ScreenH), px(b.X2, s.ScreenW), px(b.Y2, s.ScreenH), strconv.Itoa(ms)}
	}
	if _, err := s.Runner.Run(r.Context(), "input", args...); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// mouse: movimento relativo, roda e clique. Clique direito = voltar.
func (s *Server) mouse(w http.ResponseWriter, r *http.Request) {
	var b struct {
		DX, DY float64
		Wheel  int
		Click  string
	}
	if !readJSON(w, r, &b) {
		return
	}
	var err error
	switch {
	case b.Click == "right":
		err = s.Input.Key(r.Context(), "back")
	case s.Mouse == nil:
		http.Error(w, "modo mouse indisponivel", http.StatusNotImplemented)
		return
	default:
		err = s.Mouse.Send(r.Context(), input.MouseCmd{DX: b.DX, DY: b.DY, Wheel: b.Wheel, Click: b.Click})
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
