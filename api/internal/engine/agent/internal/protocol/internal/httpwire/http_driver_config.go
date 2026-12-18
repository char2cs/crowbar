package httpwire

import (
	"net/http"
	"time"
)

type Config struct {
	BaseURL       string
	Requests      map[string]Request
	StreamPath    string
	Bearer        string
	Timeout       time.Duration
	MaxReconnects int
	Backoff       func(attempt int) time.Duration
	HTTP          *http.Client
}
