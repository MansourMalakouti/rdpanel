package arinaupdate

import (
	"embed"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// vazirmatnFiles holds the Vazirmatn webfonts (SIL OFL 1.1, see
// vazirmatn/OFL.txt) used by the public download page, so it renders
// correctly even on a machine that never had the font installed.
//
//go:embed vazirmatn/*.woff2
var vazirmatnFiles embed.FS

// RegisterFonts serves the embedded Vazirmatn weights at /download/fonts/*.
func RegisterFonts(r chi.Router) {
	r.Get("/download/fonts/{file}", func(w http.ResponseWriter, req *http.Request) {
		name := chi.URLParam(req, "file")
		if !strings.HasPrefix(name, "Vazirmatn-") || !strings.HasSuffix(name, ".woff2") ||
			strings.ContainsAny(name, "/\\") {
			http.NotFound(w, req)
			return
		}
		data, err := vazirmatnFiles.ReadFile("vazirmatn/" + name)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "font/woff2")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		_, _ = w.Write(data)
	})
}
