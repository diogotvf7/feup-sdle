package server

type Server struct {
	Port   int
	URL    string
	status bool
}

func NewServer(port int, url string) *Server {
	return &Server{
		Port:   port,
		URL:    url,
		status: true,
	}
}
