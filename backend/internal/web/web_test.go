package web

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	dist := fstest.MapFS{
		"index.html":          {Data: []byte("<app>")},
		"sw.js":               {Data: []byte("sw")},
		"assets/app-123.js":   {Data: []byte("js")},
		"pixel/manifest.json": {Data: []byte("builtin")},
		"pixel/rooms.png":     {Data: []byte("builtin-png")},
	}
	external := fstest.MapFS{"manifest.json": {Data: []byte("external")}}
	h := newHandler(dist, external)

	tests := []struct {
		method, path string
		status       int
		body, cache  string
	}{
		{"GET", "/", 200, "<app>", "no-cache"},
		{"GET", "/join/abc", 200, "<app>", "no-cache"},
		{"GET", "/sw.js", 200, "sw", "no-cache"},
		{"GET", "/assets/app-123.js", 200, "js", "immutable"},
		{"GET", "/assets/gone.js", 404, "", ""},
		{"GET", "/pixel/manifest.json", 200, "external", "no-cache"},
		{"GET", "/pixel/rooms.png", 200, "builtin-png", "no-cache"},
		{"GET", "/../../etc/passwd", 200, "<app>", "no-cache"},
		{"POST", "/", 405, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, "http://x"+tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.body) {
				t.Errorf("body = %q, want %q", rec.Body, tt.body)
			}
			if !strings.Contains(rec.Header().Get("Cache-Control"), tt.cache) {
				t.Errorf("cache = %q, want %q", rec.Header().Get("Cache-Control"), tt.cache)
			}
		})
	}
}
