package chat

import (
	"strings"
	"time"
)

type Service struct {
	clients    map[*Client]struct{}
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	history []Message
}

func NewService() *Service {
	return &Service{
		clients: make(map[*Client]struct{}),
		register: make(chan *Client),
		unregister: make(chan *Client),
		broadcast: make(chan Message),
		history: make([]Message, 0),
	}
}

// Run runs forever, waiting for specified events to occur, then performs an action
func (s *Service) Run() {
	for {
		select {
		case client := <-s.register:
			s.clients[client] = struct{}{}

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

			for c := range s.clients {	
				if c != client {
					c.send <- msg
				}
			}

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

				for c := range s.clients {
					c.send <- msg
				}
			} 

		case msg := <-s.broadcast:
			// Don't broadcast empty messages
			if strings.TrimSpace(msg.Content) == "" {
				continue
			}

			s.history = append(s.history, msg)

			for c := range s.clients {
				if c.Name != msg.Sender {
					c.send <- msg
				}
			}
		}
	}
}

func (s *Service) Register(client *Client) {
	s.register <- client
}

func (s *Service) Unregister(client *Client) {
	s.unregister <- client
}

func (s *Service) Broadcast(msg Message) {
	s.broadcast <- msg
}
