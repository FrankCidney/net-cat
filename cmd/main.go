package main
import (
	"os"
	"net-cat/internal/server"
	"fmt"
)
func main() {
	args := os.Args
	if len(args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}

	if len(args) == 2 {
		port := args[1]
		server.StartServer(port)
	} else {
		server.StartServer("")
	}
}