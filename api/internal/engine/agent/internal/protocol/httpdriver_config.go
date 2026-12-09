package protocol

import (
	"net/http"
	"time"
)

type HTTPDriverConfig struct {
	BaseURL       string
	Requests      map[string]HTTPDriverRequest
	StreamPath    string
	Bearer        string
	Timeout       time.Duration
	MaxReconnects int
	Backoff       func(attempt int) time.Duration
	HTTP          *http.Client
}
