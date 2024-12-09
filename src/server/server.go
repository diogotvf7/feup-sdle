package server

type Server struct {
	Port int
	URL  string
}

func NewServer(port int, url string) *Server {
	return &Server{
		Port: port,
		URL:  url,
	}
}
