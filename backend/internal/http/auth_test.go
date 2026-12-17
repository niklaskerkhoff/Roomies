package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"roomies/internal/http/api"
)

func TestRegisterValidation(t *testing.T) {
	e := newEnv(t)
	e.register("Anna")
	body := func(email, password, name string) obj {
		return obj{"email": email, "password": password, "displayName": name}
	}
	a := e.anonymous()
	a.fails("POST", "/auth/register", body(" ANNA@example.com ", testPassword, "A"), 409, "email_taken")
	a.fails("POST", "/auth/register", body("nope", testPassword, "A"), 400, "invalid_email")
	a.fails("POST", "/auth/register", body("b@example.com", "short", "A"), 400, "password_too_short")
	a.fails("POST", "/auth/register", body("b@example.com", "Password123", "A"), 400, "password_too_common")
	a.fails("POST", "/auth/register", body("b@example.com", "ich-bin-berta", "Berta"), 400, "password_too_personal")
	a.fails("POST", "/auth/register", body("b@example.com", testPassword, "  "), 400, "invalid_request")
	a.fails("POST", "/auth/register", nil, 400, "invalid_request")
}

func TestBearerSession(t *testing.T) {
	e := newEnv(t)
	e.register("Anna")
	login := func(email, password string) obj {
		return obj{"email": email, "password": password, "transport": "bearer"}
	}
	e.anonymous().fails("POST", "/auth/login", login("anna@example.com", "wrong"), 401, "invalid_credentials")
	e.anonymous().fails("POST", "/auth/login", login("nobody@example.com", "wrong"), 401, "invalid_credentials")

	var s api.Session
	e.anonymous().do("POST", "/auth/login", login("Anna@Example.com", testPassword), 200, &s)
	c := client{e: e, token: s.Token.MustGet()}

	var me api.Me
	c.do("GET", "/me", nil, 200, &me)
	if me.User.DisplayName != "Anna" || len(me.Households) != 0 {
		t.Errorf("me = %+v", me)
	}
	var u api.User
	c.do("PATCH", "/me", obj{"displayName": "Anni"}, 200, &u)
	if u.DisplayName != "Anni" {
		t.Errorf("renamed user = %+v", u)
	}

	c.do("POST", "/auth/logout", nil, 204, nil)
	c.fails("GET", "/me", nil, 401, "unauthenticated")
}

func TestSessionExpires(t *testing.T) {
	e := newEnv(t)
	c := e.register("Anna")
	for range 3 { // used regularly
		e.advanceDays(29)
		c.do("GET", "/me", nil, 200, nil)
	}
	e.advanceDays(4)
	c.fails("GET", "/me", nil, 401, "unauthenticated")

	idle := e.login("anna@example.com", testPassword)
	e.advanceDays(30)
	idle.fails("GET", "/me", nil, 401, "unauthenticated")
}

func TestCookieSessionAndCSRF(t *testing.T) {
	e := newEnv(t)
	send := func(method, path, body string, cookie *http.Cookie, headers ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "https://wg.example.com/api/v1"+path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		for i := 0; i < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		return rec
	}

	rec := send("POST", "/auth/register", `{"email":"a@example.com","password":"`+testPassword+`","displayName":"A"}`, nil)
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"token":null`) {
		t.Fatalf("register = %d %s", rec.Code, rec.Body)
	}
	cookie := rec.Result().Cookies()[0]
	if cookie.Name != "__Host-roomies_session" || cookie.Domain != "" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Errorf("cookie attributes: %+v", cookie)
	}
	plain := &http.Cookie{Name: cookie.Name, Value: cookie.Value}

	tests := []struct {
		name    string
		method  string
		headers []string
		want    int
	}{
		{"same origin", "PATCH", []string{"Sec-Fetch-Site", "same-origin"}, 200},
		{"own origin without fetch metadata", "PATCH", []string{"Origin", "https://wg.example.com"}, 200},
		{"cross site", "PATCH", []string{"Sec-Fetch-Site", "cross-site", "Origin", "https://evil.example"}, 403},
		{"foreign origin without fetch metadata", "PATCH", []string{"Origin", "https://evil.example"}, 403},
		{"reading is not blocked", "GET", []string{"Sec-Fetch-Site", "cross-site"}, 200},
	}
	for _, tt := range tests {
		body := ""
		if tt.method == "PATCH" {
			body = `{"displayName":"B"}`
		}
		if rec := send(tt.method, "/me", body, plain, tt.headers...); rec.Code != tt.want {
			t.Errorf("%s: %d %s", tt.name, rec.Code, rec.Body)
		}
	}

	// A cookie session token must not work as a bearer token.
	if rec := send("GET", "/me", "", nil, "Authorization", "Bearer "+cookie.Value); rec.Code != 401 {
		t.Errorf("cookie token as bearer = %d", rec.Code)
	}
	rec = send("POST", "/auth/logout", "", plain)
	if rec.Code != 204 || rec.Result().Cookies()[0].MaxAge >= 0 {
		t.Errorf("logout = %d %v", rec.Code, rec.Header())
	}
	if rec := send("GET", "/me", "", plain); rec.Code != 401 {
		t.Errorf("after logout = %d", rec.Code)
	}
}
