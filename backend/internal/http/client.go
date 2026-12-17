package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"

	"roomies/internal/ratelimit"
)

// clientInfo describes where a request comes from.
type clientInfo struct {
	ip        netip.Addr
	userAgent string // shortened
}

type clientKey struct{}

func (s *Server) withClient(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), clientKey{}, clientInfo{ip: s.clientIP(r), userAgent: shortUserAgent(r.UserAgent())})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func client(ctx context.Context) clientInfo {
	c, _ := ctx.Value(clientKey{}).(clientInfo)
	return c
}

// clientIP returns the address of the client. X-Forwarded-For can be set by anybody, so
// it only counts as far as trusted proxies have written it.
func (s *Server) clientIP(r *http.Request) netip.Addr {
	ip, err := parseIP(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if !s.trustedProxy(ip) {
		if forwarded[0] != "" {
			s.warnProxy.Do(func() {
				slog.WarnContext(r.Context(), "ignoring X-Forwarded-For, the sender is not in TRUSTED_PROXIES", "sender", ip)
			})
		}
		return ip
	}
	for i := len(forwarded) - 1; i >= 0 && s.trustedProxy(ip); i-- {
		next, err := parseIP(strings.TrimSpace(forwarded[i]))
		if err != nil {
			break
		}
		ip = next
	}
	return ip
}

func (s *Server) trustedProxy(ip netip.Addr) bool {
	for _, p := range s.cfg.TrustedProxies {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// parseIP parses an address with or without a port.
func parseIP(v string) (netip.Addr, error) {
	if withPort, err := netip.ParseAddrPort(v); err == nil {
		return withPort.Addr().Unmap(), nil
	}
	ip, err := netip.ParseAddr(v)
	return ip.Unmap(), err
}

// limitIP counts an attempt of the current client.
func (s *Server) limitIP(ctx context.Context, limit ratelimit.Limit) error {
	return rateLimited(s.limiter.Hit(ctx, limit, ratelimit.IPKey(client(ctx).ip)))
}

// limitRequest counts an API request of the session, or of the client without a session.
func (s *Server) limitRequest(ctx context.Context) error {
	if sess, err := currentSession(ctx); err == nil {
		return rateLimited(s.limiter.Hit(ctx, ratelimit.APIRequests, sess.id.String()))
	}
	return s.limitIP(ctx, ratelimit.APIRequests)
}

func rateLimited(err error) error {
	if exceeded := (*ratelimit.Exceeded)(nil); errors.As(err, &exceeded) {
		return &problem{status: http.StatusTooManyRequests, code: "rate_limited", retryAfter: exceeded.RetryAfter}
	}
	return err
}
