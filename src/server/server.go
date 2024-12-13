package server

type Server struct {
	port int
	url  string
}

func NewServer(Port int, URL string) *Server {
	return &Server{
		port: Port,
		url:  URL,
	}
}

func (s *Server) GetPort() int {
	return s.port
}

func (s *Server) GetUrl() string {
	return s.url
}