package api

import (
	"context"
	"fmt"
	"hash/crc32"
	"log"
	"strings"
	"net/http"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/apps"
)

// listApps: instalados, mais usados primeiro.
func (s *Server) listApps(w http.ResponseWriter, r *http.Request) {
	l, err := s.Apps.List(r.Context())
	if err != nil {
		log.Printf("apps: listar: %v (lista em memoria: %d)", err, len(l))
	}
	if err != nil && l == nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, s.Usage.Rank(l, s.Now()))
}

func (s *Server) appIcon(w http.ResponseWriter, r *http.Request) {
	b, err := s.Apps.Icon(r.Context(), r.PathValue("pkg"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	etag := fmt.Sprintf(`"%08x"`, crc32.ChecksumIEEE(b))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age=604800")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(b)
}

// openApp abre um app instalado (o mesmo jeito que o launcher de TV abre).
func (s *Server) openApp(w http.ResponseWriter, r *http.Request) {
	pkg := r.PathValue("pkg")
	if !apps.ValidPackage(pkg) || !s.Apps.Installed(r.Context(), pkg) {
		http.Error(w, "app não instalado", http.StatusNotFound)
		return
	}
	if err := s.launch(r.Context(), pkg); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// launch abre um app ja conferido (instalado e com nome valido) e conta o uso.
func (s *Server) launch(ctx context.Context, pkg string) error {
	out, err := s.Runner.Run(ctx, "monkey", "-p", pkg, "-c", "android.intent.category.LEANBACK_LAUNCHER", "1")
	if err != nil || containsAny(string(out), "No activities found", "aborted") {
		_, err = s.Runner.Run(ctx, "monkey", "-p", pkg, "-c", "android.intent.category.LAUNCHER", "1")
	}
	if err != nil {
		return err
	}
	s.Usage.Record(pkg, 1, s.Now(), 0)
	return nil
}

// actions: atalhos que abrem telas do sistema.
var actions = map[string][]string{
	"settings":  {"start", "-a", "android.settings.SETTINGS"},
	"wifi":      {"start", "-a", "android.settings.WIFI_SETTINGS"},
	"bluetooth": {"start", "-a", "android.settings.BLUETOOTH_SETTINGS"},
	"hdmi":      {"start", "-n", "com.android.rockchip.camera2/.RockchipCamera2"}, // entrada HDMI (rk628) do HY300
}

func (s *Server) action(w http.ResponseWriter, r *http.Request) {
	var b struct{ Name string }
	if !readJSON(w, r, &b) {
		return
	}
	args, ok := actions[b.Name]
	if !ok {
		http.Error(w, "ação desconhecida", http.StatusBadRequest)
		return
	}
	if _, err := s.Runner.Run(r.Context(), "am", args...); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}


// observedMinGap: app em tela visto pelo painel conta no maximo a cada 5 min.
const observedMinGap = 5 * time.Minute
