package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/license"
)

// Licenca de apoiador (#16): a compra e no app do celular (Google Play) e vale para o projetor todo.
func (s *Server) licenseRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/license", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.License.Status(s.Now())) })
	if s.License == nil {
		return // sem loja configurada: o painel nao mostra nada
	}
	m.HandleFunc("POST /api/license", func(w http.ResponseWriter, r *http.Request) {
		var p license.Purchase
		if !readJSON(w, r, &p) {
			return
		}
		switch err := s.License.Add(p); {
		case errors.Is(err, license.ErrInvalid), errors.Is(err, license.ErrPending):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case err != nil:
			log.Printf("licenca: %v", err)
			http.Error(w, "não deu para guardar a licença no projetor", http.StatusInternalServerError)
		default:
			writeJSON(w, s.License.Status(s.Now()))
		}
	})
	m.HandleFunc("POST /api/admin/license/snooze", func(w http.ResponseWriter, _ *http.Request) {
		if err := s.License.Postpone(s.Now()); err != nil {
			http.Error(w, "não deu para adiar o aviso", http.StatusInternalServerError)
			return
		}
		writeJSON(w, s.License.Status(s.Now()))
	})
	if s.DebugPurchase != nil {
		m.HandleFunc("GET /api/debug/purchase", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.DebugPurchase()) })
	}
}
