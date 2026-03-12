package chat

import "net"

type Client struct {
	name string
	conn net.Conn
	send chan Message
	group *Group
}

func NewClient(name string, conn net.Conn, group *Group) *Client {
	return &Client{
		name: name,
		conn: conn,
		send: make(chan Message, 30),
		group: group,
	}
}
