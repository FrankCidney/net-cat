package chat

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

// users holds a map of active connections to their usernames with a mutex for safe concurrent access
var users = struct {
	sync.Mutex
	info map[net.Conn]string
}{info: make(map[net.Conn]string)}

// Messages is a legacy message structure used by welcome.go/handleconn.go
// It is distinct from the newer Message type in message.go
type Messages struct {
	ConSender net.Conn
	NameS     string
	Text      string
	Normal    bool
}

// Msg is the broadcast channel used by StartListeningChan/Handlemessage
var Msg = make(chan Messages)

// Valid_Name validates a username: non-empty, no spaces, and unique among current users
func Valid_Name(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("Please enter a valid name (non-empty)\n[ENTER YOUR NAME]:")
	}
	if strings.ContainsAny(trimmed, " \t\n\r") {
		return fmt.Errorf("Name must not contain spaces\n[ENTER YOUR NAME]:")
	}
	users.Lock()
	defer users.Unlock()
	for _, existing := range users.info {
		if existing == trimmed {
			return fmt.Errorf("This name is already taken, choose another one\n[ENTER YOUR NAME]:")
		}
	}
	return nil
}

// StartListeningChan consumes messages from Msg and writes them to all connected users.
// It appends Normal messages to the history file when possible.
func StartListeningChan() {
	for m := range Msg {
		// broadcast to all users
		users.Lock()
		for c := range users.info {
			// do not echo join/leave messages back to the sender only if desired; here we broadcast to all
			fmt.Fprintln(c, m.Text)
		}
		users.Unlock()

		// append to history when Normal is true
		if m.Normal {
			_ = os.MkdirAll("assets", 0o755)
			f, err := os.OpenFile("assets/history.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if err == nil {
				_, _ = fmt.Fprintln(f, m.Text)
				_ = f.Close()
			}
		}
	}
}

// Handlemessage reads lines from a connection and forwards them on the Msg channel
func Handlemessage(con net.Conn, name string) {
	scanner := bufio.NewScanner(con)
	for scanner.Scan() {
		text := scanner.Text()
		Msg <- Messages{ConSender: con, NameS: name, Text: fmt.Sprintf("[%s]: %s", name, text), Normal: true}
	}
	// on scanner end/err, send a leave notification
	Msg <- Messages{ConSender: con, NameS: name, Text: fmt.Sprintf("\u001b[41m%s has left our chat...\u001b[0m", name), Normal: true}
}