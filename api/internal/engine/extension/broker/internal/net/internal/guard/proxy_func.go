package guard

import (
	"net/http"
	"net/url"
)

type proxyFunc func(request *http.Request) (*url.URL, error)
