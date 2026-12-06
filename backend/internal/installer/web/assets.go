package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// dist enthält die gebaute Seite (make web-installer); im Repository liegt nur .gitkeep.
//
//go:embed all:dist
var distFS embed.FS

// Site liefert die eingebettete Seite.
func Site() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	return siteFrom(sub)
}

func siteFrom(fsys fs.FS) http.Handler {
	if _, err := fs.Stat(fsys, "index.html"); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "Seite nicht gebaut (make web-installer)", http.StatusServiceUnavailable)
		})
	}
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		if p != "" {
			if st, err := fs.Stat(fsys, p); err == nil && !st.IsDir() {
				files.ServeHTTP(w, r)
				return
			}
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		files.ServeHTTP(w, r2)
	})
}

// Routes verbindet API und Seite hinter dem Zugriffsfilter.
func (s *Server) Routes(acc *Access) http.Handler { return s.routes(acc, Site()) }

func (s *Server) routes(acc *Access, site http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", s.Handler())
	mux.Handle("/", site)
	return acc.Middleware(mux)
}
