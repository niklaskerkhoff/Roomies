// Package web serves the built PWA and the sprite assets.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

//go:embed all:dist
var embedded embed.FS

// spritePrefix is the URL prefix of the sprite manifest and its sheets.
const spritePrefix = "/pixel/"

// Handler serves the embedded PWA. Files in assetDir (optional) take precedence
// over the built-in placeholder sprites below /pixel/.
func Handler(assetDir string) http.Handler {
	dist, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err) // the directory is embedded at compile time
	}
	var external fs.FS
	if info, err := os.Stat(assetDir); assetDir != "" && err == nil && info.IsDir() {
		external = os.DirFS(assetDir)
	}
	return newHandler(dist, external)
}

func newHandler(dist, external fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}

		if sprite, ok := strings.CutPrefix("/"+name, spritePrefix); ok && external != nil && isFile(external, sprite) {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, external, sprite)
			return
		}
		if isFile(dist, name) && name != "index.html" {
			w.Header().Set("Cache-Control", cacheControl(name))
			if path.Ext(name) == ".webmanifest" { // unknown to Go
				w.Header().Set("Content-Type", "application/manifest+json")
			}
			http.ServeFileFS(w, r, dist, name)
			return
		}
		// Missing files are real 404s; everything else is a client-side route.
		if path.Ext(name) != "" && name != "index.html" {
			http.NotFound(w, r)
			return
		}
		index, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			http.Error(w, "the web app is not part of this build", http.StatusNotFound)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	})
}

// cacheControl allows long caching only for content-hashed build output.
func cacheControl(name string) string {
	if strings.HasPrefix(name, "assets/") {
		return "public, max-age=31536000, immutable"
	}
	return "no-cache"
}

func isFile(fsys fs.FS, name string) bool {
	info, err := fs.Stat(fsys, name)
	return err == nil && !info.IsDir()
}
