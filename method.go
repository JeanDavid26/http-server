package main

import "fmt"

type HTTPMethod string

const (
	MethodGet     HTTPMethod = "GET"
	MethodPost    HTTPMethod = "POST"
	MethodPut     HTTPMethod = "PUT"
	MethodDelete  HTTPMethod = "DELETE"
	MethodPatch   HTTPMethod = "PATCH"
	MethodHead    HTTPMethod = "HEAD"
	MethodOptions HTTPMethod = "OPTIONS"
)

func (m HTTPMethod) IsValid() bool {
	switch m {
	case MethodGet, MethodPost, MethodPut, MethodDelete,
		MethodPatch, MethodHead, MethodOptions:
		return true
	default:
		return false
	}
}

func ParseMethod(s string) (HTTPMethod, error) {
	method := HTTPMethod(s)
	if !method.IsValid() {
		return "", fmt.Errorf("invalid HTTP method: %s", s)
	}
	return method, nil
}
