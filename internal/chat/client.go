package chat

import "net"

type Client struct {
	Name string
	conn net.Conn
	send chan Message
}

func NewClient(name string, conn net.Conn) *Client {
	return &Client{
		Name: name,
		conn: conn,
		send: make(chan Message, 30),
	}
}
