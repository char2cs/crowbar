package wire

import "net/http"

type FakeHandler func(
	http.ResponseWriter,
	*http.Request,
) error
