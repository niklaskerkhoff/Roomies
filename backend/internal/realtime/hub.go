// Package realtime distributes change events to the connected members of a household.
// Events only tell clients what to reload, they carry no business data.
package realtime

import (
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/google/uuid"
)

// EventType names what changed.
type EventType string

// All event types.
const (
	TaskCompleted    EventType = "task.completed"
	TaskUpdated      EventType = "task.updated"
	CompletionUndone EventType = "completion.undone"
	AbsenceChanged   EventType = "absence.changed"
	MemberChanged    EventType = "member.changed"
	CharacterChanged EventType = "character.changed"
	HouseholdChanged EventType = "household.changed"
	ShoppingChanged  EventType = "shopping.changed"
	PointsChanged    EventType = "points.changed"
	VoucherChanged   EventType = "voucher.changed"
	ShopChanged      EventType = "shop.changed"
)

type event struct {
	Type        EventType `json:"type"`
	HouseholdID uuid.UUID `json:"householdId"`
	Payload     payload   `json:"payload"`
}

type payload struct {
	ID uuid.UUID `json:"id"`
}

// buffered events per client; a client that falls behind further is disconnected and
// reloads everything when it reconnects.
const clientBuffer = 32

// Hub is an in-process publish/subscribe broker. The zero value is ready to use.
type Hub struct {
	mu      sync.Mutex
	clients map[uuid.UUID]map[*Client]struct{} // by household
	closed  bool
}

// Client receives the events of one household.
type Client struct {
	// Events yields encoded events. It is closed when the client must disconnect.
	Events    <-chan []byte
	events    chan []byte
	household uuid.UUID
	hub       *Hub
}

// Subscribe registers a client. The caller must Close it.
func (h *Hub) Subscribe(household uuid.UUID) *Client {
	events := make(chan []byte, clientBuffer)
	c := &Client{Events: events, events: events, household: household, hub: h}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		close(events)
		return c
	}
	if h.clients == nil {
		h.clients = map[uuid.UUID]map[*Client]struct{}{}
	}
	if h.clients[household] == nil {
		h.clients[household] = map[*Client]struct{}{}
	}
	h.clients[household][c] = struct{}{}
	return c
}

// Close unregisters the client. It may be called more than once.
func (c *Client) Close() {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	c.hub.remove(c)
}

// Publish sends an event to all clients of the household. It never blocks.
func (h *Hub) Publish(household uuid.UUID, t EventType, id uuid.UUID) {
	msg, err := json.Marshal(event{Type: t, HouseholdID: household, Payload: payload{ID: id}})
	if err != nil {
		slog.Error("encode event", "err", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[household] {
		select {
		case c.events <- msg:
		default:
			h.remove(c)
		}
	}
}

// Shutdown disconnects all clients.
func (h *Hub) Shutdown() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for _, clients := range h.clients {
		for c := range clients {
			h.remove(c)
		}
	}
}

func (h *Hub) remove(c *Client) {
	clients := h.clients[c.household]
	if _, ok := clients[c]; !ok {
		return
	}
	delete(clients, c)
	if len(clients) == 0 {
		delete(h.clients, c.household)
	}
	close(c.events)
}
