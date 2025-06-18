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

type Message struct {
	body   string
	sender net.Conn
}

var (
	Port             = "5050"
	Chat             []Message
	Connections      []net.Conn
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

func ChatWriter(m string, s net.Conn) {
	ChatMutex.Lock()
	Chat = append(Chat, Message{body: m, sender: s})
	ChatMutex.Unlock()
	ChatSignal.Signal()
}

func AddConnection(conn net.Conn) {
	ConnectionsMutex.Lock()
	Connections = append(Connections, conn)
	ConnectionsMutex.Unlock()
}

func RemoveConnection(conn net.Conn) {
	ConnectionsMutex.Lock()
	var temp []net.Conn
	for _, c := range Connections {
		if c != conn {
			temp = append(temp, c)
		}
	}
	Connections = temp
	ConnectionsMutex.Unlock()
}

func WriteHistory(con net.Conn, r *bufio.Reader) {
	con.Write([]byte("Server: Do you want to see the chat history? [Y/n]: "))
	res, err := r.ReadString('\n')
	if len(res) == 1 {
		return
	}
	res = strings.ToLower(strings.TrimSpace(strings.Fields(res)[0]))

	if err == nil && res == "y" || res == "yes" {
		for _, m := range Chat {
			con.Write([]byte(m.body))
		}
	}
}

func HandleConnection(connection net.Conn) {
	defer connection.Close()
	reader := bufio.NewReader(connection)

	var userName string // if doesnt work please use userName := ""
	var err error

	// reading the username
	for len(userName) < 3 || len(userName) > 20 {
		connection.Write([]byte("Server: Please enter your name, must be at <3-20> characters long:"))
		userName, err = reader.ReadString('\n')
		if err != nil {
			fmt.Println("Connection Faild.", connection.RemoteAddr())
			connection.Write([]byte("Server: connection faild to read username"))
			return
		}
		if len(userName) == 1 {
			continue
		}
		userName = strings.Fields(strings.TrimSpace(userName))[0]
	}

	WriteHistory(connection, reader)

	connection.Write([]byte("Server: you have joind the the channel\n"))

	// adding the connection to the connections
	AddConnection(connection)

	// broadcasting
	ChatWriter(fmt.Sprintf("[%s] Server: %s has joined the channel\n", time.Now().Format("2006-01-02 15:04:05"), userName), connection)
	defer func() {
		ChatWriter(fmt.Sprintf("[%s] Server: %s has left the channel\n", time.Now().Format("2006-01-02 15:04:05"), userName), connection)
	}()

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			RemoveConnection(connection)
			return
		}
		ChatWriter(fmt.Sprintf("[%s] %s: %s", time.Now().Format("2006-01-02 15:04:05"), userName, message), connection)
	}
}

func UpdateConnections() {
	for {
		ChatSignal.L.Lock()
		ChatSignal.Wait()
		ChatSignal.L.Unlock()

		ConnectionsMutex.Lock()
		m := Chat[len(Chat)-1]
		for _, c := range Connections {
			if c != m.sender {
				c.Write([]byte(m.body))
			}
		}
		ConnectionsMutex.Unlock()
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
