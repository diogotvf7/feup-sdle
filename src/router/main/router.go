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

	config, err := utils.LoadConfig("../config.json")

	context, err := zmq4.NewContext()
	if err != nil {
		log.Fatalf("Failed to create ZMQ context: %v", err)
	}

	frontend, _ := context.NewSocket(zmq4.ROUTER)
	defer frontend.Close()

	backend, _ := context.NewSocket(zmq4.DEALER)
	defer backend.Close()

	sub, _ := context.NewSocket(zmq4.SUB)
	defer sub.Close()

	sub.SetSubscribe("")

	pub, _ := context.NewSocket(zmq4.PUB)
	defer pub.Close()

	for _, port := range config.ServerPorts {
		serverPubAddr := fmt.Sprintf("tcp://127.0.0.1:%d", port+3)
		err := sub.Connect(serverPubAddr)
		if err != nil {
			log.Fatalf("Failed to connect to server PUB socket at %s: %v", serverPubAddr, err)
		}
		fmt.Printf("Connected SUB socket to server PUB socket at %s\n", serverPubAddr)
	}
	pub.Bind(fmt.Sprintf("tcp://*:%d", *port+3))

	frontend.Bind(fmt.Sprintf("tcp://*:%d", *port))
	backend.Bind(fmt.Sprintf("tcp://*:%d", *port+1))
	utils.SendHeartbeats(fmt.Sprintf("tcp://*:%d", *port+2))

	poller := zmq4.NewPoller()
	poller.Add(frontend, zmq4.POLLIN)
	poller.Add(backend, zmq4.POLLIN)
	poller.Add(sub, zmq4.POLLIN)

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
			case sub:
				fmt.Println("Received something on sub socket.")
				msgParts, err := sub.RecvMessage(0)
				if err != nil {
					fmt.Printf("Error receiving message from server's PUB: %v\n", err)
					continue
				}

				topic := msgParts[0]
				sl := []byte(msgParts[1])

				_, error := pub.SendMessage(topic, sl)
				if error != nil {
					fmt.Printf("Error sending message to client's SUB: %v\n", error)
				} else {
					log.Println("Sent message on pub socket.")
				}
			}
		}
	}
}
