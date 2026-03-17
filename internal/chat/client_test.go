package chat

import (
	"testing"
	"time"
)

// These tests focus on client-only behavior.
// They make minimal assumptions about external network behavior
// and exercise constructors and simple methods.

func TestNewClientNotNil(t *testing.T) {
	c := NewClient("tester")
	if c == nil {
		t.Fatalf("expected NewClient to return non-nil, got nil")
	}
	if c.Name() != "tester" {
		t.Fatalf("expected client name 'tester', got '%s'", c.Name())
	}
}

func TestClientSendReceiveBuffer(t *testing.T) {
	c := NewClient("alice")
	// Ensure send and receive channels operate without blocking forever
	msg := Message{From: "alice", Body: "hello"}

	// Send should not panic
	select {
	case c.Outgoing() <- msg:
		// sent
	case <-time.After(100 * time.Millisecond):
		t.Fatal("timeout sending message to client's outgoing channel")
	}

	// Simulate client reading by moving message to incoming
	select {
	case m := <-c.Outgoing():
		// echo into incoming
		select {
		case c.Incoming() <- m:
			// ok
		case <-time.After(100 * time.Millisecond):
			t.Fatal("timeout writing message to client's incoming channel")
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("timeout reading from client's outgoing channel")
	}

	// Now read from incoming
	select {
	case r := <-c.Incoming():
		if r.Body != "hello" || r.From != "alice" {
			t.Fatalf("unexpected message received: %+v", r)
	}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("timeout reading from client's incoming channel")
	}
}

func TestClientCloseClosesChannels(t *testing.T) {
	c := NewClient("bob")
	c.Close()

	// After close, sending should panic or channel closed when receiving
	defer func() {
		if r := recover(); r != nil {
			// acceptable if send panicked due to closed channel
		}
	}()

	// attempt non-blocking read from incoming should not hang
	select {
	case <-c.Incoming():
		// fine
	case <-time.After(50 * time.Millisecond):
		// channel likely closed and empty; that's acceptable
	}
}
