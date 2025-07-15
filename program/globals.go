package program

import (
	"net"
	"sync"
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

type Waiter struct {
	conn      net.Conn
	IsAlerted bool
}

func (w *Waiter) Alert() {
	w.conn.Write([]byte("You are currently in a waitList please hold untill space is available!\n"))
	w.IsAlerted = true
}

var (
	Port             = "5050"
	Chat             []Message
	Connections      []*Conn
	ChatSignal       = sync.NewCond(&sync.Mutex{})
	ConnectionSignal = sync.NewCond(&sync.Mutex{})
	ChatMutex        sync.Mutex
	ConnectionsMutex sync.Mutex
	LastWriter       net.Conn
	WaitList         []*Waiter
	WaitMutex        sync.Mutex
	MaxUsers         = 3
)
