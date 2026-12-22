package api

import (
	"context"
	"net/http"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/exorcism"
)

func (s *Server) run(r *http.Request) exorcism.Runner {
	return func(ctx2 context.Context, name string, args ...string) ([]byte, error) {
		return s.Runner.Run(ctx2, name, args...)
	}
}

func (s *Server) exorcismScan(w http.ResponseWriter, r *http.Request) {
	st, err := exorcism.Scan(r.Context(), s.run(r))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, st)
}

// exorcismApply: so admin; so pacotes da lista conhecida.
func (s *Server) exorcismApply(w http.ResponseWriter, r *http.Request) {
	if userFrom(r).Role != auth.Admin {
		http.Error(w, "só administradores", http.StatusForbidden)
		return
	}
	var b struct {
		Packages []string `json:"packages"`
		Disable  bool     `json:"disable"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	failed, err := exorcism.Apply(r.Context(), s.run(r), b.Packages, b.Disable)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	st, _ := exorcism.Scan(r.Context(), s.run(r))
	writeJSON(w, map[string]any{"failed": failed, "status": st})
}
