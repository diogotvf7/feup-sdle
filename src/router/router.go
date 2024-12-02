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

	dir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting current directory: %v", err)
	}
	fmt.Println("Current directory:", dir)

	config, err := utils.LoadConfig("../config.json", -1)
	if err != nil {
		log.Fatalf("Failed to load config")
	}

	hr := server.NewHashRing(len(config.ServerPorts))
	for _, node := range config.ServerPorts {
		server := server.NewServer(fmt.Sprintf("Node %d", node), fmt.Sprintf("tcp://127.0.0.1:%d", node))
		hr.AddServer(server)
	}

	context, err := zmq4.NewContext()
	if err != nil {
		log.Fatalf("Failed to create ZMQ context: %v", err)
	}

	frontend, _ := context.NewSocket(zmq4.ROUTER)
	defer frontend.Close()

	backend, _ := context.NewSocket(zmq4.DEALER)
	defer backend.Close()

	frontend.Bind(fmt.Sprintf("tcp://*:%d", *port))
	backend.Bind(fmt.Sprintf("tcp://*:%d", *port+1))

	poller := zmq4.NewPoller()
	poller.Add(frontend, zmq4.POLLIN)
	poller.Add(backend, zmq4.POLLIN)

	for key, value := range hr.GetServersHashes() {
		fmt.Printf("Key: %d, Value: %s\n", key, value)
	}

	for {
		sockets, _ := poller.Poll(-1)
		for _, end := range sockets {
			switch end.Socket {
			case frontend:
				msg, err := frontend.RecvMessage(0)
				if err != nil {
					log.Printf("Error receiving message from frontend: %v", err)
					continue
				}
				_, err = backend.SendMessage(msg)
				if err != nil {
					log.Printf("Error sending message to backend: %v", err)
				}

			case backend:
				msg, err := backend.RecvMessage(0)
				if err != nil {
					log.Printf("Error receiving message from backend: %v", err)
					continue
				}
				_, err = frontend.SendMessage(msg)
				if err != nil {
					log.Printf("Error sending message to frontend: %v", err)
				}
			}
		}
	}

}
