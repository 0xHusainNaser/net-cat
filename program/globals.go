package program

import (
	"sync"
	"net"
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


