package chat

import (
	"bufio"
	// "errors"
	"fmt"
	"net"
	"net-cat/lib/strconv"
	"strings"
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

	var Client *Client = NewClient("", con, nil)
	name := ""
	groups := []string{}
	createJoinChoice := "0"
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
			name = strings.TrimSpace(name)
			Client.name = name
		}
		if len(groups) == 0 {
			Client = createJoinGroup(con, s, Client)
			err := register(Client, s)
			if err != nil {
				fmt.Fprint(con, "Error registering client: ", err)
				createJoinChoice = "0"
				continue
			}
			fmt.Fprint(con, "[YOU SUCCESSFULY CREATED AND JOINED ", Client.group.name, "]\n")
			break
		} else {
			if createJoinChoice == "0" {
				for {  
                    fmt.Fprint(con, "Enter 1 to join existing group or 2 to create new group:\n")
                    if !scanner.Scan() {
                        continue
                    }
                    createJoinChoice = scanner.Text()
                    if createJoinChoice == "1" || createJoinChoice == "2" {
                        break
                    } else {
                        fmt.Fprint(con, "Please select a Valid Option\n")
                        createJoinChoice = "0"
                    }
                }
				if createJoinChoice == "1" {
					Client = joinGroup(con, s, Client, scanner)
					err := register(Client, s)
					if err != nil {
						fmt.Fprint(con, "Error registering client: ", err)
						createJoinChoice = "0"
						continue
					}
					fmt.Fprint(con, "[YOU SUCCESSFULY JOINED ", Client.group.name, "]\n")
					break
				} else if createJoinChoice == "2" {
					Client = createJoinGroup(con, s, Client)
					err := register(Client, s)
					if err != nil {
						fmt.Fprint(con, "Error registering client: ", err)
						createJoinChoice = "0"
						continue
					}
					fmt.Fprint(con, "[YOU SUCCESSFULY JOINED ", Client.group.name, "]\n")
					break
				} else {
					fmt.Fprint(con, "Please select a Valid Option\n")
					createJoinChoice = "0"
					continue
				} 
			}
		}
	}
	go HandleWrite(Client)
	Handlemessage(Client, s)
}

func joinGroup(con net.Conn, s *Service, Client *Client, scanner *bufio.Scanner) *Client {
	groupName := ""
	group := NewGroup("default")
	groupIdx := -1
	// groups := []string{}
	// for groupName := range s.groups {
	// 	groups = append(groups, groupName)
	// }

	groupMap, groupList := s.GroupList()

	for i, group := range groupList {
		fmt.Fprint(con, fmt.Sprintf("%d. %s\n", i+1, group))
	}
	fmt.Fprint(con, "Enter the number of the group you want join\n")
	for scanner.Scan() {
		Idx, err := strconv.Atoi(scanner.Text())
		groupIdx = Idx
		if err != nil {
			fmt.Fprint(con, "Please enter a valid number:\n")
			groupIdx = -1
			continue
		}
		if groupIdx > 0 && groupIdx <= len(groupList) {
			groupName = groupList[groupIdx-1]
			group = groupMap[groupName]
			Client.group = group
			return Client
		} else {
			fmt.Fprint(con, "Please enter a valid number:\n")
			groupIdx = -1
			continue
		}
	}
	return Client
}

func createJoinGroup(con net.Conn, s *Service, Client *Client) *Client {
	groupName := ""
	group := NewGroup("default")
	fmt.Fprint(con, "Enter the name of the group you want to create\n")
	scanner := bufio.NewScanner(con)
	for scanner.Scan() {
		groupName = scanner.Text()
		if groupName == "" {
			fmt.Fprint(con, "Please enter a valid name:\n")
			groupName = ""
			continue
		}
		group = NewGroup(groupName)
		Client.group = group
		return Client
	}
	return Client
}
