package program

import (
	"fmt"
	"net"
)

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

