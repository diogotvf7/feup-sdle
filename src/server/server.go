package main

import (
	"fmt"
	"sync"

	"sdle/src/client/controller"
	"sdle/src/client/view"
	"sdle/src/database"
	"sdle/src/utils"

	"github.com/pebbe/zmq4"
)

type Server struct {
	Port       int
	URL        string
	Controller controller.CLIController
	Socket     *utils.Socket
	Message    string
	Mutex      sync.Mutex
}

func NewServer(port int) (*Server, error) {
	var URL string = fmt.Sprintf("tcp://127.0.0.1:%d", port)

	dbController, err := database.NewDatabaseController(port, "src/client/database/schema.sql", false)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database controller: %w", err)
	}

	view, err := view.NewCLIView()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize view: %w", err)
	}

	controller, err := controller.NewCLIController(dbController, view)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize controller %w", err)
	}

	return &Server{
		Port:       port,
		URL:        URL,
		Controller: *controller,
	}, nil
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
}
