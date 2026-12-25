package api

import (
	"io"
	"net/http"
	"net/url"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/cast"
)

func (s *Server) castRoutes(m *http.ServeMux) {
	c := s.Cast
	if c == nil {
		return
	}
	m.HandleFunc("GET /api/cast", func(w http.ResponseWriter, r *http.Request) {
		q, cur := c.Queue()
		if q == nil {
			q = []cast.Item{}
		}
		writeJSON(w, map[string]any{"queue": q, "current": cur, "auto": c.Auto(), "status": c.Status(r.Context())})
	})
	// corpo = o arquivo; nome em ?name= (streaming para o disco)
	m.HandleFunc("POST /api/cast/upload", func(w http.ResponseWriter, r *http.Request) {
		name, _ := url.QueryUnescape(r.URL.Query().Get("name"))
		it, err := c.Upload(name, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("play") == "1" {
			c.Play(r.Context(), it.ID, 0)
		}
		writeJSON(w, it)
	})
	m.HandleFunc("POST /api/cast/link", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			URL  string `json:"url"`
			Name string `json:"name"`
			Play bool   `json:"play"`
		}
		if !readJSON(w, r, &b) {
			return
		}
		it, err := c.AddLink(b.URL, b.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if b.Play {
			c.Play(r.Context(), it.ID, 0)
		}
		writeJSON(w, it)
	})
	m.HandleFunc("POST /api/cast/play", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			ID   string `json:"id"`
			Step int    `json:"step"`
		}
		if !readJSON(w, r, &b) {
			return
		}
		it, err := c.Play(r.Context(), b.ID, b.Step)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, it)
	})
	m.HandleFunc("POST /api/cast/auto", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			On bool `json:"on"`
		}
		if !readJSON(w, r, &b) {
			return
		}
		c.SetAuto(b.On)
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("POST /api/cast/control", func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Cmd, V string }
		if !readJSON(w, r, &b) {
			return
		}
		if err := c.Control(r.Context(), b.Cmd, b.V); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("POST /api/cast/move", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			ID string `json:"id"`
			To int    `json:"to"`
		}
		if !readJSON(w, r, &b) {
			return
		}
		if err := c.Move(b.ID, b.To); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("GET /api/cast/{id}/photo", func(w http.ResponseWriter, r *http.Request) {
		file, ok := c.Photo(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "private, max-age=3600")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeFile(w, r, file)
	})
	m.HandleFunc("PUT /api/cast/{id}/photo", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, cast.MaxThumb))
		if err == nil {
			err = c.SetThumb(r.PathValue("id"), b)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("DELETE /api/cast/{id}", func(w http.ResponseWriter, r *http.Request) {
		c.Remove(r.PathValue("id"))
		w.WriteHeader(http.StatusNoContent)
	})
}

// playerEnded: o player avisa que o item acabou e recebe o proximo da fila (204 = fica como esta).
func (s *Server) playerEnded(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ID string `json:"id"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	it, ok := s.Cast.Ended(b.ID)
	if !ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, map[string]string{"id": it.ID, "url": it.URL, "kind": string(it.Kind), "title": it.Name})
}
