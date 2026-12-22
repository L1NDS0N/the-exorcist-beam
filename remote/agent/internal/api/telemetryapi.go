package api

// Entrega da telemetria aos navegadores (issue #14). So administradores (o guard confere):
// o uso por app mostra os habitos da casa.

import (
	"net/http"
	"strconv"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/telemetry"
)

// readerID separa os navegadores de cada usuario; client e um id aleatorio criado no navegador.
func readerID(r *http.Request, client string) (string, bool) {
	return userFrom(r).Name + "/" + client, client != "" && len(client) <= 64
}

func (s *Server) telemetryBatch(w http.ResponseWriter, r *http.Request) {
	id, ok := readerID(r, r.URL.Query().Get("client"))
	since, err := strconv.ParseUint(r.URL.Query().Get("since"), 10, 64)
	if !ok || err != nil {
		http.Error(w, "client e since são obrigatórios", http.StatusBadRequest)
		return
	}
	list, cursor := s.Telemetry.Read(id, since, s.Now())
	writeJSON(w, struct {
		Samples []telemetry.Sample `json:"samples"`
		Cursor  uint64             `json:"cursor"`
	}{list, cursor})
}

func (s *Server) telemetryAck(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Client string `json:"client"`
		Cursor uint64 `json:"cursor"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	id, ok := readerID(r, b.Client)
	if !ok {
		http.Error(w, "client é obrigatório", http.StatusBadRequest)
		return
	}
	s.Telemetry.Ack(id, b.Cursor, s.Now())
	// o que ja foi entregue tambem sai do disco
	if err := s.Telemetry.Sync(s.Config.Get().Telemetry.Disk); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
