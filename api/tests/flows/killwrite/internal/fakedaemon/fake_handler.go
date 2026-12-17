package fakedaemon

import "net/http"

type fakeHandler func(
	http.ResponseWriter,
	*http.Request,
) error
