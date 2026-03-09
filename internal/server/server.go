package server

import (
	"net"

	"net-cat/internal/chat"
)

func StartServer(port string) {
	if port == "" {
		port = "8989"
	}
	port = ":" + port
	ln, _ := net.Listen("tcp", port)
	defer ln.Close()
	chatService := chat.NewService()
	go chatService.Run()
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}

		go chat.HandleConnection(conn, chatService)
		_ = conn
	}
}
