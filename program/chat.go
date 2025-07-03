package program

import (
	"net"
	"strings"
	"fmt"
	"time"
	"bufio"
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
			m.sender.Write([]byte(fmt.Sprintf("[%s][%s]: ", time.Now().Format("2006-01-02 15:04:05"), m.username)))
			ChatMutex.Unlock()
			ChatSignal.L.Unlock()
			continue
		}
		ConnectionsMutex.Lock()
		var list []string
		if strings.TrimSpace(m.body) == "/users" {
			for _, c := range Connections {
				list = append(list, c.username)
			}
		}
		for _, c := range Connections {
			if c.connection != m.sender {
				c.connection.Write([]byte("\n" + fmt.Sprintf("[%s][%s]: %s", m.timestamp, m.username, m.body)))
			}
			if strings.TrimSpace(m.body) == "/users" {
				usersMessage := fmt.Sprintf("Currnt users are [%s]\n",strings.Join(list, ", "))
				c.connection.Write([]byte(fmt.Sprintf("[%s][%s]: %s", m.timestamp, "Server", usersMessage)))
				Chat = append(Chat, Message{body: usersMessage, username: "Server", timestamp: m.timestamp, sender: nil})
			}
			c.connection.Write([]byte(fmt.Sprintf("[%s][%s]: ", time.Now().Format("2006-01-02 15:04:05"), c.username)))
		}
		ConnectionsMutex.Unlock()
		ChatMutex.Unlock()
		ChatSignal.L.Unlock()
	}
}

func WriteHistory(con net.Conn, r *bufio.Reader) error {
	for _, m := range Chat {
		_, err := con.Write([]byte(fmt.Sprintf("[%s][%s]: %s", m.timestamp, m.username, m.body)))
		if err != nil {
			return err
		}
	}
	return nil
}

