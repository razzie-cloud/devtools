package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed templates.html
var Templates string

//go:embed static
var files embed.FS

func ServeStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(405)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	info, e := fs.Stat(files, name)
	if e != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=300")
	http.FileServer(http.FS(files)).ServeHTTP(w, r)
}
