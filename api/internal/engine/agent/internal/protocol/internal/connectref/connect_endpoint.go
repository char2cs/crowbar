package connectref

import "net/http"

type ConnectEndpoint struct {
	URL       string
	Protocols []string
	Header    http.Header
}
