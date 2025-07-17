package program

import (
	"net"
	"sync"
	"time"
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
	defer RemoveWatier(WaitList, w)
	go func() {
		for {
			_, err := w.conn.Write([]byte("\x00"))
			if err != nil {
				WaitList = RemoveWatier(WaitList, w)
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

var (
	Port             = "8989"
	Chat             []Message
	Connections      []*Conn
	ChatSignal       = sync.NewCond(&sync.Mutex{})
	ConnectionSignal = sync.NewCond(&sync.Mutex{})
	GuiChatSignal    = sync.NewCond(&sync.Mutex{})
	ChatMutex        sync.Mutex
	ConnectionsMutex sync.Mutex
	LastWriter       net.Conn
	WaitList         []*Waiter
	WaitMutex        sync.Mutex
	MaxUsers         = 10
)
