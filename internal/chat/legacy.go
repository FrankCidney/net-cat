package chat

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

var (
	ErrEmptyName   = fmt.Errorf("Please enter a valid name (non-empty)\n[ENTER YOUR NAME]:")
	ErrInvalidName = fmt.Errorf("Name must not contain spaces\n[ENTER YOUR NAME]:")
)

func register(client *Client, s *Service) error {
	err := s.Register(client)
	if err != nil {
		return err
	}
	return nil
}

// Valid_Name validates a username: non-empty, no spaces, and unique among current users
// func handle_name_validation(name string) error {
// 	trimmed := strings.TrimSpace(name)
// 	if trimmed == "" {
// 		return ErrEmptyName
// 	}
// 	if strings.ContainsAny(trimmed, " \t\n\r") {
// 		return ErrInvalidName
// 	}
// 	return nil
// }

// HandleRegister validates the username and registers the client with the service
// func HandleRegister(name string, groupName string, con net.Conn, s *Service) (*Client, error) {
// 	group := NewGroup(groupName)
// 	client := NewClient(name, con, group)

// 	err := s.Register(client)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return client, nil
// }


// func HandleRegister(name string, con net.Conn, s *Service) (*Client, error) {

// 	trimmed := strings.TrimSpace(name)
// 	if trimmed == "" {
// 		return nil, ErrEmptyName
// 	}
// 	if strings.ContainsAny(trimmed, " \t\n\r") {
// 		return nil, ErrInvalidName
// 	}

// 	client := NewClient(name, con)

// 	err := s.Register(client)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return client, nil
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
	}
		s.Unregister(client)
}

func format(m Message) string {
	t := m.TimeStamp
	formatted := t.Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%v][%s]:[%s]\n", formatted, m.Sender, m.Content)
}

func HandleWrite(client *Client) {
	for m := range client.send {
		fmt.Fprint(client.conn, format(m))	
	}
}
