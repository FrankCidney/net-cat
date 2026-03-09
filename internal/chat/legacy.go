package chat

import (
	"bufio"
	// "errors"
	"fmt"
	"net"
	"strings"

	// "sync"
	"time"
)

var (
	ErrEmptyName   = fmt.Errorf("Please enter a valid name (non-empty)\n[ENTER YOUR NAME]:")
	ErrInvalidName = fmt.Errorf("Name must not contain spaces\n[ENTER YOUR NAME]:")
)

// users holds a map of active connections to their usernames with a mutex for safe concurrent access
// var users = struct {
// 	sync.Mutex
// 	info map[net.Conn]string
// }{info: make(map[net.Conn]string)}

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
func HandleRegister(name string, con net.Conn, s *Service) (*Client, error) {
	fmt.Print("register1")
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		fmt.Print("register2")
		return nil, ErrEmptyName
	}
	if strings.ContainsAny(trimmed, " \t\n\r") {
		fmt.Print("register3")
		return nil, ErrInvalidName
	}
	fmt.Print("registerxs")

	client := NewClient(name, con)

	err := s.Register(client)
	if err != nil {
		fmt.Print("register4")
		return nil, err
	}

	// users.Lock()
	// defer users.Unlock()
	// for _, existing := range users.info {
	// 	if existing == trimmed {
	// 		return fmt.Errorf("This name is already taken, choose another one\n[ENTER YOUR NAME]:")
	// 	}
	// }
	fmt.Print("register2")

	return client, nil
}

// StartListeningChan consumes messages from Msg and writes them to all connected users.
// It appends Normal messages to the history file when possible.
// func StartListeningChan(client *Client) {
// 	for m := range client.send {
// 		fmt.Fprint(client.conn, m)
// 	}

// 	for m := range Msg {
// 		// broadcast to all users
// 		users.Lock()
// 		for c := range users.info {
// 			// do not echo join/leave messages back to the sender only if desired; here we broadcast to all
// 			fmt.Fprintln(c, m.Text)
// 		}
// 		users.Unlock()

// 		// append to history when Normal is true
// 		if m.Normal {
// 			_ = os.MkdirAll("assets", 0o755)
// 			f, err := os.OpenFile("assets/history.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
// 			if err == nil {
// 				_, _ = fmt.Fprintln(f, m.Text)
// 				_ = f.Close()
// 			}
// 		}
// 	}
// }

// Handlemessage reads lines from a connection and forwards them on the Msg channel
func Handlemessage(client *Client, s *Service) {
	scanner := bufio.NewScanner(client.conn)
	for scanner.Scan() {
		text := scanner.Text()
		msg := Message{
			TimeStamp: time.Now(),
			Sender:    client.Name,
			Content:   text,
		}

		s.Broadcast(msg)
		// Msg <- Messages{ConSender: con, NameS: name, Text: fmt.Sprintf("[%s]: %s", name, text), Normal: true}
	}
	// on scanner end/err, send a leave notification
	// Msg <- Messages{ConSender: con, NameS: name, Text: fmt.Sprintf("\u001b[41m%s has left our chat...\u001b[0m", name), Normal: true}
	s.Unregister(client)
}

func format(m Message) string {
	// [2020-01-20 15:48:41][client.name]:[client.message]
	t := m.TimeStamp
	formatted := t.Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%v][%s]:[%s]\n", formatted, m.Sender, m.Content)
}

func HandleWrite(client *Client) {
	fmt.Print("writing1")
	for m := range client.send {
		fmt.Print("writing")
		fmt.Println("m", m)
		// client.conn.Write()
		fmt.Fprint(client.conn, format(m))
		// if err != nil {
		// 	fmt.Println()
		// 	fmt.Println(err)
		// }
	}
}
