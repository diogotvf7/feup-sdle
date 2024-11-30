package main

type Server struct {
	URL string
}

func NewServer(URL string) *Server {
	return &Server{
		URL: URL,
	}
}
