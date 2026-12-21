package client

import "net/http"

type failedTransport struct {
	err error
}

func (f failedTransport) RoundTrip(
	*http.Request,
) (
	*http.Response,
	error,
) {
	return nil, f.err
}
