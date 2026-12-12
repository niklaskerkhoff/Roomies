package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"roomies/internal/http/api"
	"roomies/internal/store"
)

// problem is an error that is rendered as RFC 9457 problem details.
type problem struct {
	status int
	code   string
	detail string
	// retryAfter is when a refused request may be sent again.
	retryAfter time.Duration
}

func (p *problem) Error() string { return p.code }

func newProblem(status int, code string) *problem { return &problem{status: status, code: code} }

func invalid(detail string) *problem {
	return &problem{status: http.StatusBadRequest, code: "invalid_request", detail: detail}
}

var (
	errUnauthenticated = newProblem(http.StatusUnauthorized, "unauthenticated")
	errForbidden       = newProblem(http.StatusForbidden, "forbidden")
	errNotFound        = newProblem(http.StatusNotFound, "not_found")
)

func writeProblem(w http.ResponseWriter, p *problem) {
	body := api.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(p.status),
		Status: p.status,
		Code:   p.code,
	}
	if p.detail != "" {
		body.Detail = &p.detail
	}
	if p.retryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(p.retryAfter.Seconds()))))
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.status)
	_ = json.NewEncoder(w).Encode(body)
}

// handleError renders errors returned by handlers. Unknown errors are logged and hidden.
func handleError(w http.ResponseWriter, r *http.Request, err error) {
	var p *problem
	if store.IsInvalidText(err) {
		p = invalid("the request contains invalid characters")
	} else if !errors.As(err, &p) {
		// The route instead of the path, which may contain a secret token.
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "route", r.Pattern, "err", err)
		p = newProblem(http.StatusInternalServerError, "internal")
	}
	writeProblem(w, p)
}

// handleRequestError renders errors from decoding parameters and bodies.
func handleRequestError(w http.ResponseWriter, _ *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeProblem(w, newProblem(http.StatusRequestEntityTooLarge, "too_large"))
		return
	}
	writeProblem(w, invalid(err.Error()))
}
