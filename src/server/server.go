package main

import (
	"log"
	"sync"

	"github.com/pebbe/zmq4"
)

type Server struct {
	Socket   *Socket
	Database *Database
	Message  string
	Mutex    sync.Mutex
}

func NewServer(port int) *Server {
	var socket *Socket = NewSocket(port, zmq4.REP)
	var database *Database = NewDatabase(port + 2000)

	return &Server{
		Socket:   socket,
		Database: database,
	}
}

func (s *Server) Send(message string) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	s.Message = message
}

func (s *Server) Receive() string {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	return s.Message
}

func (s *Server) Run() {
	s.Socket.socket_bind()
	defer s.Socket.socket_close()

	for {
		m, err := s.Socket.comm.Recv(0)
		log.Print("Message: ", m)
		if err != nil {
			log.Print("Error receiving message")
			log.Fatal(err)
			log.Print("Error receiving message")
		}

		log.Printf(" - Request received: %s", m)
		ConsumeMessage(s.Database, m)
	}
}
