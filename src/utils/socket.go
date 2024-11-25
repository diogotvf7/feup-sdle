package utils

import (
	"log"

	"github.com/pebbe/zmq4"
)

type Socket struct {
	URL  string
	comm *zmq4.Socket
}

func NewSocket(URL string, t zmq4.Type) *Socket {
	comm, err := zmq4.NewSocket(t)
	if err != nil {
		log.Fatal(err)
	}

	return &Socket{
		URL:  URL,
		comm: comm,
	}
}

func (s *Socket) Bind() {
	err := s.comm.Bind(s.URL)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf(" - Socket listening %s", s.URL)
}

func (s *Socket) Close() {
	s.comm.Close()
}
