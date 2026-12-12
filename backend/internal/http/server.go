// Package httpapi implements the HTTP API generated from api/openapi.yaml.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/netip"
	"runtime/debug"
	"strings"
	"time"

	"github.com/google/uuid"

	"roomies/internal/account"
	"roomies/internal/audit"
	"roomies/internal/auth"
	"roomies/internal/config"
	"roomies/internal/http/api"
	"roomies/internal/notify"
	"roomies/internal/realtime"
	"roomies/internal/store"
	"roomies/internal/store/db"
	"roomies/internal/web"
)

const maxBodyBytes = 1 << 20

// Server implements api.StrictServerInterface.
type Server struct {
	cfg    config.Config
	store  *store.Store
	tokens auth.Tokens
	hub    *realtime.Hub
	notify *notify.Service
	reset  account.ResetDelivery
	now    func() time.Time
	ping   time.Duration
}

var _ api.StrictServerInterface = (*Server)(nil)

// Deps are the collaborators of the Server.
type Deps struct {
	Config config.Config
	Store  *store.Store
	Hub    *realtime.Hub   // optional, to shut it down from outside
	Notify *notify.Service // defaults to a service that sends nothing
	// Reset delivers reset links, nil if the operator does that.
	Reset account.ResetDelivery
	Now   func() time.Time // defaults to time.Now
	// PingInterval is how often WebSocket clients are checked, 30 seconds by default.
	PingInterval time.Duration
}

// New creates the API server.
func New(d Deps) *Server {
	s := &Server{cfg: d.Config, store: d.Store, tokens: auth.NewTokens(d.Config.SessionSecret), hub: d.Hub, notify: d.Notify, reset: d.Reset, now: d.Now, ping: d.PingInterval}
	if s.hub == nil {
		s.hub = &realtime.Hub{}
	}
	if s.notify == nil {
		s.notify = notify.NewService(d.Store, notify.Disabled{})
	}
	if s.ping == 0 {
		s.ping = 30 * time.Second
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// Handler returns the root handler: API plus the PWA.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	strict := api.NewStrictHandlerWithOptions(s, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  handleRequestError,
		ResponseErrorHandlerFunc: handleError,
	})
	api.HandlerWithOptions(strict, api.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: handleRequestError})
	mux.HandleFunc("GET /api/v1/ws", s.serveWS)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { writeProblem(w, errNotFound) })
	mux.Handle("/", web.Handler(s.cfg.AssetDir))
	return recoverPanics(logRequests(mux, securityHeaders(limitBody(withClient(s.csrf(s.authenticate(mux)))))))
}

// GetHealth implements GET /healthz.
func (s *Server) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if _, err := s.store.Ping(ctx); err != nil {
		slog.WarnContext(ctx, "health check failed", "err", err)
		return nil, newProblem(http.StatusServiceUnavailable, "database_unavailable")
	}
	return api.GetHealth200JSONResponse{Status: "ok"}, nil
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

// clientInfo describes where a request comes from.
type clientInfo struct {
	ip        netip.Addr
	userAgent string // shortened
}

type clientKey struct{}

func withClient(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), clientKey{}, clientInfo{ip: peerIP(r), userAgent: shortUserAgent(r.UserAgent())})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func peerIP(r *http.Request) netip.Addr {
	addr, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	return addr.Addr().Unmap()
}

// audit records a security relevant event of the current request.
func (s *Server) audit(ctx context.Context, q *db.Queries, action audit.Action, user uuid.UUID, details map[string]any) error {
	return audit.Log(ctx, q, s.now(), audit.Entry{Action: action, UserID: user, IP: client(ctx).ip, Details: details})
}

func client(ctx context.Context) clientInfo {
	c, _ := ctx.Value(clientKey{}).(clientInfo)
	return c
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		// Invite links carry a secret in the path.
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap lets http.ResponseController (and the WebSocket upgrade) reach the connection.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func logRequests(mux *http.ServeMux, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		// The route pattern instead of the path: invite tokens must not end up in logs.
		_, route := mux.Handler(r)
		slog.InfoContext(r.Context(), "request", "route", route, "method", r.Method,
			"status", rec.status, "ms", time.Since(start).Milliseconds())
	})
}

func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.ErrorContext(r.Context(), "panic", "value", v, "stack", string(debug.Stack()))
				writeProblem(w, newProblem(http.StatusInternalServerError, "internal"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
