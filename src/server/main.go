package main

import (
	"sdle/src/server/server"
)

func main() {
	server := server.NewServer(3000)
	server.Run()
}
