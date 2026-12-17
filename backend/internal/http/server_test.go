package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"roomies/internal/config"
	httpapi "roomies/internal/http"
	"roomies/internal/testdb"
)

func TestHealth(t *testing.T) {
	s := testdb.New(t)
	base, _ := url.Parse("http://localhost:8080")
	h := httpapi.New(httpapi.Deps{Config: config.Config{BaseURL: base}, Store: s}).Handler()

	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	if rec := get("/healthz"); rec.Code != http.StatusOK {
		t.Errorf("healthz = %d %s", rec.Code, rec.Body)
	}
	rec := get("/api/v1/nope")
	// Unknown API routes are denied like any other route without a session.
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("unknown route = %d %v", rec.Code, rec.Header())
	}
	s.Close()
	if rec := get("/healthz"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("healthz without database = %d", rec.Code)
	}
}
