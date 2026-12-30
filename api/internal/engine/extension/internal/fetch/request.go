package fetch

import (
	"net/http"
	"time"
)

const AnyHost = "*"

type Request struct {
	Method  string
	URL     string
	Header  http.Header
	Body    []byte
	Timeout time.Duration
	Hosts   []string
}
