package main

import "fmt"

type Handler interface {
	ServeHTTP(*Request) *Response
}

type HandlerFunc func(*Request) *Response

func (f HandlerFunc) ServeHTTP(req *Request) *Response {
	return f(req)
}

type Router struct {
	routes map[string]Handler
}

func NewRouter() *Router {
	return &Router{
		routes: make(map[string]Handler),
	}
}

func (r *Router) Handle(method HTTPMethod, path string, h Handler) {
	formatedPath := fmt.Sprintf("%s %s", method, path)
	r.routes[formatedPath] = h
}

func (r *Router) ServeHTTP(req *Request) *Response {
	if handler, ok := r.routes[req.Path]; ok {
		return handler.ServeHTTP(req)
	}

	return NotFound(req.HTTPVersion, req.Path)
}
