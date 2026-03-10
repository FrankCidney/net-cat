package chat

import (
	"bufio"
	"errors"
	"fmt"
	"net"
)

// this is a function that write the pingWing Message to the user asking him for entering his name, then it scan the name and pass it to the map and to the channel, then it read the history data if exist
func HandleConnection(con net.Conn, s *Service) {
	defer con.Close()
	Ping_Win_Mess := "Welcome to TCP-Chat!\n" +
		"         _nnnn_\n" +
		"        dGGGGMMb\n" +
		"       @p~qp~~qMb\n" +
		"       M|@||@) M|\n" +
		"       @,----.JM|\n" +
		"      JS^\\__/  qKL\n" +
		"     dZP        qKRb\n" +
		"    dZP          qKKb\n" +
		"   fZP            SMMb\n" +
		"   HZM            MMMM\n" +
		"   FqM            MMMM\n" +
		" __| \".        |\\dS\"qML\n" +
		" |    `.       | `' \\Zq\n" +
		"_)      \\.___.,|     .'\n" +
		"\\____   )MMMMMP|   .'\n" +
		"     `-'       `--'\n"

	con.Write([]byte("\033[93m" + Ping_Win_Mess + "\033[0m" + "[ENTER YOUR NAME]:"))

	var Client *Client
	name := ""
	scanner := bufio.NewScanner(con)
	for scanner.Scan() {
		name = scanner.Text()
		client, err := handle_validation(name, s)
		Client = client
		if err != nil {
			if errors.Is(err, ErrEmptyName) {
				fmt.Fprint(con, err)
				continue
			} else if errors.Is(err, ErrInvalidName) {
				fmt.Fprint(con, err)
				continue
			} else if errors.Is(err, ErrNameAlreadyExists) {
				fmt.Fprint(con, err)
				continue
			} else if errors.Is(err, ErrClientLimitExceeded) {
				fmt.Fprint(con, err)
				return
			}
		}
		break
	}

	groups := s.GetGroups()
	if len(groups) > 0 {
		fmt.Fprint(con, "Select a group to join by typing its number.\n To create a new group, type its name.\nAvailable groups:\n")
		for i, group := range groups {
			fmt.Fprintf(con, " %d: %s\n", i+1, group)
		}
	} else {
		fmt.Fprint(con, "No groups currently exist. Please create one by typing its name.\n")
	}

	var GroupChoice string
	for scanner.Scan() {
		GroupChoice = scanner.Text()
		if GroupChoice == "" {
			fmt.Fprint(con, "Please enter a valid group name:\n")
			continue
		}
		HandleRegister(name, GroupChoice, con, s)
		
		break
	}
	
	go HandleWrite(Client)
	Handlemessage(Client, s)
}
