package api

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/appmgr"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

// Store e a loja (F-Droid de verdade ou simulada).
type Store interface {
	Find(ctx context.Context, q string) ([]appmgr.Hit, error)
	Install(ctx context.Context, run appmgr.Runner, dir, pkg string) (string, error)
}

type findCache struct {
	mu sync.Mutex
	m  map[string]findEntry
}

type findEntry struct {
	at   time.Time
	hits []appmgr.Hit
}

func (s *Server) arun() appmgr.Runner {
	return func(ctx context.Context, name string, args ...string) ([]byte, error) { return s.Runner.Run(ctx, name, args...) }
}

func (s *Server) admin(w http.ResponseWriter, r *http.Request) bool {
	if userFrom(r).Role != auth.Admin {
		http.Error(w, "só administradores", http.StatusForbidden)
		return false
	}
	return true
}

func (s *Server) labels(ctx context.Context) map[string]string {
	m := map[string]string{}
	if s.Apps != nil {
		for _, a := range s.Apps.All(ctx) {
			m[a.Package] = a.Label
		}
	}
	return m
}

func (s *Server) manageList(w http.ResponseWriter, r *http.Request) {
	l, err := appmgr.List(r.Context(), s.arun(), s.labels(r.Context()))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, l)
}

func (s *Server) appVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"version": appmgr.Version(r.Context(), s.arun(), r.PathValue("pkg"))})
}

func (s *Server) appDo(w http.ResponseWriter, r *http.Request) {
	if !s.admin(w, r) {
		return
	}
	var b struct {
		Action string `json:"action"`
		System bool   `json:"system"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	if err := appmgr.Action(r.Context(), s.arun(), r.PathValue("pkg"), b.Action, b.System); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.Apps != nil && (b.Action == "uninstall" || b.Action == "disable" || b.Action == "enable") {
		s.Apps.Invalidate()
	}
	w.WriteHeader(http.StatusNoContent)
}

// appUpload: o corpo e o APK ou o pacote dividido (streaming para o disco, sem segurar na RAM).
// Um por vez: o arquivo temporario e um so e instalar pesa no aparelho.
func (s *Server) appUpload(w http.ResponseWriter, r *http.Request) {
	if !s.admin(w, r) {
		return
	}
	if !s.uploading.TryLock() {
		http.Error(w, "já há uma instalação em andamento; espere terminar", http.StatusConflict)
		return
	}
	defer s.uploading.Unlock()
	p, err := appmgr.Save(s.TmpDir, "upload.apk", r.Body)
	if err == nil {
		err = appmgr.Install(r.Context(), s.arun(), p)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.Apps != nil {
		s.Apps.Invalidate()
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) storeFind(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 2 || len(q) > 60 {
		http.Error(w, "busca de 2 a 60 letras", http.StatusBadRequest)
		return
	}
	key := strings.ToLower(q)
	s.fcache.mu.Lock()
	if e, ok := s.fcache.m[key]; ok && time.Since(e.at) < 10*time.Minute {
		s.fcache.mu.Unlock()
		writeJSON(w, e.hits)
		return
	}
	s.fcache.mu.Unlock()
	hits, err := s.Store.Find(r.Context(), q)
	if err != nil {
		http.Error(w, "F-Droid: "+err.Error(), http.StatusBadGateway)
		return
	}
	s.fcache.mu.Lock()
	if s.fcache.m == nil || len(s.fcache.m) > 50 {
		s.fcache.m = map[string]findEntry{}
	}
	s.fcache.m[key] = findEntry{time.Now(), hits}
	s.fcache.mu.Unlock()
	writeJSON(w, hits)
}

func (s *Server) storeInstall(w http.ResponseWriter, r *http.Request) {
	if !s.admin(w, r) {
		return
	}
	var b struct {
		Package string `json:"package"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	ver, err := s.Store.Install(r.Context(), s.arun(), s.TmpDir, b.Package)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if s.Apps != nil {
		s.Apps.Invalidate()
	}
	writeJSON(w, map[string]string{"version": ver})
}
