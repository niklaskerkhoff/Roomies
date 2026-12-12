package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

const (
	wsPingInterval = 30 * time.Second
	wsWriteTimeout = 10 * time.Second
)

// serveWS implements GET /api/v1/ws: it forwards the events of a household until the
// client disconnects or loses access.
func (s *Server) serveWS(w http.ResponseWriter, r *http.Request) {
	hid, err := uuid.Parse(r.URL.Query().Get("household"))
	if err != nil {
		writeProblem(w, invalid("household must be a UUID"))
		return
	}
	if _, err := s.access(r.Context(), hid); err != nil {
		handleError(w, r, err)
		return
	}
	// Accept rejects foreign origins, because browsers send cookies along with
	// cross-site WebSocket requests.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{s.cfg.BaseURL.Host}})
	if err != nil {
		return // Accept has written the response
	}
	defer func() { _ = conn.CloseNow() }()

	client := s.hub.Subscribe(hid)
	defer client.Close()
	ctx := conn.CloseRead(r.Context()) // clients have nothing to say
	ping := time.NewTicker(wsPingInterval)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-client.Events:
			if !ok {
				_ = conn.Close(websocket.StatusGoingAway, "reconnect")
				return
			}
			if err := s.wsWrite(ctx, conn, msg); err != nil {
				return
			}
		case <-ping.C:
			if err := s.wsCheck(ctx, conn, hid); err != nil {
				slog.DebugContext(ctx, "websocket closed", "err", err)
				_ = conn.Close(websocket.StatusPolicyViolation, "")
				return
			}
		}
	}
}

func (s *Server) wsWrite(ctx context.Context, conn *websocket.Conn, msg []byte) error {
	ctx, cancel := context.WithTimeout(ctx, wsWriteTimeout)
	defer cancel()
	return conn.Write(ctx, websocket.MessageText, msg)
}

// wsCheck detects dead connections and members who have moved out in the meantime.
func (s *Server) wsCheck(ctx context.Context, conn *websocket.Conn, hid uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, wsWriteTimeout)
	defer cancel()
	if _, err := s.access(ctx, hid); err != nil {
		return err
	}
	return conn.Ping(ctx)
}
