package server

type Server struct {
	Name string
	URL  string
}

func NewServer(Name string, URL string) *Server {
	return &Server{
		Name: Name,
		URL:  URL,
	}
}
