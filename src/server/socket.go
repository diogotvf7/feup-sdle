package main

import (
	"fmt"
	"log"

	"github.com/pebbe/zmq4"
)

type Socket struct {
	Port int
	URL  string
	comm *zmq4.Socket
}

func NewSocket(port int, t zmq4.Type) *Socket {
	var URL string = fmt.Sprintf("tcp://localhost:%d", port)

	comm, err := zmq4.NewSocket(t)
	if err != nil {
		log.Fatal(err)
	}

	return &Socket{
		Port: port,
		URL:  URL,
		comm: comm,
	}
}

func (s *Socket) socket_bind() {
	err := s.comm.Bind(s.URL)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf(" - Socket listening %s", s.URL)
}

func (s *Socket) socket_close() {
	s.comm.Close()
}
