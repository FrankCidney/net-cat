package chat

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrClientLimitExceeded = errors.New("client limit exceeded")
	ErrNameAlreadyExists   = errors.New("a client with that name already exists")
)

type registerRequest struct {
	client *Client
	resp   chan error
}

type renameRequest struct {
	client  *Client
	newName string
	resp    chan error
}

type broadcastRequest struct {
	sender  *Client
	content string
}

type joinGroupRequest struct {
	client    *Client
	groupName string
	resp      chan error
}

type Service struct {
	clients map[string]*Client
	groups  map[string]*Group

	register   chan registerRequest
	unregister chan *Client
	broadcast  chan broadcastRequest
	rename     chan renameRequest
	joinGroup  chan joinGroupRequest
	done       chan struct{}
}

func NewService() *Service {
	return &Service{
		clients:    make(map[string]*Client),
		groups:     make(map[string]*Group),
		register:   make(chan registerRequest),
		unregister: make(chan *Client),
		broadcast:  make(chan broadcastRequest),
		rename:     make(chan renameRequest),
		joinGroup:  make(chan joinGroupRequest),
		done:       make(chan struct{}),
	}
}

// Helper function for broadcasting messages. If a client is too slow and their buffer fills
// it disconnects them by closing their send channel
func (s *Service) broadcastMessage(msg Message, client *Client) {
	for name, c := range client.group.clients {
		if c == client {
			continue
		}

		select {
		case c.send <- msg:
		default:
			delete(s.clients, name)
			delete(c.group.clients, c.name)
			close(c.send)
		}
	}
}

// findGroup creates a group with the given groupName if the group doesn't exit
func (s *Service) findGroup(group *Group) *Group {
	// Check if group exists
	_, exists := s.groups[group.name]
	if !exists {
		// If the group doesn't exist, add it to the groups map
		s.groups[group.name] = group
	}

	return group
}

func (s *Service) handleRegister(req registerRequest) {
	client := req.client

	// Reject duplicate names
	if _, exists := s.clients[client.name]; exists {
		req.resp <- ErrNameAlreadyExists
		return
	}

	group := s.findGroup(client.group)

	// Accept only 10 clients max
	if len(group.clients) >= 10 {
		req.resp <- ErrClientLimitExceeded
		return
	}

	// Register the client in the clients map
	s.clients[client.name] = client

	// Add client to the new group
	group.clients[client.name] = client

	// Reply with a nil error to confirm client was registered
	req.resp <- nil

	// Send chat history to new client
	for _, msg := range client.group.history {
		client.send <- msg
	}

	// Notify other clients that a new client joined the chat
	msg := Message{
		TimeStamp: time.Now(),
		Sender:    "System",
		Content:   client.name + " has joined our chat.",
	}

	// group.history = append(group.history, msg)

	s.broadcastMessage(msg, client)
}

func (s *Service) handleUnregister(client *Client) {
	name := client.name
	group := client.group

	if _, ok := s.clients[name]; ok {
		// Notify other clients that a client left the chat
		msg := Message{
			TimeStamp: time.Now(),
			Sender:    "System",
			Content:   name + " has left our chat.",
		}

		// group.history = append(group.history, msg)

		s.broadcastMessage(msg, client)

		delete(s.clients, name)
		delete(group.clients, name)
		close(client.send)
	}
}

func (s *Service) handleBroadcast(req broadcastRequest) {
	content := strings.TrimSpace(req.content)

	// Don't broadcast empty messages
	if content == "" {
		return
	}

	msg := Message{
		TimeStamp: time.Now(),
		Sender:    req.sender.name,
		Content:   content,
	}

	group := req.sender.group
	group.history = append(group.history, msg)

	for _, c := range group.clients {
		if c.name != msg.Sender {
			select {
			case c.send <- msg:
			default:
				delete(s.clients, c.name)
				close(c.send)
			}
		}
	}
}

