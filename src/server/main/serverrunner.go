package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"sdle/src/server"
	"sdle/src/utils"

	"github.com/pebbe/zmq4"
)

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()

	var inAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port)
	var outAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port+1)

	config, err := utils.LoadConfig("../../config.json", *port)
	if err != nil {
		log.Fatalf("Failed to read the config: %v", err)
		os.Exit(1)
	}

	hr := server.NewHashRing(len(config.ServerPorts))
	for _, node := range config.ServerPorts {
		server := server.NewServer(fmt.Sprintf("Node %d", node), fmt.Sprintf("tcp://127.0.0.1:%d", node))
		hr.AddServer(server)
	}

	context, _ := zmq4.NewContext()
	defer context.Term()

	out, _ := context.NewSocket(zmq4.REQ)
	defer out.Close()

	in, _ := context.NewSocket(zmq4.REP)
	defer in.Close()

	out.Connect(outAddr)
	in.Bind(inAddr)

	go listen_to_nodes(in)

	select {}
}

func listen_to_nodes(in *zmq4.Socket) {
	for {
		msg, err := in.Recv(0)
		if err != nil {
			fmt.Println("Error receiving message: ", err)
			continue
		}
		fmt.Println("Received message:", msg)

		_, err = in.Send("Message received", 0)
		if err != nil {
			fmt.Println("Error sending reply: ", err)
		}
	}
}
