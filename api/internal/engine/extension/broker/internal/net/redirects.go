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
	if err = check(next.URL, r.hosts); err != nil {
		return err
	}
	if leavesKeysBehind(via[0].URL, next.URL) {
		return leaveKeys(next)
	}
	return nil
}

func leaveKeys(
	next *http.Request,
) (
	err error,
) {
	if next.ContentLength != 0 {
		return fault.Invalid{Reason: "a redirect to another host would take the request body, which may hold a key, along"}
	}
	maps.DeleteFunc(next.Header, mayHoldKey)
	return nil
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
	return !NeverCarriesKey(name)
}

func NeverCarriesKey(
	name string,
) bool {
	return slices.Contains(headersThatNeverAuthenticate(), name)
}

func headersThatNeverAuthenticate() []string {
	return []string{
		"Accept",
		"Accept-Encoding",
		"Accept-Language",
		"Content-Type",
		"Range",
		"User-Agent",
	}
}
