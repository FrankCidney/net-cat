package chat

import "net"

type Client struct {
	Name string
	conn net.Conn
	send chan Message
}
