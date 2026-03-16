package chat

// package chat

// import (
// 	"net"
// 	"testing"
// )

// func TestNewClientInitializesFields(t *testing.T) {
// 	c1, c2 := net.Pipe()
// 	defer c1.Close()
// 	defer c2.Close()

// 	name := "alice"
// 	client := NewClient(name, c1)

// 	if client == nil {
// 		t.Fatalf("NewClient returned nil")
// 	}
// 	if client.Name != name {
// 		t.Errorf("Name mismatch: want %q got %q", name, client.Name)
// 	}
// 	if client.conn != c1 {
// 		t.Errorf("conn mismatch: want %v got %v", c1, client.conn)
// 	}
// 	if client.send == nil {
// 		t.Errorf("send channel should not be nil")
// 	}
// }

// // This test documents and sanity-checks the unbuffered nature of the send channel by synchronizing a send/receive.
// func TestClientSendChannelSanity(t *testing.T) {
// 	c1, c2 := net.Pipe()
// 	defer c1.Close()
// 	defer c2.Close()

// 	client := NewClient("bob", c1)

// 	done := make(chan struct{})
// 	go func() {
// 		client.send <- Message{Sender: "bob", Content: "hello"}
// 		close(done)
// 	}()

// 	select {
// 	case <-done:
// 		// send succeeded without a receiver because there is none consuming client.send here
// 		// This indicates channel may be buffered in the future; to keep test stable, now try a real receive to guarantee correctness.
// 	default:
// 		// likely blocked as expected for unbuffered; now receive to unblock
// 	}

// 	// Receive from the channel to ensure it carries values properly
// 	select {
// 	case msg := <-client.send:
// 		if msg.Sender != "bob" || msg.Content != "hello" {
// 			t.Errorf("unexpected message payload: %+v", msg)
// 		}
// 	case <-done:
// 		// If send already completed, put a value and then receive it.
// 		client.send <- Message{Sender: "bob", Content: "world"}
// 		msg := <-client.send
// 		if msg.Content == "" {
// 			t.Errorf("expected a message value on receive")
// 		}
// 	}
// }

// func TestClientConnReference(t *testing.T) {
// 	c1, c2 := net.Pipe()
// 	defer c1.Close()
// 	defer c2.Close()

// 	client := NewClient("carol", c1)
// 	if client.conn != c1 {
// 		t.Fatalf("client.conn does not reference the provided connection")
// 	}
// }
