package main

type Request struct {
	Method      HTTPMethod
	Path        string
	HTTPVersion string
	Headers     map[string]string
	Body        []byte
}

func NewRequest() *Request {
	return &Request{
		Headers:     make(map[string]string),
		HTTPVersion: "HTTP/1.1",
	}
}
