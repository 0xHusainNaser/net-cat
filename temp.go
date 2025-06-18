package main

// import (
// 	"bufio"
// 	"fmt"
// 	"net"
// 	"os"
// 	"strings"
// 	"sync"
// )

// const (
// 	HOST = "localhost"
// 	PORT = ":5050"
// )

// var (
// 	Chat             []string
// 	Connections      []net.Conn
// 	ChatSignal       = sync.NewCond(&sync.Mutex{})
// 	ChatMutex        sync.Mutex
// 	ConnectionsMutex sync.Mutex
// )

// func Check(err error, message string) {
// 	if err != nil {
// 		fmt.Println(message)
// 		os.Exit(1)
// 	}
// }

// func RemoveConnection(connection net.Conn) {
// 	ConnectionsMutex.Lock()
// 	var temp []net.Conn
// 	for _, c := range Connections {
// 		if c != connection {
// 			temp = append(temp, c)
// 		}
// 	}
// 	Connections = temp
// 	ConnectionsMutex.Unlock()
// }

// func HandleConnection(connection net.Conn) {
// 	defer connection.Close()
// 	reader := bufio.NewReader(connection)

// 	connection.Write([]byte("Please Enter your name: "))
// 	user, err := reader.ReadString('\n')
// 	if err != nil || len(user) == 0 {
// 		fmt.Println("Faild to read Username!\nconnection closing!")
// 		return
// 	}
// 	user = strings.TrimSpace(strings.Fields(user)[0])

// 	if len(user) < 3 {
// 		fmt.Println("Username too short!\nconnection closing!")
// 		return
// 	}


// 	ChatMutex.Lock() 
// 	connection.Write([]byte(strings.Join(Chat, "\n")))
// 	Chat = append(Chat, fmt.Sprintf("New User Joined: %s\n", user))
// 	ChatMutex.Unlock()
// 	ChatSignal.Signal()


// 	for {
// 		message, err := reader.ReadString('\n')
// 		if err != nil {
// 			RemoveConnection(connection)
// 			fmt.Printf("Client %s disconnected\n", connection.RemoteAddr())
// 			return
// 		}
// 		ChatMutex.Lock()
// 		Chat = append(Chat, fmt.Sprintf("%s: %s", user, message))
// 		ChatMutex.Unlock()
// 		ChatSignal.Signal()
// 	}
// }

// func UpdateConnections() {
// 	for {
// 		ChatSignal.L.Lock()
// 		ChatSignal.Wait()
// 		ChatSignal.L.Unlock()

// 		ConnectionsMutex.Lock()
// 		for _, c := range Connections {
// 			c.Write([]byte(Chat[len(Chat)-1]))
// 		}
// 		ConnectionsMutex.Unlock()
// 	}
// }

// func AcceptConnections(l net.Listener) {
// 	for {
// 		connection, err := l.Accept()
// 		if err != nil {
// 			fmt.Println("Connection Error:", err)
// 			continue
// 		}
// 		ConnectionsMutex.Lock()
// 		Connections = append(Connections, connection)
// 		ConnectionsMutex.Unlock()
// 		go HandleConnection(connection)
// 	}
// }

// func main() {
// 	listener, err := net.Listen("tcp", HOST+PORT)
// 	Check(err, "ERROR: faild to initiate server")
// 	defer listener.Close()
// 	fmt.Println("listening on", HOST+PORT)
// 	go AcceptConnections(listener)
// 	go UpdateConnections()
// 	select {}
// }
