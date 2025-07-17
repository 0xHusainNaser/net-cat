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
	AddConnection(connection)
	// ConnectionSignal.Signal()
	defer RemoveConnection(connection)
	reader := bufio.NewReader(connection)
	WelcomeChat(connection)
	// reading the username
	userName, err := GetUserName(connection, reader)
	if err != nil {
		return
	}
	// adding the connection to the connections
	UpdateUserName(connection, userName)
	err = WriteHistory(connection)
	if err != nil {
		return
	}

	// broadcasting
	ChatWriter(fmt.Sprintf("%s has joined our chat...\n", userName), time.Now().Format("2006-01-02 15:04:05"), "S", connection)
	defer func() {
		ChatWriter(fmt.Sprintf("%s has left our chat...\n", userName), time.Now().Format("2006-01-02 15:04:05"), "S", nil)
	}()

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		var invalid bool
		message, invalid = InputSanitization(message)
		if invalid {
			message = ""
			connection.Write([]byte("ERROR: invalid  input!\n"))
		}
		if strings.TrimSpace(message) == "/rename" {
			temp := userName
			userName, err = GetUserName(connection, reader)
			if err != nil {
				return
			}
			ChatWriter(fmt.Sprintf("{%s} changed his name to {%s}\n", temp, userName), time.Now().Format("2006-01-02 15:04:05"), "S", connection)
			UpdateUserName(connection, userName)
			continue
		}

		if strings.TrimSpace(message) == "/quit" {
			return
		}

		if strings.TrimSpace(message) == "/history" {
			if err = WriteHistory(connection); err != nil {
				return
			}
		}
		if strings.TrimSpace(message) == "/help" {
			helpMessage := "Available Commands:\n/rename   - Change your username\n/quit     - Leave the chat\n/history  - View previous messages\n/help     - Show this help message\n"
			connection.Write([]byte(helpMessage))
		}
		ChatWriter(message, time.Now().Format("2006-01-02 15:04:05"), userName, connection)
		// if message != "" {
		// 	ChatWriter(message, time.Now().Format("2006-01-02 15:04:05"), userName, connection)
		// } this will never be used, because the message will alwats atleast contain a "\n" char in it
	}
}
