package httpapi_test

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestHouseholdIsolation walks every operation of the OpenAPI spec below /households/{hid}
// and checks that strangers and anonymous callers are rejected.
func TestHouseholdIsolation(t *testing.T) {
	f := newFlat(t, "Anna")
	stranger := newHouseholdOf(f, "Eve")

	spec, err := os.ReadFile("../../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	pathLine := regexp.MustCompile(`^  /api/v1(/households/\{hid\}\S*):$`)
	methodLine := regexp.MustCompile(`^    (get|post|put|patch|delete):$`)
	param := regexp.MustCompile(`\{\w+\}`)

	path, checked := "", 0
	for line := range strings.SplitSeq(string(spec), "\n") {
		if strings.HasPrefix(line, "  /") {
			path = ""
		}
		if m := pathLine.FindStringSubmatch(line); m != nil {
			path = strings.ReplaceAll(m[1], "{hid}", f.id.String())
			path = param.ReplaceAllString(path, f.members[0].String())
		}
		m := methodLine.FindStringSubmatch(line)
		if m == nil || path == "" {
			continue
		}
		method := strings.ToUpper(m[1])
		var body any
		if method != http.MethodGet && method != http.MethodDelete {
			body = obj{}
		}
		stranger.fails(method, path, body, 403, "forbidden")
		f.anonymous().fails(method, path, body, 401, "unauthenticated")
		checked++
	}
	if checked < 20 {
		t.Fatalf("only %d operations checked, is the spec layout still matched?", checked)
	}
}

// newHouseholdOf registers a user who is admin of a different household.
func newHouseholdOf(f *flat, name string) client {
	c := f.register(name)
	c.do("POST", "/households", obj{"name": "Other"}, 201, nil)
	return c
}

// TestOnlyListedOperationsArePublic makes sure that no new endpoint is public by accident.
func TestOnlyListedOperationsArePublic(t *testing.T) {
	e := newEnv(t)
	public := map[string]bool{
		"POST /auth/register": true, "POST /auth/login": true, "POST /auth/password-reset/request": true,
		"GET /auth/password-reset/{token}": true, "POST /auth/password-reset/{token}": true,
		"GET /config": true, "GET /invites/{token}": true,
	}
	spec, err := os.ReadFile("../../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`(?m)^  /api/v1(/\S*):$|^    (get|post|put|patch|delete):$`)
	path, checked := "", 0
	for _, m := range line.FindAllStringSubmatch(string(spec), -1) {
		if m[1] != "" {
			path = m[1]
			continue
		}
		operation := strings.ToUpper(m[2]) + " " + path
		target := regexp.MustCompile(`\{\w+\}`).ReplaceAllString(path, uuid.NewString())
		rec := e.anonymous().send(strings.ToUpper(m[2]), target, obj{})
		if (rec.Code == http.StatusUnauthorized) == public[operation] && operation != "POST /auth/login" {
			t.Errorf("%s answers %d without a session", operation, rec.Code)
		}
		checked++
	}
	if checked < 50 {
		t.Fatalf("only %d operations checked", checked)
	}
}
