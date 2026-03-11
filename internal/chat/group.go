package chat

type Group struct {
	name string
	clients map[string]*Client
	history []Message
}

func NewGroup(name string) *Group {
	return &Group{
		name: name,
		clients: make(map[string]*Client),
		history: make([]Message, 0),
	}
}