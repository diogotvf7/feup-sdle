package server

import (
	"fmt"
	"time"
)

type Server struct {
	Port       int
	URL        string
	Status     bool
	LastUpdate time.Time
}

func NewServer(port int, url string) *Server {
	return &Server{
		Port:       port,
		URL:        url,
		Status:     true,
		LastUpdate: time.Now(),
	}
}

func (s *Server) SetStatus(status bool) {
	s.Status = status
	s.LastUpdate = time.Now()
}

func (s *Server) Update() {
	s.LastUpdate = time.Now()
}

func (s *Server) String() string {
	return fmt.Sprintf("%d", s.Port)
}
