package chat

import (
	"testing"
	"time"
)

func NewTestClient(name string) *Client {
	return &Client{
		Name: name,
		send: make(chan Message, 30),
	}
}

func receiveMessage(t *testing.T, ch <-chan Message) Message {
	t.Helper()

	select {
	case msg := <-ch:
		return msg
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for message")
		return Message{}
	}
}

func TestRegisterClient(t *testing.T) {
	s := NewService()
	s.Run()
	client := NewTestClient("John Doe")

	s.Register(client)

	if len(s.clients) != 1 {
		t.Fatalf("expected 1 client, got %d", len(s.clients))
	}
}

func TestUnregisterClient() {}

func TestMissingClientName() {}

func TestBroadcastMessage() {}

func TestBroadcastJoinMessage() {}

func TestBroadcastLeftMessage() {}

func TestBroadcastEmptyMessage() {}

func TestNewClientReceivesHistory() {}
