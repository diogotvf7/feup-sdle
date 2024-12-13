package server

import "fmt"

type Server struct {
	Port   int
	URL    string
	Status bool
}

func NewServer(port int, url string) *Server {
	return &Server{
		Port:   port,
		URL:    url,
		Status: true,
	}
}

func (s *Server) SetStatus(status bool) {
	s.Status = status
}

func (s *Server) String() string {
	return fmt.Sprintf("%d", s.Port)
}
