package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

type Response struct {
	StatusCode  StatusCode
	StatusText  string
	HTTPVersion string
	Headers     map[string]string
	Body        []byte
}

func NewResponse(httpVersion string, statusCode StatusCode) *Response {
	return &Response{
		HTTPVersion: httpVersion,
		StatusCode:  statusCode,
		Headers:     make(map[string]string),
	}
}

func (r *Response) WriteTo(conn net.Conn) error {
	writer := bufio.NewWriter(conn)

	fmt.Fprintf(writer, "%s %d %s\r\n", r.HTTPVersion, r.StatusCode, r.StatusText)

	if len(r.Body) > 0 {
		r.Headers["Content-Length"] = fmt.Sprintf("%d", len(r.Body))
	}

	r.Headers["Date"] = time.Now().UTC().Format(time.RFC1123)

	for key, value := range r.Headers {
		fmt.Fprintf(writer, "%s: %s\r\n", key, value)
	}

	writer.WriteString("\r\n")
	if len(r.Body) > 0 {
		writer.Write(r.Body)
	}

	return writer.Flush()

}

func Ok(httpVersion string, body []byte) *Response {
	return &Response{
		StatusCode:  StatusOK,
		StatusText:  StatusOK.String(),
		HTTPVersion: string(httpVersion),
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: body,
	}
}

func NotFound(httpVersion string, path string) *Response {
	return &Response{
		StatusCode:  StatusNotFound,
		StatusText:  StatusNotFound.String(),
		HTTPVersion: string(httpVersion),
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: []byte("Not Found " + path),
	}
}

func InternalServorError(httpVersion string) *Response {
	return &Response{
		StatusCode:  StatusInternalServerError,
		StatusText:  StatusInternalServerError.String(),
		HTTPVersion: httpVersion,
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
	}
}
