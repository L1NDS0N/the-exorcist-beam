package api

// Gerenciamento de usuarios pelo painel web (issue #37): as mesmas operacoes do app do
// projetor, na API remota, so para administradores (o guard confere o papel em /api/admin/).

import (
	"net/http"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

func (s *Server) webAdminRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/admin/users", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Auth.AdminUsers()) })
	m.HandleFunc("POST /api/admin/users", s.webAddUser)
	m.HandleFunc("DELETE /api/admin/users/{name}", s.webDeleteUser)
	m.HandleFunc("POST /api/admin/users/{name}/block", s.adminBlock)
	m.HandleFunc("POST /api/admin/users/{name}/disconnect", s.adminDisconnect)
	m.HandleFunc("GET /api/admin/online", s.adminOnline)
	m.HandleFunc("GET /api/admin/sessions", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Auth.Sessions()) })
	m.HandleFunc("DELETE /api/admin/sessions/{id}", s.adminRevoke)
	m.HandleFunc("GET /api/admin/history", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Auth.History()) })
}

func (s *Server) webAddUser(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name     string    `json:"name"`
		Password string    `json:"password"`
		Role     auth.Role `json:"role"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	if b.Role != auth.Admin {
		b.Role = auth.User
	}
	if err := s.Auth.AddUser(b.Name, b.Password, b.Role, false); err != nil {
		authErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) webDeleteUser(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	switch {
	case name == userFrom(r).Name:
		http.Error(w, "você não pode excluir a si mesmo", http.StatusBadRequest)
		return
	case name == s.Auth.Root():
		http.Error(w, "o root não pode ser excluído", http.StatusBadRequest)
		return
	}
	if err := s.Auth.DeleteUser(name); err != nil {
		authErr(w, err)
		return
	}
	s.Hub.Forget(name) // uma conta nova com o mesmo nome nao herda as conversas privadas
	w.WriteHeader(http.StatusNoContent)
}
