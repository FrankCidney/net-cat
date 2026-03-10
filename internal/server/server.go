package server

import (
	"net"

	"net-cat/internal/chat"
	"fmt"
)

func StartServer(port string) {
	if port == "" {
		port = "8989"
	}
	port = ":" + port
	ln, _ := net.Listen("tcp", port)
	fmt.Printf("Server started on port %s\n", port)
	defer ln.Close()
	chatService := chat.NewService()
	go chatService.Run()
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		
		go chat.HandleConnection(conn, chatService)
	}
}
