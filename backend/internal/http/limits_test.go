package httpapi_test

import (
	"net/http/httptest"
	"net/netip"
	"strconv"
	"testing"
	"time"

	httpapi "roomies/internal/http"
)

// limited expects a 429 and returns the waiting time.
func (c client) limited(method, path string, body any) time.Duration {
	c.e.t.Helper()
	rec := c.send(method, path, body)
	if rec.Code != 429 {
		c.e.t.Fatalf("%s %s = %d, want 429: %s", method, path, rec.Code, rec.Body)
	}
	seconds, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || seconds <= 0 {
		c.e.t.Fatalf("Retry-After = %q", rec.Header().Get("Retry-After"))
	}
	return time.Duration(seconds) * time.Second
}

func TestLoginLock(t *testing.T) {
	e := newEnv(t)
	e.register("Anna")
	// Known and unknown addresses must behave in exactly the same way.
	var answers [2][]string
	for i, email := range []string{"anna@example.com", "nobody@example.com"} {
		body := obj{"email": email, "password": "falsch-geraten"}
		for range 5 {
			rec := e.anonymous().send("POST", "/auth/login", body) // from different addresses
			answers[i] = append(answers[i], strconv.Itoa(rec.Code)+rec.Body.String())
		}
		rec := e.anonymous().send("POST", "/auth/login", body)
		answers[i] = append(answers[i], strconv.Itoa(rec.Code)+rec.Body.String()+rec.Header().Get("Retry-After"))
		if rec.Code != 429 {
			t.Fatalf("%s is not locked: %d", email, rec.Code)
		}
	}
	for i := range answers[0] {
		if answers[0][i] != answers[1][i] {
			t.Errorf("attempt %d: %q for a known, %q for an unknown address", i+1, answers[0][i], answers[1][i])
		}
	}

	right := obj{"email": "anna@example.com", "password": testPassword}
	if wait := e.anonymous().limited("POST", "/auth/login", right); wait != time.Minute {
		t.Errorf("locked for %v, want 1m", wait)
	}
	e.now = e.now.Add(time.Minute)
	e.login("anna@example.com", testPassword)
	// The success resets the counter.
	for range 5 {
		e.anonymous().fails("POST", "/auth/login", obj{"email": "anna@example.com", "password": "falsch-geraten"}, 401, "invalid_credentials")
	}
}

func TestAccountLockIncludesPasswordChecks(t *testing.T) {
	e := newEnv(t)
	anna := e.register("Anna")
	wrong := obj{"currentPassword": "falsch-geraten", "newPassword": "stuhl-fenster-9"}
	for range 5 {
		anna.fails("POST", "/me/password", wrong, 403, "wrong_password")
	}
	anna.limited("POST", "/me/password", wrong)
	anna.limited("POST", "/me/delete", obj{"currentPassword": testPassword})
	e.anonymous().limited("POST", "/auth/login", obj{"email": "anna@example.com", "password": testPassword})
}

func TestFailedLoginsPerAddress(t *testing.T) {
	e := newEnv(t)
	e.register("Anna")
	c := e.anonymous()
	for i := range 19 {
		c.fails("POST", "/auth/login", obj{"email": strconv.Itoa(i) + "@example.com", "password": "falsch-geraten"}, 401, "invalid_credentials")
	}
	right := obj{"email": "anna@example.com", "password": testPassword}
	for range 3 {
		c.do("POST", "/auth/login", right, 200, nil) // successes do not count
	}
	c.fails("POST", "/auth/login", obj{"email": "x@example.com", "password": "falsch-geraten"}, 401, "invalid_credentials")
	c.limited("POST", "/auth/login", right)
	e.login("anna@example.com", testPassword) // from elsewhere
	e.now = e.now.Add(15 * time.Minute)
	c.do("POST", "/auth/login", right, 200, nil)
}

