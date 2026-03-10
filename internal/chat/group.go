package chat

type Group struct {
    name    string
    clients map[string]struct{}
    history []Message
}

func NewGroup(name string) *Group {
    return &Group{
        name:    name,
        clients: make(map[string]struct{}),
        history: make([]Message, 0),
    }
}