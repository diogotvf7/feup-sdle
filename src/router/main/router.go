package main

import (
	"flag"
	"fmt"
	"log"
	"sdle/src/utils"

	"github.com/pebbe/zmq4"
)

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()
	fmt.Println(*port)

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
	utils.SendHeartbeats(fmt.Sprintf("tcp://*:%d", *port+2))

	poller := zmq4.NewPoller()
	poller.Add(frontend, zmq4.POLLIN)
	poller.Add(backend, zmq4.POLLIN)

	for {
		sockets, _ := poller.Poll(-1)
		for _, end := range sockets {
			switch end.Socket {
			case frontend:
				msg, err := frontend.RecvMessageBytes(0)
				if err != nil {
					log.Printf("Error reading client message: %v", err)
					continue
				}
				if _, err = backend.SendMessage(msg); err != nil {
					log.Printf("Error sending message to frontend: %v", err)
				}
				fmt.Println("Sent something to my backend")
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
