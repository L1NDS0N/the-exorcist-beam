package api

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/blobs"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/games"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/sounds"
)

// mediaOK aceita as fontes publicas ou um arquivo que acabou de ser enviado e ainda vale (#113).
func (s *Server) mediaOK(kind, u string) bool {
	switch kind {
	case "img":
		return games.ReactionImageOK(u) || s.blobs.OK(kind, u)
	case "sound":
		return sounds.Valid(u) || s.blobs.OK(kind, u)
	}
	return false
}

func (s *Server) blobRoutes(m *http.ServeMux) {
	s.blobs.Now = s.Now
	s.Games.LocalMedia = s.blobs.OK
	m.HandleFunc("POST /api/blob", func(w http.ResponseWriter, r *http.Request) { s.blobPut(w, r, "u:"+userFrom(r).Name) })
	m.HandleFunc("POST "+guestPrefix+"{code}/blob", s.withRoom(func(w http.ResponseWriter, r *http.Request, room *games.Room) {
		if u := s.roomUser(r); u != "" {
			s.blobPut(w, r, "u:"+u)
		} else if g := s.roomGuest(r, room); g != nil {
			s.blobPut(w, r, "g:"+room.Code+":"+g.ID)
		} else {
			http.Error(w, "entre na sala primeiro", http.StatusUnauthorized)
		}
	}))
	m.HandleFunc("GET "+blobs.Prefix+"{id}", s.blobGet) // sem login: o telao e os convidados tambem veem; o nome e aleatorio
}

func (s *Server) blobPut(w http.ResponseWriter, r *http.Request, owner string) {
	done, err := s.blobs.Begin(owner)
	if err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	defer done()
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(20 * time.Second)) // envio lento nao segura a vaga
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, blobs.MaxBytes))
	var big *http.MaxBytesError
	if errors.As(err, &big) {
		http.Error(w, blobs.ErrBig.Error(), http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		http.Error(w, "envio interrompido", http.StatusBadRequest)
		return
	}
	u, kind, err := s.blobs.Put(owner, b)
	switch {
	case errors.Is(err, blobs.ErrBusy):
		http.Error(w, err.Error(), http.StatusTooManyRequests)
	case err != nil:
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		writeJSON(w, map[string]string{"url": u, "kind": kind})
	}
}

func (s *Server) blobGet(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store") // nem o cache do telao grava
	b := s.blobs.Get(r.PathValue("id"))
	if b == nil {
		http.Error(w, "expirou", http.StatusNotFound)
		return
	}
	h.Set("Content-Type", b.Mime)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b.Data)) // Range: sem isso o iPhone nao toca o audio
}
