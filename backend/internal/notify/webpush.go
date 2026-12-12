package notify

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/google/uuid"

	"roomies/internal/store"
	"roomies/internal/store/db"
)

// KindWebPush marks subscriptions of the browser's Push API.
const KindWebPush = "webpush"

// Subscription is what a browser returns when a user subscribes.
type Subscription struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

// Validate checks a subscription received from a client.
func (s Subscription) Validate() error {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(s.Endpoint) > 2000 {
		return errors.New("endpoint must be an https URL")
	}
	if key, err := decodeKey(s.P256dh); err != nil || len(key) != 65 {
		return errors.New("p256dh must be an uncompressed P-256 key")
	}
	if key, err := decodeKey(s.Auth); err != nil || len(key) != 16 {
		return errors.New("auth must have 16 bytes")
	}
	return nil
}

func decodeKey(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }

// VAPID identifies this server to push services.
type VAPID struct {
	PublicKey, PrivateKey, Subject string
}

// GenerateVAPIDKeys creates a new key pair.
func GenerateVAPIDKeys() (public, private string, err error) {
	private, public, err = webpush.GenerateVAPIDKeys()
	return public, private, err
}

// WebPush delivers notifications through the push services of browsers.
type WebPush struct {
	store  *store.Store
	vapid  VAPID
	client *http.Client
}

// NewWebPush creates the Notifier for browsers.
func NewWebPush(st *store.Store, vapid VAPID) *WebPush {
	// The library adds the scheme to addresses itself.
	vapid.Subject = strings.TrimPrefix(vapid.Subject, "mailto:")
	return &WebPush{store: st, vapid: vapid, client: publicClient()}
}

// Notify implements Notifier. It fails only if no device could be reached.
func (w *WebPush) Notify(ctx context.Context, userID uuid.UUID, n Notification) error {
	message, err := json.Marshal(n)
	if err != nil {
		return err
	}
	subs, err := w.store.ListPushSubscriptions(ctx, db.ListPushSubscriptionsParams{UserID: userID, Kind: KindWebPush})
	if err != nil {
		return err
	}
	var errs []error
	for _, sub := range subs {
		if err := w.push(ctx, sub, message); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) < len(subs) {
		return nil
	}
	return errors.Join(errs...)
}

func (w *WebPush) push(ctx context.Context, sub db.PushSubscription, message []byte) error {
	var s Subscription
	if err := json.Unmarshal(sub.Payload, &s); err != nil {
		return err
	}
	res, err := webpush.SendNotificationWithContext(ctx, message, &webpush.Subscription{
		Endpoint: s.Endpoint, Keys: webpush.Keys{P256dh: s.P256dh, Auth: s.Auth},
	}, &webpush.Options{
		HTTPClient: w.client, Subscriber: w.vapid.Subject, VAPIDPublicKey: w.vapid.PublicKey, VAPIDPrivateKey: w.vapid.PrivateKey,
		TTL: int((12 * time.Hour).Seconds()),
	})
	if err != nil {
		return fmt.Errorf("push: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		// The browser has unsubscribed.
		return w.store.DeletePushSubscription(ctx, db.DeletePushSubscriptionParams{Endpoint: sub.Endpoint, UserID: sub.UserID})
	case res.StatusCode >= 300:
		return fmt.Errorf("push: service answered %s", res.Status)
	}
	return nil
}

// publicClient only talks to public addresses. Endpoints come from users, who must not be
// able to make the server call services of the internal network.
func publicClient() *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		addr, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		if !isPublic(addr.Addr()) {
			return fmt.Errorf("address %s is not public", addr.Addr())
		}
		return nil
	}}
	return &http.Client{
		Timeout:       15 * time.Second,
		Transport:     &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true, TLSHandshakeTimeout: 10 * time.Second, MaxIdleConns: 10, IdleConnTimeout: time.Minute},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

var carrierGradeNAT = netip.MustParsePrefix("100.64.0.0/10")

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !carrierGradeNAT.Contains(ip)
}
