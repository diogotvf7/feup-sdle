package utils

import (
	"fmt"
	"sync"
)

const DEBUG = true
const INFO = true
const ERROR = true

var mu = sync.Mutex{}

func LOG(msg ...string) {
	if len(msg) == 0 {
		return
	}
	var header = msg[0]

	mu.Lock()
	if header == "ERROR" && ERROR {
		fmt.Printf("\033[91m[%s]\033[39m ", header)
	} else if header == "DEBUG" && DEBUG {
		fmt.Printf("\033[32m[%s]\033[39m ", header)
	} else if INFO {
		fmt.Printf("\033[36m[%s]\033[39m ", header)
	}

	msg = msg[1:]

	for _, m := range msg {
		fmt.Print(m)
	}

	fmt.Println()
	mu.Unlock()
}
