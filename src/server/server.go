package main

import (
	"fmt"
	"os"
	"sync"

	"sdle/src/database"
	"sdle/src/utils"
	"github.com/pebbe/zmq4"
)

type Server struct {
	Port     int
	URL      string
	Database *database.DatabaseController
	Socket   *utils.Socket
	Message  string
	Mutex    sync.Mutex
}

func NewServer(port int) *Server {
	var URL string = fmt.Sprintf("tcp://127.0.0.1:%d", port)

	return &Server{
		Port: port,
		URL:  URL,
	}
}

func (s *Server) AddSocket(t zmq4.Type) {
	s.Socket = utils.NewSocket(s.URL, t)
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
	s.Socket.Bind()
	defer s.Socket.Close()

	_, err := database.NewDatabaseController(s.Port+2000, "src/client/database/schema.sql", false)
	if err != nil {
		fmt.Println("Error initializing database:", err)
		os.Exit(1)
	}

	/* for {
		m, err := socket.Recv(0)
		if err != nil {
			log.Print("Error receiving message")
			log.Fatal(err)
			log.Print("Error receiving message")
		}

		log.Printf(" - Request received: %s", m)
		ConsumeMessage(db, m)
	} */
}
