package notify

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"roomies/internal/store"
	"roomies/internal/store/db"
	"roomies/internal/testdb"
)

// browserSubscription creates the keys like a browser does.
func browserSubscription(t *testing.T, endpoint string) Subscription {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	return Subscription{Endpoint: endpoint, P256dh: encode(key.PublicKey().Bytes()), Auth: encode(make([]byte, 16))}
}

func TestWebPush(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := testdb.New(t)
	user, err := st.CreateUser(ctx, db.CreateUserParams{ID: store.NewID(), Email: "a@example.com", PasswordHash: "x", DisplayName: "Anna"})
	if err != nil {
		t.Fatal(err)
	}

	received := 0
	service := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Header.Get("Content-Encoding") != "aes128gcm" || !strings.Contains(r.Header.Get("Authorization"), "vapid") || r.Header.Get("TTL") == "" {
			t.Errorf("headers = %v", r.Header)
		}
		token, _, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("Authorization"), "vapid t="), ",")
		if claims, err := base64.RawURLEncoding.DecodeString(strings.Split(token, ".")[1]); err != nil || !strings.Contains(string(claims), `"sub":"mailto:admin@example.com"`) {
			t.Errorf("claims = %s, %v", claims, err)
		}
		if len(body) == 0 || strings.Contains(string(body), "Putzen") {
			t.Error("the payload must be encrypted")
		}
		switch r.URL.Path {
		case "/gone":
			w.WriteHeader(http.StatusGone)
		case "/broken":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			received++
			w.WriteHeader(http.StatusCreated)
		}
	}))
	defer service.Close()

	public, private, err := GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	push := NewWebPush(st, VAPID{PublicKey: public, PrivateKey: private, Subject: "mailto:admin@example.com"})
	guarded := push.client
	push.client = service.Client()

	session := store.NewID()
	if err := st.CreateSession(ctx, db.CreateSessionParams{
		ID: session, UserID: user.ID, TokenHash: []byte("x"), Kind: "cookie", ExpiresAt: time.Now().Add(time.Hour), Now: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	subscribe := func(path string) {
		t.Helper()
		sub := browserSubscription(t, service.URL+path)
		if err := sub.Validate(); err != nil {
			t.Fatal(err)
		}
		payload, _ := json.Marshal(sub)
		if err := st.UpsertPushSubscription(ctx, db.UpsertPushSubscriptionParams{
			ID: store.NewID(), UserID: user.ID, SessionID: session, Kind: KindWebPush, Endpoint: sub.Endpoint, Payload: payload,
		}); err != nil {
			t.Fatal(err)
		}
	}
	n := Notification{Type: TaskDue, Params: map[string]string{"task": "Putzen"}, URL: "/", Tag: "x"}

	subscribe("/broken")
	if err := push.Notify(ctx, user.ID, n); err == nil {
		t.Error("no error although nothing was delivered")
	}
	subscribe("/gone")
	subscribe("/ok")
	if err := push.Notify(ctx, user.ID, n); err != nil || received != 1 {
		t.Errorf("err = %v, received = %d", err, received)
	}
	left, err := st.ListPushSubscriptions(ctx, db.ListPushSubscriptionsParams{UserID: user.ID, Kind: KindWebPush})
	if err != nil || len(left) != 2 {
		t.Errorf("subscriptions left = %d, %v; the expired one must be removed", len(left), err)
	}

	// The real client refuses the local test server.
	push.client = guarded
	if err := push.Notify(ctx, user.ID, n); err == nil || !strings.Contains(err.Error(), "not public") || received != 1 {
		t.Errorf("internal address: err = %v, received = %d", err, received)
	}
}

func TestSubscriptionValidate(t *testing.T) {
	valid := browserSubscription(t, "https://push.example.com/abc")
	for name, change := range map[string]func(*Subscription){
		"http":        func(s *Subscription) { s.Endpoint = "http://push.example.com/abc" },
		"no host":     func(s *Subscription) { s.Endpoint = "https:///abc" },
		"credentials": func(s *Subscription) { s.Endpoint = "https://a:b@push.example.com" },
		"not a URL":   func(s *Subscription) { s.Endpoint = "::" },
		"short key":   func(s *Subscription) { s.P256dh = "abc" },
		"no auth":     func(s *Subscription) { s.Auth = "" },
	} {
		s := valid
		change(&s)
		if s.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestIsPublic(t *testing.T) {
	for ip, want := range map[string]bool{
		"142.250.74.110": true, "2a00:1450:4001:82b::200a": true,
		"127.0.0.1": false, "10.1.2.3": false, "172.17.0.1": false, "192.168.1.1": false, "169.254.169.254": false, "100.64.0.1": false,
		"0.0.0.0": false, "::1": false, "fd00::1": false, "fe80::1": false, "::ffff:127.0.0.1": false,
	} {
		if got := isPublic(netip.MustParseAddr(ip)); got != want {
			t.Errorf("isPublic(%s) = %v", ip, got)
		}
	}
}
