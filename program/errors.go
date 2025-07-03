package program

import (
	"fmt"
	"os"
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
