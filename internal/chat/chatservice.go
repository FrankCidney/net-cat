package chat

type Service struct {
	clients    map[*Client]struct{}
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	history []Message
}

func New() *Service {
	return &Service{
		clients: make(map[*Client]struct{}),
		register: make(chan *Client),
		unregister: make(chan *Client),
		broadcast: make(chan Message),
		history: make([]Message, 0),
	}
}
