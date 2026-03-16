package chat

import (
	"testing"
	"time"
)

func NewTestGroup(name string) *Group {
	return &Group{
		name:    name,
		clients: make(map[string]*Client),
		history: make([]Message, 0),
	}
}

func NewTestClient(name string, group *Group) *Client {
	return &Client{
		name:  name,
		group: group,
		send:  make(chan Message, 30),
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

func newTestService(t *testing.T) *Service {
	s := NewService()
	go s.Run()

	t.Cleanup(func() {
		s.Stop()
	})

	return s
}

func TestRegisterClient(t *testing.T) {
	s := newTestService(t)

	group := NewTestGroup("general")
	client := NewTestClient("john", group)

	err := s.Register(client)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(s.clients) != 1 {
		t.Fatalf("expected 1 client, got %d", len(s.clients))
	}

	if len(group.clients) != 1 {
		t.Fatalf("expected client to be added to group")
	}
}

func TestDuplicateNameRejected(t *testing.T) {
	s := newTestService(t)

	group := NewTestGroup("general")

	client1 := NewTestClient("john", group)
	client2 := NewTestClient("john", group)

	if err := s.Register(client1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err := s.Register(client2)

	if err != ErrNameAlreadyExists {
		t.Fatalf("expected ErrNameAlreadyExists, got %v", err)
	}
}

func TestUnregisterClient(t *testing.T) {
	s := newTestService(t)

	group := NewTestGroup("general")
	client := NewTestClient("john", group)

	s.Register(client)
	s.Unregister(client)

	time.Sleep(50 * time.Millisecond)

	if len(s.clients) != 0 {
		t.Fatalf("expected 0 clients, got %d", len(s.clients))
	}
}

func TestBroadcastMessage(t *testing.T) {
	s := newTestService(t)

	group := NewTestGroup("general")

	client1 := NewTestClient("john", group)
	client2 := NewTestClient("jane", group)

	s.Register(client1)
	s.Register(client2)

	s.Broadcast(client1, "hello")

	msg := receiveMessage(t, client2.send)

	if msg.Sender != "john" {
		t.Fatalf("expected sender john, got %s", msg.Sender)
	}

	if msg.Content != "hello" {
		t.Fatalf("expected 'hello', got %s", msg.Content)
	}
}

func TestBroadcastIgnoresEmptyMessage(t *testing.T) {
	s := newTestService(t)

	group := NewTestGroup("general")
	client := NewTestClient("john", group)

	s.Register(client)

	s.Broadcast(client, "")

	select {
	case <-client.send:
		t.Fatal("expected no message")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestNewClientReceivesHistory(t *testing.T) {
	s := newTestService(t)

	group := NewTestGroup("general")

	client1 := NewTestClient("john", group)
	s.Register(client1)

	s.Broadcast(client1, "hello")

	client2 := NewTestClient("jane", group)
	s.Register(client2)

	msg := receiveMessage(t, client2.send)

	if msg.Content != "hello" {
		t.Fatalf("expected history message 'hello', got %s", msg.Content)
	}
}

func TestRenameClient(t *testing.T) {
	s := newTestService(t)

	group := NewTestGroup("general")

	client := NewTestClient("john", group)
	s.Register(client)

	err := s.Rename(client, "bob")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client.name != "bob" {
		t.Fatalf("expected name bob, got %s", client.name)
	}
}

func TestJoinGroup(t *testing.T) {
	s := newTestService(t)

	group1 := NewTestGroup("general")

	client := NewTestClient("john", group1)

	s.Register(client)

	err := s.JoinGroup(client, "games")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client.group.name != "games" {
		t.Fatalf("expected client to join group games")
	}
}

func TestGroupLimit(t *testing.T) {
	s := newTestService(t)

	group := NewTestGroup("general")

	for i := 0; i < 10; i++ {
		client := NewTestClient(string(rune('a'+i)), group)
		if err := s.Register(client); err != nil {
			t.Fatalf("unexpected error registering client %v", err)
		}
	}

	client := NewTestClient("overflow", group)

	err := s.Register(client)

	if err != ErrClientLimitExceeded {
		t.Fatalf("expected ErrClientLimitExceeded, got %v", err)
	}
}
