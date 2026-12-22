package api

import (
	"errors"
	"net/http"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

// Perfil do proprio usuario e lista de pessoas para o chat privado.
func (s *Server) profileRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/people", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Auth.People()) })
	m.HandleFunc("GET /api/me/profile", s.profile)
	m.HandleFunc("PUT /api/me/profile", s.setProfile)
	if s.Google != nil {
		m.HandleFunc("POST /api/me/google/start", func(w http.ResponseWriter, r *http.Request) { s.startGoogle(w, r, userFrom(r).Name) })
		m.HandleFunc("GET /api/me/google/{id}", s.googleStatus)
	}
	m.HandleFunc("DELETE /api/me/google", s.unlinkGoogle)
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	u, ok := s.Auth.Me(userFrom(r).Name)
	if !ok {
		http.Error(w, auth.ErrNotFound.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, map[string]any{"user": u, "google": s.Google != nil})
}

func (s *Server) setProfile(w http.ResponseWriter, r *http.Request) {
	var b struct{ Display, Picture string }
	if !readJSON(w, r, &b) {
		return
	}
	if err := s.Auth.SetProfile(userFrom(r).Name, b.Display, b.Picture); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.profile(w, r)
}

func (s *Server) unlinkGoogle(w http.ResponseWriter, r *http.Request) {
	err := s.Auth.UnlinkGoogle(userFrom(r).Name)
	if errors.Is(err, auth.ErrNeedPassword) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
