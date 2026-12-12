package httpapi_test

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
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
