package main

import (
	"flag"
	"fmt"
	"log"

	"sdle/src/server"
	"sdle/src/utils"
	"strconv"

	"github.com/pebbe/zmq4"
)

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()

	config, err := utils.LoadConfig("../config.json", -1)
	if err != nil {
		log.Fatalf("Failed to load config")
	}

	hr := server.NewHashRing(len(config.ServerPorts))
	for _, node := range config.ServerPorts {
		server := server.NewServer(strconv.Itoa(node), fmt.Sprintf("tcp://127.0.0.1:%d", node))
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
				if _, err := readClientMessage(frontend); err != nil {
					log.Printf("Error reading client message: %v", err)
					continue
				}
				fmt.Println("Read message correctly")

				if _, err = backend.SendMessage("teste", "omg"); err != nil {
					log.Printf("Error sending message to frontend: %v", err)
				}
				fmt.Println("Message sent")

				/* err = sendClientMessage(backend, payload, hr)
				if err != nil {
					log.Printf("Error sending message to backend: %v", err)
					continue
				}
				fmt.Println("Sent message correctly") */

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

func readClientMessage(frontend *zmq4.Socket) ([]byte, error) {
	msgParts, _ := frontend.RecvMessageBytes(0)
	payload := msgParts[2] //zeromq sends 3 parts, the first is some kind of header , ten the delimiter and then the payload itself
	return payload, nil
}

/* func sendClientMessage(backend *zmq4.Socket, payload []byte, hr *server.HashRing) error {
	sl, err := utils.Deserialize(payload)
	if err != nil {
		return err
	}

	id := sl.Id
	server := hr.GetServer(id)
	port, err := strconv.Atoi(server.Name)
	if (err != nil){
		return err
	}
	msg := []interface{}{fmt.Sprintf("tcp://127.0.0.1:%d", port + 2), "", payload}
	if _, err := backend.SendMessage(msg); err != nil {
		fmt.Println("2")
		return err
	}
	fmt.Println("1")
	return nil
} */
