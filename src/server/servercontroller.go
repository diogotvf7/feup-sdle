package server

import (
	"fmt"
	"sync"

	"sdle/src/client/view"
	"sdle/src/controller"
	"sdle/src/database"
	"sdle/src/utils"

	"github.com/pebbe/zmq4"
)

type ServerController struct {
	Port       int
	URL        string
	Controller controller.Controller
	Socket     *utils.Socket
	Message    string
	Mutex      sync.Mutex
}

func NewServerController(port int) (*ServerController, error) {
	var URL string = fmt.Sprintf("tcp://127.0.0.1:%d", port)

	dbController, err := database.NewDatabaseController(port, "src/client/database/schema.sql", false)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database controller: %w", err)
	}

	view, err := view.NewCLIView()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize view: %w", err)
	}

	controller, err := controller.NewController(dbController, view)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize controller %w", err)
	}

	return &ServerController{
		Port:       port,
		URL:        URL,
		Controller: *controller,
	}, nil
}

func (s *ServerController) AddSocket(t zmq4.Type) {
	s.Socket = utils.NewSocket(s.URL, t)
}

func (s *ServerController) Send(message string) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	s.Message = message
}

func (s *ServerController) Receive() string {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	return s.Message
}

func (s *ServerController) Run() {
	s.Socket.Bind()
	defer s.Socket.Close()
}
