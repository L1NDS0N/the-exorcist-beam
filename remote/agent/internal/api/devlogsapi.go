package api

import (
	"net/http"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

// devLogs: GET /api/logs, quanto cada grupo de log ocupa no /data (so administradores).
func (s *Server) devLogs(w http.ResponseWriter, r *http.Request) {
	if userFrom(r).Role != auth.Admin {
		http.Error(w, "só administradores", http.StatusForbidden)
		return
	}
	writeJSON(w, s.DevLogs.Sizes())
}

// devLogsClear: POST /api/logs/clear {groups:[...]}; apaga os arquivos (nunca as pastas).
func (s *Server) devLogsClear(w http.ResponseWriter, r *http.Request) {
	if userFrom(r).Role != auth.Admin {
		http.Error(w, "só administradores", http.StatusForbidden)
		return
	}
	var b struct {
		Groups []string `json:"groups"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	for _, id := range b.Groups {
		if !s.DevLogs.Known(id) {
			http.Error(w, "grupo de log desconhecido: "+id, http.StatusBadRequest)
			return
		}
	}
	writeJSON(w, s.DevLogs.Clear(r.Context(), b.Groups))
}
