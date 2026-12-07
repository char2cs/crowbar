package model

import "net/http"

type Response struct {
	Status int
	Header http.Header
	Body   []byte
}
