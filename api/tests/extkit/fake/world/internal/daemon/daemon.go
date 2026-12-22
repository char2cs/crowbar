package daemon

import "net/http"

type Daemon interface {
	Boot()
	Routes() http.Handler
	Shutdown()
}
