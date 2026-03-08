package chat

import (
	"errors"
	"strings"
	"time"
)

type registerRequest struct {
	client *Client
	resp chan error
}

type Service struct {
	clients    map[*Client]struct{}
	register   chan registerRequest
	unregister chan *Client
	broadcast  chan Message
	history []Message
	done chan struct{}
}

func NewService() *Service {
	return &Service{
		clients: make(map[*Client]struct{}),
		register: make(chan registerRequest),
		unregister: make(chan *Client),
		broadcast: make(chan Message),
		history: make([]Message, 0),
		done: make(chan struct{}),
	}
}

var (
	ErrClientLimitExceeded = errors.New("client limit exceeded")
	ErrNameAlreadyExists = errors.New("a client with that name already exists")
)

// Helper function for broadcasting messages. If a client is too slow and their buffer fills
// it disconnects them by closing their send channel
func (s *Service) broadcastMessage(msg Message, exclude *Client) {
	for c := range s.clients {
		if c == exclude {
			continue
		}

		select {
		case c.send <- msg:
		default:
			delete(s.clients, c)
			close(c.send)
		}	
	}
}

// Run runs forever, waiting for specified events to occur, then performs an action
func (s *Service) Run() {
	for {
		select {	
		// The done case allows for cleanly exiting the Run loop. Without this, if you set up graceful shutdown for server, you might leak
		// goroutines (by forgeting to close the send channels)
		case <-s.done:
			// Clean up before exiting
			for c := range s.clients {
				close(c.send)
			}
			return

		case req := <-s.register:
			client := req.client

			// Reject duplicate names
			for c := range s.clients {
				if c.Name == client.Name {
					req.resp <- ErrNameAlreadyExists
					continue
				}
			}

			// Accept only 10 clients max
			if len(s.clients) >= 10 {
				req.resp <- ErrClientLimitExceeded
				continue				
			}

			// Register the client in the clients map
			s.clients[client] = struct{}{}

			// Reply with a nil error to confirm client was registered
			req.resp <- nil

			// Send chat history to new client
			for _, msg := range s.history {
				client.send <- msg
			}

			// Notify other clients that a new client joined the chat
			msg := Message{
				TimeStamp: time.Now(),
				Sender: "System",
				Content: client.Name + " has joined our chat.",
			}

			s.history = append(s.history, msg)

			s.broadcastMessage(msg, client)	

		case client := <-s.unregister:
			if _, ok := s.clients[client]; ok {
				delete(s.clients, client)
				close(client.send)

				// Notify other clients that a client left the chat
				msg := Message{
					TimeStamp: time.Now(),
					Sender: "System",
					Content: client.Name + " has left our chat.",
				}
				
				s.history = append(s.history, msg)

				s.broadcastMessage(msg, nil)	
			} 

		case msg := <-s.broadcast:
			// Don't broadcast empty messages
			if strings.TrimSpace(msg.Content) == "" {
				continue
			}

			s.history = append(s.history, msg)

			for c := range s.clients {
				if c.Name != msg.Sender {
					select {
					case c.send <- msg:
					default:
						delete(s.clients, c)
						close(c.send)
					}
				}
			}
		}
	}
}

func (s *Service) Register(client *Client) error {
	req := registerRequest{
		client: client,
		resp: make(chan error),
	}
	s.register <- req

	return <-req.resp
}

func (s *Service) Unregister(client *Client) {
	s.unregister <- client
}

func (s *Service) Broadcast(msg Message) {
	s.broadcast <- msg
}

// Stop allows for cleanly exiting the Run loop
func (s *Service) Stop() {
	close(s.done)
}
