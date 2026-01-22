package main

import (
	"fmt"
	"net"
)

type Server struct {
	Addr   string
	Router *Router
}

func NewServer(addr string) *Server {
	return &Server{
		Addr:   addr,
		Router: NewRouter(),
	}
}

func (s *Server) Handle(method HTTPMethod, path string, h Handler) {
	s.Router.Handle(method, path, h)
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}

	defer listener.Close()

	fmt.Printf("Server listening on %s\n", s.Addr)
	for {
		connection, err := listener.Accept()
		if err != nil {
			// LOGING
			fmt.Println("Accept Error: ", err)
		}

		go handleConnection(connection, s.Router)
	}
}

func handleConnection(conn net.Conn, router *Router) {
	fmt.Println("Connection Accepted")
	defer conn.Close()

	req, err := ParseRequest(conn)

	if err != nil {
		fmt.Println("Error parsing the req")
		return
	}

	resp := router.ServeHTTP(req)
	err = resp.WriteTo(conn)
	if err != nil {
		fmt.Printf("Write error: %s", err)
	}
}
