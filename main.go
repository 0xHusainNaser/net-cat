package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	USAGE_ERROR_MESSAGE = `Usage: go run . <optional - portNumber>`
	HOST                = "localhost"
)

type Conn struct {
	connection net.Conn
	username   string
}

type Message struct {
	body      string
	username  string
	timestamp string
	sender    net.Conn
}

var (
	Port             = "5050"
	Chat             []Message
	Connections      []*Conn
	ChatSignal       = sync.NewCond(&sync.Mutex{})
	ChatMutex        sync.Mutex
	ConnectionsMutex sync.Mutex
	LastWriter       net.Conn
)

func UsageError() {
	fmt.Println(USAGE_ERROR_MESSAGE)
	os.Exit(1)
}

func Check(err error, message string) {
	if err != nil {
		fmt.Println(message)
		os.Exit(1)
	}
}

func ChatWriter(m string, time string, user string, conn net.Conn) {
	ChatMutex.Lock()
	Chat = append(Chat, Message{body: m, username: user, timestamp: time, sender: conn})
	ChatMutex.Unlock()
	ChatSignal.Signal()
}

func AddConnection(conn net.Conn) {
	ConnectionsMutex.Lock()
	Connections = append(Connections, &Conn{connection: conn})
	ConnectionsMutex.Unlock()
}

func RemoveConnection(conn net.Conn) {
	ConnectionsMutex.Lock()
	var temp []*Conn
	for _, c := range Connections {
		if c.connection != conn {
			temp = append(temp, c)
		}
	}
	Connections = temp
	ConnectionsMutex.Unlock()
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
		connection.Write([]byte("\nServer: Please enter your name, must be at <3-20> characters long: "))
		userName, err = reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		if len(userName) == 1 {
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

		ChatWriter(message, time.Now().Format("2006-01-02 15:04:05"), userName, connection)
	}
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

func AcceptConnections(l net.Listener) {
	for {
		connection, err := l.Accept()
		if err != nil {
			fmt.Println("Connection Error:", err)
			continue
		}
		go HandleConnection(connection)
	}
}

func main() {
	if len(os.Args) == 2 {
		Port = os.Args[1]
	} else if len(os.Args) > 2 {
		UsageError()
	}

	listener, err := net.Listen("tcp", HOST+":"+Port)
	Check(err, "ERROR: faild to initiate server")
	defer listener.Close()
	fmt.Println("listening on", HOST+":"+Port, fmt.Sprintf(", Use netcat to join: 'nc %s %s'", HOST, Port))
	go AcceptConnections(listener)
	go UpdateConnections()
	select {}
}

// please remove the optional history, it has some bugs
