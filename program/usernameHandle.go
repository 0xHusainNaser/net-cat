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
	for len(userName) < 3 || len(userName) > 20 || userName == "Server" {
	beggining:
		connection.Write([]byte("[ ENTER YOUR NAME ]:"))
		userName, err = reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		userName = InputSanitization(userName)
		if len(userName) == 1 || strings.Contains(userName, " ") {
			userName = ""
			continue
		}

		temp := strings.Fields(strings.TrimSpace(userName))

		if len(temp) == 0 {
			goto beggining
		}
		userName = strings.Fields(strings.TrimSpace(userName))[0]
		if CheckUserName(userName) {
			goto beggining
		}
	}
	return userName, nil
}
