package api

import (
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
)

// Tipos dos arquivos que o build do painel deixa so em gzip (scripts/gz.mjs).
var gzTypes = map[string]string{
	".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".html": "text/html; charset=utf-8",
	".svg": "image/svg+xml", ".json": "application/json", ".webmanifest": "application/manifest+json",
}

// static serve o painel; rotas desconhecidas caem no index.html (SPA), menos em assets/:
// um pedaco de uma versao antiga tem de dar 404, nao HTML no lugar de JS.
func (s *Server) static() http.Handler {
	files := http.FileServerFS(s.Web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "frame-ancestors 'none'")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" {
			p = "index.html"
		}
		asset := strings.HasPrefix(p, "assets/")
		if !s.hasWeb(p) {
			if asset {
				w.Header().Set("Cache-Control", "no-store")
				http.NotFound(w, r)
				return
			}
			p = "index.html"
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		if asset {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if gz, err := s.Web.Open(p + ".gz"); err == nil {
			defer gz.Close()
			serveGz(w, r, gz, gzTypes[path.Ext(p)])
			return
		}
		files.ServeHTTP(w, r)
	})
}

func (s *Server) hasWeb(p string) bool {
	for _, n := range []string{p, p + ".gz"} {
		if _, err := fs.Stat(s.Web, n); err == nil {
			return true
		}
	}
	return false
}

// serveGz manda o arquivo ja comprimido (custo zero de CPU no projetor); so descomprime
// para quem nao aceita gzip.
func serveGz(w http.ResponseWriter, r *http.Request, f fs.File, ctype string) {
	h := w.Header()
	if ctype != "" {
		h.Set("Content-Type", ctype)
	}
	h.Set("Vary", "Accept-Encoding")
	var body io.Reader = f
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		if st, err := f.Stat(); err == nil {
			h.Set("Content-Length", strconv.FormatInt(st.Size(), 10))
		}
	} else {
		zr, err := gzip.NewReader(f)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		body = zr
	}
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, body)
	}
}
