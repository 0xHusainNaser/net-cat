package program

import (
	"bufio"
	"net"
	"strings"
)

func UpdateUserName(connection net.Conn, user string) {
	for _, c := range Connections {
		if c.connection == connection {
			c.username = user
		}
	}
}

func CheckUserName(user string) bool {
	ConnectionsMutex.Lock()
	defer ConnectionsMutex.Unlock()
	for _, c := range Connections {
		if c.username == user {
			return true
		}
	}
	return false
}

func GetUserName(connection net.Conn, reader *bufio.Reader) (string, error) {
	var userName string // if doesnt work please use userName := ""
	var err error
	for {
		connection.Write([]byte("[ ENTER YOUR NAME ]:"))
		userName, err = reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		userName, _ = InputSanitization(userName)
		temp := strings.Fields(strings.TrimSpace(userName))
		if len(userName) == 1 || len(temp) == 0 {
			userName = ""
			connection.Write([]byte("ERROR: username is empty\n"))
			continue
		}
		if strings.Contains(userName, " ") {
			userName = ""
			connection.Write([]byte("ERROR: username can not contain spaces\n"))
			continue
		}
		userName = strings.TrimSpace(userName)
		// checkUserNAme was messing
		if CheckUserName(userName) {
			connection.Write([]byte("ERROR: username is already taken\n"))
			userName = ""
			continue
		}
		if !(len(userName) < 3 || len(userName) > 20) {
			break
		} else {
			connection.Write([]byte("ERROR: username is too short or long!\n"))
		}
	}
	return userName, nil
}
