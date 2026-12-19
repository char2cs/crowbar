package connectref

import "net/http"

type Target struct {
	URL       string
	Protocols []string
	Header    http.Header
}
