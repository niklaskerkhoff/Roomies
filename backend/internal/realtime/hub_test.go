package realtime

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestHubDeliversPerHousehold(t *testing.T) {
	var hub Hub
	a, b := uuid.New(), uuid.New()
	first, second, other := hub.Subscribe(a), hub.Subscribe(a), hub.Subscribe(b)
	id := uuid.New()
	hub.Publish(a, TaskCompleted, id)

	for _, c := range []*Client{first, second} {
		var got map[string]any
		if err := json.Unmarshal(<-c.Events, &got); err != nil {
			t.Fatal(err)
		}
		if got["type"] != "task.completed" || got["householdId"] != a.String() || got["payload"].(map[string]any)["id"] != id.String() {
			t.Errorf("event = %v", got)
		}
	}
	if len(other.Events) != 0 {
		t.Error("event leaked to another household")
	}

	first.Close()
	first.Close()
	hub.Publish(a, TaskUpdated, id)
	if _, open := <-first.Events; open {
		t.Error("closed client got an event")
	}
}

func TestHubDropsSlowClients(t *testing.T) {
	var hub Hub
	h := uuid.New()
	slow := hub.Subscribe(h)
	for range clientBuffer + 1 {
		hub.Publish(h, TaskUpdated, uuid.New())
	}
	n := 0
	for range slow.Events { // terminates because the channel is closed
		n++
	}
	if n != clientBuffer {
		t.Errorf("got %d buffered events", n)
	}
}

func TestHubShutdown(t *testing.T) {
	var hub Hub
	before := hub.Subscribe(uuid.New())
	hub.Shutdown()
	after := hub.Subscribe(uuid.New())
	for _, c := range []*Client{before, after} {
		if _, open := <-c.Events; open {
			t.Error("client is still connected")
		}
		c.Close()
	}
}
