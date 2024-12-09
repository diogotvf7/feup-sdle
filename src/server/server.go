package server

type Server struct {
	port string
	url  string
}

func NewServer(Name string, URL string) *Server {
	return &Server{
		port: Name,
		url:  URL,
	}
}

func (s *Server) GetPort() string {
	return s.port
}

func (s *Server) GetUrl() string {
	return s.url
}