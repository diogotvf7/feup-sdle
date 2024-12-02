package server

import (
	"fmt"

	"github.com/pebbe/zmq4"
	"sdle/src/utils"
)

type ServerRunner struct {
	HashRing *HashRing
	out      string
	in       string
}

func NewServerRunner(port int) *ServerRunner {
	var in string = fmt.Sprintf("tcp://127.0.0.1:%d", port)
	var out string = fmt.Sprintf("tcp://127.0.0.1:%d", port+1)

	config, _ := utils.LoadConfig("./server/server_config.json", port)

	hr := NewHashRing(3)
	for _, node := range config.ServerPorts {
		server := NewServer(fmt.Sprintf("Node %d", node), fmt.Sprintf("tcp://127.0.0.1:%d", node))
		hr.AddServer(server)
	}

	return &ServerRunner{
		HashRing: hr,
		out:      out,
		in:       in,
	}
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

func (sr *ServerRunner) Run() {
	context, _ := zmq4.NewContext()
	defer context.Term()

	out, _ := context.NewSocket(zmq4.REQ)
	defer out.Close()

	in, _ := context.NewSocket(zmq4.REP)
	defer in.Close()

	out.Connect(sr.out)
	in.Bind(sr.in)

	go listen_to_nodes(in)

	select {}
}