func (s *Service) handleRename(req renameRequest) {
	client := req.client

	// Reject duplicate names
	if _, exists := s.clients[req.newName]; exists {
		req.resp <- ErrNameAlreadyExists
		return
	}

	oldName := client.name
	client.name = req.newName

	req.resp <- nil

	// Notify other clients of the name change
	msg := Message{
		TimeStamp: time.Now(),
		Sender:    "System",
		Content:   oldName + " changed their name to " + req.newName,
	}

	group := client.group
	group.history = append(group.history, msg)
	s.broadcastMessage(msg, client)
}

func (s *Service) handleJoinGroup(req joinGroupRequest) {
	client := req.client

	group, exists := s.groups[req.groupName]
	if !exists {
		// If the group doesn't exist, create it and add it to the groups map
		group = &Group{
			name:    req.groupName,
			clients: make(map[string]*Client),
			history: make([]Message, 0),
		}
		s.groups[group.name] = group
	}

	// group := s.findGroup(&Group{
	// 	name:    req.groupName,
	// 	clients: make(map[string]*Client),
	// 	history: make([]Message, 0),
	// })

	// Accept only 10 clients max in the group
	if len(group.clients) >= 10 {
		req.resp <- ErrClientLimitExceeded
		return
	}

	// Remove client from their current group
	if client.group != nil {
		leaveMsg := Message{
			TimeStamp: time.Now(),
			Sender:    "System",
			Content:   client.name + " has left our chat.",
		}

		// client.group.history = append(client.group.history, leaveMsg)
		s.broadcastMessage(leaveMsg, client)

		delete(client.group.clients, client.name)
	}

	// Add client to the new group
	client.group = group
	group.clients[client.name] = client

	// Send history to the joining client
	for _, msg := range group.history {
		client.send <- msg
	}

	joinMsg := Message{
		TimeStamp: time.Now(),
		Sender:    "System",
		Content:   client.name + " joined our chat.",
	}

	// group.history = append(group.history, joinMsg)
	s.broadcastMessage(joinMsg, client)

	// Reply with a nil error to confirm client successfully joined the group
	req.resp <- nil
}

// Run runs forever, waiting for specified events to occur, then performs an action
func (s *Service) Run() {
	for {
		select {
		// The done case allows for cleanly exiting the Run loop. Without this, if you set up graceful shutdown for server, you might leak
		// goroutines (by forgeting to close the send channels)
		case <-s.done:
			// Clean up before exiting
			for _, c := range s.clients {
				close(c.send)
			}
			return

		case req := <-s.register:
			s.handleRegister(req)

		case client := <-s.unregister:
			s.handleUnregister(client)

		case msg := <-s.broadcast:
			s.handleBroadcast(msg)

		case req := <-s.rename:
			s.handleRename(req)

		case req := <-s.joinGroup:
			s.handleJoinGroup(req)
		}
	}
}

func (s *Service) Register(client *Client) error {
	req := registerRequest{
		client: client,
		resp:   make(chan error),
	}
	s.register <- req

	return <-req.resp
}

func (s *Service) JoinGroup(client *Client, groupName string) error {
	req := joinGroupRequest{
		client:    client,
		groupName: groupName,
		resp:      make(chan error),
	}
	s.joinGroup <- req

	return <-req.resp
}

func (s *Service) Unregister(client *Client) {
	s.unregister <- client
}

func (s *Service) Broadcast(sender *Client, content string) {
	req := broadcastRequest{
		sender:  sender,
		content: content,
	}
	s.broadcast <- req
}

func (s *Service) Rename(client *Client, newName string) error {
	req := renameRequest{
		client:  client,
		newName: newName,
		resp:    make(chan error),
	}
	s.rename <- req

	return <-req.resp
}

func (s *Service) GroupList() (map[string]*Group, []string) {
	groupMap := s.groups
	groupList := make([]string, 0)
	
	for groupName, _ := range s.groups {
		groupList = append(groupList, groupName)
	}

	return groupMap, groupList
}

// Stop allows for cleanly exiting the Run loop
func (s *Service) Stop() {
	close(s.done)
}
