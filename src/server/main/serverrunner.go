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

	//Ports for inner communication between the servers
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

	routerListener, err := context.NewSocket(zmq4.REP)
	if err != nil {
		log.Fatalf("Failed to create socket for router communication: %v", err)
	}
	defer routerListener.Close()

	routerAddress := fmt.Sprintf("tcp://127.0.0.1:%d", config.RoutersPorts[0]+1)
	if err := routerListener.Connect(routerAddress); err != nil {
		fmt.Println("Error connecting:", err)
	}

	if err := out.Connect(outAddr); err != nil {
		fmt.Println("Error connecting:", err)
	}

	if err := in.Bind(inAddr); err != nil {
		fmt.Println("Error connecting:", err)
	}

	go listen_to_nodes(in)
	go listen_to_router(routerListener)

	select {}
}

func listen_to_nodes(in *zmq4.Socket) {
	for {
		_, err := in.Recv(0)
		if err != nil {
			fmt.Println("Error receiving message: ", err)
			continue
		}
		fmt.Println("Received message")

	}
}

func listen_to_router(routerListener *zmq4.Socket) {
	for {
		msg, err := routerListener.RecvMessageBytes(0)
		if err != nil {
			log.Fatalf("error listening: %v", err)
		}
		fmt.Println(msg[0])

		if _, err := routerListener.SendMessage([]byte("ACK")); err != nil {
			log.Printf("Error sending acknowledgment: %v", err)
		} else {
			fmt.Println("Acknowledgment sent")
		}

	}
}
