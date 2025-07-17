package program

import (
	"fmt"
	"net"
)

func AddConnection(conn net.Conn) {
	ConnectionsMutex.Lock()
	Connections = append(Connections, &Conn{connection: conn})
	ConnectionsMutex.Unlock()
	ConnectionSignal.Broadcast()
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
	ConnectionSignal.Broadcast()
}

func AcceptConnections(l net.Listener) {
	go WaitRoom()

	for {
		connection, err := l.Accept()
		if err != nil {
			fmt.Println("Connection Error:", err)
			continue
		}
		WaitMutex.Lock()
		WaitList = append(WaitList, &Waiter{conn: connection, IsAlerted: false})
		ConnectionSignal.Broadcast()
		WaitMutex.Unlock()
	}
}

func WaitRoom() { // dev
	for {
		WaitMutex.Lock()
		for _, w := range WaitList {
			if len(Connections) < MaxUsers {
				go HandleConnection(w.conn)
				WaitList = RemoveWatier(WaitList, w)
				ConnectionSignal.L.Lock()
				ConnectionSignal.Wait()
				ConnectionSignal.L.Unlock()
			} else if !w.IsAlerted {
				w.Alert()
			}
		}
		WaitMutex.Unlock()
		if len(Connections) == MaxUsers {
			ConnectionSignal.L.Lock()
			ConnectionSignal.Wait()
			ConnectionSignal.L.Unlock()
		}
	}
}

func RemoveWatier(list []*Waiter, wtr *Waiter) []*Waiter {
	var res []*Waiter
	for _, w := range list {
		if w != wtr {
			res = append(res, w)
		}
	}
	return res
}
