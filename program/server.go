package program

import (
	"net"
	"os"
)

func StartServer(args []string) {
	if len(os.Args) == 2 {
		Port = os.Args[1]
	} else if len(os.Args) > 2 {
		UsageError()
	}

	listener, err := net.Listen("tcp", "0.0.0.0:"+Port)
	Check(err, "ERROR: faild to initiate server")
	defer listener.Close()
	// fmt.Println("listening on", HOST+":"+Port, fmt.Sprintf(", Use netcat to join: 'nc %s %s'", HOST, Port))
	go AcceptConnections(listener)
	go UpdateConnections()
	select {}
}
