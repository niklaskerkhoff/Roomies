package httpapi

import (
	"net/http"
	"net/netip"
)

// ClientIP exposes the detection of the client address to tests.
func ClientIP(s *Server, r *http.Request) netip.Addr { return s.clientIP(r) }