func TestRegistrationLimit(t *testing.T) {
	e := newEnv(t)
	c := e.anonymous()
	body := func(i int, password string) obj {
		return obj{"email": strconv.Itoa(i) + "@example.com", "password": password, "displayName": "Anna"}
	}
	for range 6 {
		c.fails("POST", "/auth/register", body(0, "password123"), 400, "password_too_common") // does not count
	}
	for i := range 5 {
		c.do("POST", "/auth/register", body(i, testPassword), 201, nil)
	}
	if wait := c.limited("POST", "/auth/register", body(6, testPassword)); wait != time.Hour {
		t.Errorf("wait = %v, want 1h", wait)
	}
	e.anonymous().do("POST", "/auth/register", body(6, testPassword), 201, nil)
}

func TestSecretLinkLimits(t *testing.T) {
	e := newEnv(t)
	anna := e.register("Anna")
	for _, tt := range []struct {
		c            client
		method, path string
		body         any
	}{
		{e.anonymous(), "GET", "/invites/guess", nil},
		{anna, "POST", "/invites/guess/accept", nil},
		{e.anonymous(), "GET", "/auth/password-reset/guess", nil},
		{e.anonymous(), "POST", "/auth/password-reset/guess", obj{"password": testPassword}},
		{e.anonymous(), "POST", "/auth/password-reset/request", obj{"email": "anna@example.com"}},
	} {
		for range 10 {
			if rec := tt.c.send(tt.method, tt.path, tt.body); rec.Code == 429 {
				t.Fatalf("%s %s was refused too early", tt.method, tt.path)
			}
		}
		if wait := tt.c.limited(tt.method, tt.path, tt.body); wait != 15*time.Minute {
			t.Errorf("%s %s: wait = %v", tt.method, tt.path, wait)
		}
	}
}

func TestRequestLimit(t *testing.T) {
	e := newEnv(t)
	anna, ben, guest := e.register("Anna"), e.register("Ben"), e.anonymous()
	ben.ip = anna.ip // same flat, same address
	e.now = e.now.Add(time.Minute)
	for range 300 {
		anna.do("GET", "/me", nil, 200, nil)
		guest.do("GET", "/config", nil, 200, nil)
	}
	anna.limited("GET", "/me", nil)
	guest.limited("GET", "/config", nil)
	ben.do("GET", "/me", nil, 200, nil)
	e.now = e.now.Add(time.Minute)
	anna.do("GET", "/me", nil, 200, nil)
}

func TestClientIP(t *testing.T) {
	e := newEnvWith(t, func(d *httpapi.Deps) {
		d.Config.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("2001:db8:ffff::/48")}
	})
	for _, tt := range []struct {
		name, peer string
		forwarded  []string
		want       string
	}{
		{"direct", "203.0.113.9:1", nil, "203.0.113.9"},
		{"spoofed without proxy", "203.0.113.9:1", []string{"198.51.100.1"}, "203.0.113.9"},
		{"behind the proxy", "172.18.0.1:1", []string{"198.51.100.1"}, "198.51.100.1"},
		{"proxy without header", "172.18.0.1:1", nil, "172.18.0.1"},
		{"spoofed through the proxy", "172.18.0.1:1", []string{"1.1.1.1, 198.51.100.1"}, "198.51.100.1"},
		{"spoofed trusted address", "172.18.0.1:1", []string{"172.18.0.9, 198.51.100.1"}, "198.51.100.1"},
		{"two proxies", "172.18.0.1:1", []string{"1.1.1.1, 198.51.100.1, 172.18.0.5"}, "198.51.100.1"},
		{"several headers", "172.18.0.1:1", []string{"1.1.1.1", "198.51.100.1"}, "198.51.100.1"},
		{"with port", "172.18.0.1:1", []string{"198.51.100.1:4711"}, "198.51.100.1"},
		{"garbage", "172.18.0.1:1", []string{"198.51.100.1, unknown"}, "172.18.0.1"},
		{"mapped peer", "[::ffff:172.18.0.1]:1", []string{"198.51.100.1"}, "198.51.100.1"},
		{"IPv6", "[2001:db8:ffff::1]:1", []string{"2001:db8:1::1"}, "2001:db8:1::1"},
	} {
		req := httptest.NewRequest("POST", "https://wg.example.com/api/v1/auth/password-reset/request", nil)
		req.RemoteAddr = tt.peer
		for _, v := range tt.forwarded {
			req.Header.Add("X-Forwarded-For", v)
		}
		if got := httpapi.ClientIP(e.server, req); got.String() != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
	}
}
