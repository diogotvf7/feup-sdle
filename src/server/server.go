package server

import (
	"fmt"
	"time"
)

type Server struct {
	Port int
	URL  string
	// Last time the server was seen up
	LastSeen time.Time
	// Server is up
	Up bool
}

func NewServer(port int, url string) *Server {
	return &Server{
		Port:     port,
		URL:      url,
		Up:       true,
		LastSeen: time.Now(),
	}
}

func (s *Server) Copy() *Server {
	return &Server{
		Port:     s.Port,
		URL:      s.URL,
		Up:       s.Up,
		LastSeen: s.LastSeen,
	}
}

func (s *Server) SetStatus(status bool) {
	s.Up = status
	s.LastSeen = time.Now()
}

func (s *Server) Update() {
	s.LastSeen = time.Now()
}

func (s *Server) String() string {
	status := ""
	if s.Up {
		status += " \033[92m✓\033[39m"
	} else {
		status += " \033[91m✗\033[39m"
	}

	return fmt.Sprintf("[%d%s]", s.Port, status)
}
