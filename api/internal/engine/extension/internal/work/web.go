package work

import "net/http"

type Web struct {
	Method  string
	URL     string
	Header  http.Header
	Body    []byte
	Hosts   []string
	Secrets []Secret
}
