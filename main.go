package main

import "fmt"

func main() {

	server := NewServer(":8000")

	server.Handle(MethodGet, "/", HandlerFunc(func(r *Request) *Response {
		return handleHomePage(r)
	}))

	err := server.Start()
	if err != nil {
		fmt.Println("Server stop : %w", err)
	}
}

func handleHomePage(req *Request) *Response {
	return Ok(req.HTTPVersion, []byte("Welcome to my server"))
}
