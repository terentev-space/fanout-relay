package ui

import (
	"testing"
	"time"

	"fanout-relay/internal/forwarder"
)

func TestHubPublishIsNonBlocking(t *testing.T) {
	hub := NewHub()
	ch := make(chan []byte, 1)
	hub.add(ch)
	defer hub.remove(ch)

	for i := 0; i < 128; i++ {
		hub.Publish(forwarder.Event{RequestID: "request", Time: time.Now(), Outcome: "success"})
	}
	if !hub.Active() {
		t.Fatal("expected hub to be active")
	}
}
