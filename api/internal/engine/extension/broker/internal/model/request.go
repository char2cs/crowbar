package model

import (
	"net/http"
	"time"
)

type Request struct {
	Method  string
	URL     string
	Header  http.Header
	Body    []byte
	Timeout time.Duration
	Hosts   []string
}

type Response struct {
	Status int
	Header http.Header
	Body   []byte
}
