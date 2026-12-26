package net

import (
	"net/http"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const maxRedirects = 10

type redirects struct {
	hosts []string
}

func (r redirects) follow(
	next *http.Request,
	via []*http.Request,
) (
	err error,
) {
	if len(via) >= maxRedirects {
		return fault.Invalid{Reason: "too many redirects"}
	}
	return check(next.URL, r.hosts)
}
