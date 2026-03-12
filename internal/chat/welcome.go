package chat

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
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
	groupName := ""
	group := NewGroup("default")
	groupIdx := -1
	groups := []string{}
	for groupName := range s.groups {
		groups = append(groups, groupName)
	}
	scanner := bufio.NewScanner(con)
	for scanner.Scan() {
		if name == "" {
			name = scanner.Text()
			if name == "" {
				fmt.Fprint(con, "Please enter a valid name:\n")
				name = ""
				continue
			}
		} else {
			if len(groups) > 0 {
				fmt.Fprint(con, "Enter (1) to join a group or (2) to create a new group:\n")
			} else {
				fmt.Fprint(con, "No groups available. Please create a new group.\n")
			}
			choice := scanner.Text()
			if choice == "1" && len(groups) > 0 {
				fmt.Fprint(con, "Available groups:\n")
				for i, group := range groups {
					fmt.Fprintf(con, "%d: %s\n", i+1, group)
				}
				fmt.Fprint(con, "Enter the number of the group you want to join:\n")
				groupChoice := scanner.Text()
				idx, err := strconv.Atoi(groupChoice)
				if err != nil || idx < 1 || idx > len(groups) {
					fmt.Fprint(con, "Invalid choice. Please enter a valid number:\n")
					continue
				}
				groupIdx = idx - 1
				groupName = groups[groupIdx]
				group = NewGroup(groupName)
				Client = NewClient(name, con, group)
				register(Client, s)
			} else if choice == "2" {
				fmt.Fprint(con, "Enter the name of the new group:\n")
				groupName = scanner.Text()
				if groupName == "" {
					fmt.Fprint(con, "Please enter a valid group name:\n")
					continue
				}
				groupIdx = len(groups)
				group = NewGroup(groupName)
				Client = NewClient(name, con, group)
				err := register(Client, s)
				if err != nil {
					if errors.Is(err, ErrNameAlreadyExists) {
						fmt.Fprint(con, "A client with that name already exists. Please enter a different name:\n")
						name = ""
						continue
					} else if errors.Is(err, ErrClientLimitExceeded) {
						fmt.Fprint(con, "Client limit exceeded. Please try again later.\n")
						return
					} else {
						fmt.Fprint(con, "An error occurred during registration. Please try again.\n")
						return
					}
				}

			} else {
				fmt.Fprint(con, "Invalid choice. Please enter (1) or (2):\n")
				continue
			}
			break
		}
	}
	go HandleWrite(Client)
	Handlemessage(Client, s)
}
