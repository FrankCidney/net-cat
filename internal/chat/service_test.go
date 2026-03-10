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

func TestUnregisterClient(t *testing.T) {
	s := NewService()
	s.Run()
	client := NewTestClient("UNO")

	s.Register(client)
	s.Unregister(client)

	if len(s.clients) != 0 {
		t.Fatalf("expected 0 clients, got %d", len(s.clients))
	}
}

func TestMissingClientName(t *testing.T) {
	s := NewService()
	s.Run()
	client := NewTestClient("")

	s.Register(client)

	if len(s.clients) != 0 {
		t.Fatalf("expected 0 clients, got %d", len(s.clients))
	}
}

func TestBroadcastMessage(t *testing.T) {
	s := NewService()
	s.Run()
	client1 := NewTestClient("UNO")
	client2 := NewTestClient("UNO Doe")

	s.Register(client1)
	s.Register(client2)

	msg := Message{
		Sender:  client1.Name,
		Content: "Hello, world!",
	}
	s.Broadcast(msg)

	receivedMsg1 := receiveMessage(t, client1.send)
	if receivedMsg1 != msg {
		t.Fatalf("expected message %v, got %v", msg, receivedMsg1)
	}

	receivedMsg2 := receiveMessage(t, client2.send)
	if receivedMsg2 != msg {
		t.Fatalf("expected message %v, got %v", msg, receivedMsg2)
	}
}

func TestBroadcastJoinMessage(t *testing.T) {
	s := NewService()
	s.Run()
	client := NewTestClient("John Doe")

	s.Register(client)

	receivedMsg := receiveMessage(t, client.send)
	expectedMsg := Message{
		Sender:  "System",
		Content: "John Doe has joined the chat.",
	}
	if receivedMsg != expectedMsg {
		t.Fatalf("expected message %v, got %v", expectedMsg, receivedMsg)
	}
}

func TestBroadcastLeftMessage(t *testing.T) {
	s := NewService()
	s.Run()
	client := NewTestClient("John Doe")

	s.Register(client)

	s.Unregister(client)

	receivedMsg := receiveMessage(t, client.send)
	expectedMsg := Message{
		Sender:  "System",
		Content: "John Doe has left the chat.",
	}
	if receivedMsg != expectedMsg {
		t.Fatalf("expected message %v, got %v", expectedMsg, receivedMsg)
	}
}

func TestBroadcastEmptyMessage(t *testing.T) {
	s := NewService()
	s.Run()
	client := NewTestClient("John Doe")

	s.Register(client)

	msg := Message{
		Sender:  client.Name,
		Content: "",
	}
	s.Broadcast(msg)

	receivedMsg := receiveMessage(t, client.send)
	if receivedMsg != msg {
		t.Fatalf("expected message %v, got %v", msg, receivedMsg)
	}
}

func TestNewClientReceivesHistory(t *testing.T) {
	s := NewService()
	s.Run()
	client := NewTestClient("John Doe")

	s.Register(client)

	msg := Message{
		Sender:  client.Name,
		Content: "Hello, world!",
	}
	s.Broadcast(msg)

	newClient := NewTestClient("Jane Doe")
	s.Register(newClient)

	receivedMsg := receiveMessage(t, newClient.send)
	if receivedMsg != msg {
		t.Fatalf("expected message %v, got %v", msg, receivedMsg)
	}
}
