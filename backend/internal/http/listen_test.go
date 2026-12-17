package httpapi_test

import (
	"context"
	"net"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	httpapi "roomies/internal/http"
)

func TestSecurityHeaders(t *testing.T) {
	https := newEnv(t).anonymous()
	header := https.send("GET", "/config", nil).Header()
	for name, want := range map[string]string{
		"Content-Security-Policy":    "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self' wss://wg.example.com; worker-src 'self'; manifest-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; object-src 'none'",
		"Strict-Transport-Security":  "max-age=31536000",
		"Cross-Origin-Opener-Policy": "same-origin",
		"X-Content-Type-Options":     "nosniff",
		"X-Frame-Options":            "DENY",
		"Referrer-Policy":            "no-referrer",
		"Cache-Control":              "no-store",
	} {
		if got := header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if !strings.Contains(header.Get("Permissions-Policy"), "camera=()") {
		t.Error("Permissions-Policy is missing")
	}
}

func TestNoHSTSWithoutHTTPS(t *testing.T) {
	e := newEnvWith(t, func(d *httpapi.Deps) { d.Config.BaseURL, _ = url.Parse("http://localhost:8080") })
	header := e.anonymous().send("GET", "/config", nil).Header()
	if got := header.Get("Strict-Transport-Security"); got != "" {
		t.Errorf("Strict-Transport-Security = %q", got)
	}
	if !strings.Contains(header.Get("Content-Security-Policy"), "ws://localhost:8080") {
		t.Error("the WebSocket is not allowed")
	}
}

// The timeouts for requests must not cut WebSockets.
func TestWebSocketOutlivesTimeouts(t *testing.T) {
	f := newFlat(t, "Anna")
	srv := httpapi.NewHTTPServer("", f.h)
	if srv.ReadTimeout == 0 || srv.WriteTimeout == 0 || srv.MaxHeaderBytes == 0 {
		t.Error("timeouts are missing")
	}
	srv.ReadTimeout, srv.WriteTimeout = 100*time.Millisecond, 100*time.Millisecond
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(l) }()
	defer func() { _ = srv.Close() }()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	conn, res, err := websocket.Dial(ctx, "http://"+l.Addr().String()+"/api/v1/ws?household="+f.id.String(),
		&websocket.DialOptions{HTTPHeader: map[string][]string{"Authorization": {"Bearer " + f.clients[0].token}}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}
	defer func() { _ = conn.CloseNow() }()
	go func() {
		time.Sleep(400 * time.Millisecond)
		f.clients[0].send("PATCH", f.path, obj{"name": "Villa"})
	}()
	if _, msg, err := conn.Read(ctx); err != nil || !strings.Contains(string(msg), "household") {
		t.Errorf("message = %q, err = %v", msg, err)
	}
}
