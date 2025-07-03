package program

import (
	"os"
	"net"
	"fmt"
)

func StartServer(args []string) {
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
