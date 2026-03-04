package chat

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

func (s *Service) Run() {}
func (s *Service) Register(client *Client) {}
func (s *Service) Unregister(client *Client) {}
func (s *Service) Broadcast(msg Message)
