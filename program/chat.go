package program

import (
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func ChatWriter(m string, time string, user string, conn net.Conn) {
	ChatMutex.Lock()
	Chat = append(Chat, Message{body: m, username: user, timestamp: time, sender: conn})
	ChatMutex.Unlock()
	ChatSignal.Signal()
	// ChatSignal.Broadcast()
}

func UpdateConnections() {
	// handling the loging
	dir := "logs"
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		fmt.Println("ERROR: unable to create logs directory")
	}
	logFile, logErr := os.Create(fmt.Sprintf("%s/server_log-%s.log", dir, time.Now().Format("2006-01-02_15-04-05")))
	if logErr != nil {
		fmt.Println("ERROR: unable to create a log file")
	}

	for {
		ChatSignal.L.Lock()
		ChatSignal.Wait()
		ChatMutex.Lock()
		// ChatSignal.Broadcast()
		m := Chat[len(Chat)-1]
		if len(strings.TrimSpace(m.body)) == 0 {
			if len(Chat) != 0 {
				Chat = Chat[:len(Chat)-1]
			} else {
				Chat = []Message{}
			}
			m.sender.Write([]byte(fmt.Sprintf("[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), m.username)))
			ChatMutex.Unlock()
			ChatSignal.L.Unlock()
			continue
		}
		GuiChatSignal.Signal()
		ConnectionsMutex.Lock()
		var list []string
		var usersMessage string
		if strings.TrimSpace(m.body) == "/users" {
			for _, c := range Connections {
				list = append(list, c.username)
			}
			usersMessage = fmt.Sprintf("Currnt users are [%s]\n", strings.Join(list, ", "))
			m.sender.Write([]byte(usersMessage))
			Chat = append(Chat, Message{body: usersMessage, username: "S", timestamp: m.timestamp, sender: nil})
			m.body += usersMessage
		}
		for _, c := range Connections {

			if len(c.username) < 3 {
				continue
			}

			if c.connection != m.sender {
				if m.username == "S" {
					c.connection.Write([]byte("\n" + m.body))
				} else {
					c.connection.Write([]byte("\n" + fmt.Sprintf("[%s][%s]:%s", m.timestamp, m.username, m.body)))
				}
			}
			// if strings.TrimSpace(m.body) == "/users" {
			// 	c.connection.Write([]byte(usersMessage))
			// }
			c.connection.Write([]byte(fmt.Sprintf("[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), c.username)))
		}
		if logErr == nil {
			logFile.WriteString(fmt.Sprintf("[%s][%s]:%s", m.timestamp, m.username, m.body))
		}

		// if logErr == nil {
		// 	if m.username == "S" {
		// 		logFile.WriteString(m.body)
		// 	} else {
		// 		logFile.WriteString(fmt.Sprintf("[%s][%s]:%s", m.timestamp, m.username, m.body))
		// 	}
		// }
		// if you want to make like the chat

		ConnectionsMutex.Unlock()
		ChatMutex.Unlock()
		ChatSignal.L.Unlock()
	}
}

func WriteHistory(con net.Conn) error {
	for _, m := range Chat {
		var err error
		if m.username == "S" {
			_, err = con.Write([]byte(m.body))
		} else {
			_, err = con.Write([]byte(fmt.Sprintf("[%s][%s]:%s", m.timestamp, m.username, m.body)))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func ChatToString() string {
	var res strings.Builder
	for _, m := range Chat {
		if m.username == "S" {
			res.WriteString(m.body)
		} else {
			res.WriteString(fmt.Sprintf("[%s][%s]:%s", m.timestamp, m.username, m.body))
		}
	}
	return res.String()
}

func WelcomeChat(c net.Conn) {
	if len(LoadedArt) != 0 {
		c.Write(LoadedArt)
	} else {
		content, err := os.ReadFile(ASCII_ART_PATH)
		if err != nil {
			c.Write([]byte("Error Loading art. Welcome to TCP chat!\n"))
			return
		}
		LoadedArt = content
		c.Write(LoadedArt)
	}
}

func InputSanitization(input string) (string, bool) {
	var result strings.Builder
	err := false
	for _, c := range input {
		if ((c >= 32) && (c <= 127)) || c == '\n' {
			result.WriteRune(c)
		} else {
			err = true
		}
	}
	return result.String(), err
}
