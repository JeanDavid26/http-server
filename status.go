package main

type StatusCode int

const (
	// 2xx Success
	StatusOK        StatusCode = 200
	StatusCreated   StatusCode = 201
	StatusNoContent StatusCode = 204

	// 3xx Redirection
	StatusMovedPermanently StatusCode = 301
	StatusFound            StatusCode = 302

	// 4xx Client Error
	StatusBadRequest       StatusCode = 400
	StatusUnauthorized     StatusCode = 401
	StatusForbidden        StatusCode = 403
	StatusNotFound         StatusCode = 404
	StatusMethodNotAllowed StatusCode = 405

	// 5xx Server Error
	StatusInternalServerError StatusCode = 500
	StatusNotImplemented      StatusCode = 501
	StatusBadGateway          StatusCode = 502
)

func (s StatusCode) String() string {
	return statusText[s]
}

var statusText = map[StatusCode]string{
	StatusOK:        "OK",
	StatusCreated:   "Created",
	StatusNoContent: "No Content",

	StatusMovedPermanently: "MovePermanently",
	StatusFound:            "Found",

	StatusBadRequest:       "Bad Request",
	StatusUnauthorized:     "Unauthorized",
	StatusForbidden:        "Forbidden",
	StatusNotFound:         "Not Found",
	StatusMethodNotAllowed: "Method Not Allowed",

	StatusInternalServerError: "Internal Server Error",
	StatusNotImplemented:      "Not Implemented",
	StatusBadGateway:          "Bad Gateway",
}
