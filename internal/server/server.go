package server

import (
	"net"
	"net-cat/internal/chat"
)

func startServer(port string) {
	if port == "" {
		port = "8989"
	}
	ln, _ := net.Listen("tcp", port)
	chatService := chat.NewService()
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		
		go HandleConnection(conn, chatService)
	}
}