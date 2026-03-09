package chat

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	// "os"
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
		fmt.Print("connect1")
		client, err := HandleRegister(name, con, s)
		Client = client
		if err != nil {
			fmt.Print("connect2")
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
		fmt.Print("connect3")
		break
	}

	// users.Lock()
	// users.info[con] = name
	// users.Unlock()

	// if len(name) == 0 {
	// 	delete(users.info, con)
	// 	return
	// }

	// history, err := os.ReadFile("assets/history.txt")

	// if err != nil {
	// 	fmt.Println("Error reading history:", err)
	// 	return
	// } else {
	// 	con.Write(history)
	// }

	// if len(name) != 0 {
	// 	Msg <- Messages{ConSender: con, NameS: name, Text: fmt.Sprintf("\033[42m%s has joined our chat...\033[0m", name), Normal: true}
	// }
	fmt.Print("connect4")
	go HandleWrite(Client)
	Handlemessage(Client, s)

	// delete(users.info, con)
}
