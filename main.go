package main

import (
	p "net-cat/program"
	"os"
)

func main() {
	go p.CreateGui()
	p.StartServer(os.Args)
}

// please remove the optional history, it has some bugs

