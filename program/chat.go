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
}

func UpdateConnections() {
	for {
		ChatSignal.L.Lock()
		ChatSignal.Wait()
		ChatMutex.Lock()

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
		ConnectionsMutex.Lock()
		var list []string
		var usersMessage string
		if strings.TrimSpace(m.body) == "/users" {
			for _, c := range Connections {
				list = append(list, c.username)
			}
			usersMessage = fmt.Sprintf("Currnt users are [%s]\n", strings.Join(list, ", "))
			m.sender.Write([]byte(usersMessage))
			Chat = append(Chat, Message{body: usersMessage, username: "Server", timestamp: m.timestamp, sender: nil})
			m.body += usersMessage
		}
		for _, c := range Connections {
			if c.connection != m.sender {
				c.connection.Write([]byte("\n" + fmt.Sprintf("[%s][%s]:%s", m.timestamp, m.username, m.body)))
			}
			// if strings.TrimSpace(m.body) == "/users" {
			// 	c.connection.Write([]byte(usersMessage))
			// }
			c.connection.Write([]byte(fmt.Sprintf("[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), c.username)))
		}
		ConnectionsMutex.Unlock()
		ChatMutex.Unlock()
		ChatSignal.L.Unlock()
	}
}

func WriteHistory(con net.Conn) error {
	for _, m := range Chat {
		var err error
		if m.sender == nil {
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

func WelcomeChat(c net.Conn) {
	if len(LoadedArt) != 0 {
		c.Write(LoadedArt)
	} else {
		content, err := os.ReadFile(ASCII_ART_PATH)
		if err != nil {
			c.Write([]byte("Error Loading art. Welcome to TCP chat!"))
			return
		}
		LoadedArt = content
		c.Write(LoadedArt)
	}
}

func InputSanitization(input string) string {
	var result strings.Builder
	for _, c := range input {
		if ((c >= 32) && (c <= 127)) || c == '\n' {
			result.WriteRune(c)
		}
	}
	return result.String()
}
