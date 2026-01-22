package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

const MaxHeaderSize = 8192
const MaxBodySize = 10485760

func ParseRequest(conn net.Conn) (*Request, error) {
	buf := make([]byte, 0, MaxHeaderSize)
	tmp := make([]byte, 256)

	for {
		n, err := conn.Read(tmp)
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		if len(buf)+n > MaxHeaderSize {
			return nil, fmt.Errorf("Request Headers too large")
		}

		buf = append(buf, tmp[:n]...)

		if bytes.Contains(buf, []byte("\r\n\r\n")) {
			break
		}

	}

	parts := strings.SplitN(string(buf), "\r\n\r\n", 2)

	if len(parts) < 1 {
		return nil, fmt.Errorf("Invalid Request")
	}

	headerBytes := parts[0]

	var bodyStart []byte

	if len(parts) == 2 {
		bodyStart = []byte(parts[1])
	}

	lines := strings.Split(headerBytes, "\r\n")

	if len(lines) < 1 {
		return nil, fmt.Errorf("Empty Request")
	}

	req := NewRequest()
	requestLine := string(lines[0])
	requestLineParts := strings.SplitN(requestLine, " ", 3)

	if len(requestLineParts) < 3 {
		return nil, fmt.Errorf("Invalid Request Line %s\n", requestLine)
	}

	req.Method = HTTPMethod(requestLineParts[0])
	req.Path = fmt.Sprintf("%s %s", req.Method, requestLineParts[1])
	req.HTTPVersion = requestLineParts[2]

	if !req.Method.IsValid() {
		return nil, fmt.Errorf("Invalid Method: %s\n", req.Method)
	}

	// Parse Header
	for i, line := range lines {
		if i == 0 {
			continue
		}

		lineParts := strings.SplitN(line, ":", 2)
		if len(lineParts) == 2 {

			key := strings.TrimSpace(lineParts[0])
			value := strings.TrimSpace(lineParts[1])
			req.Headers[key] = value
		}
	}

	if contentLengthStr, ok := req.Headers["Content-Length"]; ok {

		contentLength, err := strconv.Atoi(contentLengthStr)
		if err != nil {
			return nil, fmt.Errorf("Invalid Content-Length: %s", contentLengthStr)
		}

		if contentLength > MaxBodySize {
			return nil, fmt.Errorf("Payload too large: %s > %s", contentLengthStr, string(MaxBodySize))
		}

		if contentLength > 0 {
			body := make([]byte, contentLength)

			alreadyRead := len(bodyStart)

			if alreadyRead > 0 {
				copy(body, bodyStart)
			}

			if alreadyRead < contentLength {
				_, err = io.ReadFull(conn, buf[alreadyRead:])
				if err != nil {
					return nil, fmt.Errorf("Error reading body")
				}
			}

			req.Body = body
		}

	}

	return req, nil
}
