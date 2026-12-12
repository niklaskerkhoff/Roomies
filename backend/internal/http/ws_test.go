package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestWebSocket(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	stranger := newHouseholdOf(f, "Eve")
	srv := httptest.NewServer(f.h)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dial := func(c client, household, origin string) (*websocket.Conn, int) {
		header := http.Header{}
		if c.token != "" {
			header.Set("Authorization", "Bearer "+c.token)
		}
		if origin != "" {
			header.Set("Origin", origin)
		}
		conn, res, err := websocket.Dial(ctx, srv.URL+"/api/v1/ws?household="+household, &websocket.DialOptions{HTTPHeader: header})
		if res == nil {
			t.Fatal(err)
		}
		if res.Body != nil {
			_ = res.Body.Close()
		}
		return conn, res.StatusCode
	}

	for name, tt := range map[string]struct {
		c                 client
		household, origin string
		want              int
	}{
		"anonymous":      {f.anonymous(), f.id.String(), "", 401},
		"stranger":       {stranger, f.id.String(), "", 403},
		"no household":   {f.clients[0], "", "", 400},
		"foreign origin": {f.clients[0], f.id.String(), "https://evil.example", 403},
		"own origin":     {f.clients[0], f.id.String(), "https://wg.example.com", 101},
	} {
		conn, status := dial(tt.c, tt.household, tt.origin)
		if status != tt.want {
			t.Errorf("%s: status = %d, want %d", name, status, tt.want)
		}
		if conn != nil {
			_ = conn.CloseNow()
		}
	}

	conn, _ := dial(f.clients[1], f.id.String(), "")
	defer func() { _ = conn.CloseNow() }()
	expect := func(want string) {
		t.Helper()
		_, msg, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var e struct{ Type, HouseholdID string }
		if err := json.Unmarshal(msg, &e); err != nil || e.Type != want || e.HouseholdID != f.id.String() {
			t.Errorf("event = %s, want %s", msg, want)
		}
	}
	task := f.createTask("Putzen", nil)
	expect("task.updated")
	done := f.complete(f.clients[0], task.Id)
	expect("task.completed")
	f.clients[0].do("POST", f.path+"/completions/"+done.Id.String()+"/undo", nil, 200, nil)
	expect("completion.undone")
	f.clients[0].do("POST", f.path+"/shopping", obj{"name": "Milch"}, 201, nil)
	expect("shopping.changed")
	f.clients[0].do("POST", f.path+"/absences", obj{"startDate": "2026-03-02"}, 201, nil)
	expect("absence.changed")
	f.clients[0].do("PATCH", f.path, obj{"name": "Villa"}, 200, nil)
	expect("household.changed")
	f.clients[0].do("PATCH", "/me", obj{"displayName": "Anni"}, 200, nil)
	expect("member.changed")

	// Whoever moves out is disconnected.
	f.clients[0].do("PATCH", f.path+"/members/"+f.members[1].String(), obj{"leftAt": "2026-03-02"}, 200, nil)
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			if status := websocket.CloseStatus(err); status != websocket.StatusPolicyViolation {
				t.Errorf("after moving out: status = %d, err = %v", status, err)
			}
			break
		}
	}
}
