package program

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func HandleConnection(connection net.Conn) {
	defer connection.Close()
	reader := bufio.NewReader(connection)
	// reading the username
	userName, err := GetUserName(connection, reader)
	if err != nil {
		return
	}

	connection.Write([]byte("Server: you have joind the the channel\n"))

	// adding the connection to the connections
	AddConnection(connection)
	UpdateUserName(connection, userName)
	defer RemoveConnection(connection)
	err = WriteHistory(connection, reader)

	if err != nil {
		return
	}

	// broadcasting
	ChatWriter(fmt.Sprintf("%s has joined the channel\n", userName), time.Now().Format("2006-01-02 15:04:05"), "Server", connection)
	defer func() {
		ChatWriter(fmt.Sprintf("%s has left the channel\n", userName), time.Now().Format("2006-01-02 15:04:05"), "Server", connection)
	}()

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		if strings.TrimSpace(message) == "/rename" {
			temp := userName
			userName, err = GetUserName(connection, reader)
			if err != nil {
				return
			}
			ChatWriter(fmt.Sprintf("{%s} changed his name to {%s}\n", temp, userName), time.Now().Format("2006-01-02 15:04:05"), "Server", nil)
			UpdateUserName(connection, userName)
			continue
		}

		if strings.TrimSpace(message) == "/quit" {
			return
		}

		if strings.TrimSpace(message) == "/history" {
			if err = WriteHistory(connection, reader); err != nil {
				return
			}
		}
		if message != "" {
			ChatWriter(message, time.Now().Format("2006-01-02 15:04:05"), userName, connection)
		}
	}
}
