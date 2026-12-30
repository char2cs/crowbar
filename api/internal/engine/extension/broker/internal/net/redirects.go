package net

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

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
	if leavesKeysBehind(via[0].URL, next.URL) {
		maps.DeleteFunc(next.Header, mayHoldKey)
	}
	return check(next.URL, r.hosts)
}

func leavesKeysBehind(
	first *url.URL,
	next *url.URL,
) bool {
	anotherHost := !strings.EqualFold(first.Host, next.Host)
	downgraded := first.Scheme == secureScheme && next.Scheme != secureScheme
	return anotherHost || downgraded
}

func mayHoldKey(
	name string,
	_ []string,
) bool {
	return !slices.Contains([]string{"Accept", "Accept-Encoding", "Accept-Language", "Content-Type", "Range", "User-Agent"}, name)
}
