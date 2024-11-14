package server

import (
	"fmt"
	"log"
	"os"
	"sync"

	"sdle/src/client/database"

	"github.com/pebbe/zmq4"
)

type Server struct {
	Port     int
	URL      string
	Database *database.DatabaseController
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

func create_socket(URL string, t zmq4.Type) *zmq4.Socket {
	server, err := zmq4.NewSocket(t)
	if err != nil {
		fmt.Println("Error 1")
		log.Fatal(err)
	}

	err = server.Bind(URL)
	if err != nil {
		fmt.Printf("Error binding to %s: %v\n", URL, err)
		log.Fatal(err)
	}

	log.Printf(" - Socket opened at %s", URL)

	return server
}

func (s *Server) Run() {

	socket := create_socket(s.URL, zmq4.REP)
	defer socket.Close()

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
