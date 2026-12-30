package net

import (
	"net/url"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	secureScheme = "https"
	plainScheme  = "http"
)

func resolve(
	raw string,
	hosts []string,
) (
	target *url.URL,
	err error,
) {
	target, err = url.Parse(raw)
	if err != nil {
		return nil, fault.Invalid{Reason: "malformed url"}
	}
	if err = check(target, hosts); err != nil {
		return nil, err
	}
	return target, nil
}

func check(
	target *url.URL,
	hosts []string,
) (
	err error,
) {
	if err = checkScheme(target.Scheme, hosts); err != nil {
		return err
	}
	if target.User != nil {
		return fault.Invalid{Reason: "credentials in url are not allowed"}
	}
	if !granted(target.Hostname(), hosts) {
		return fault.Invalid{Reason: "host is not granted"}
	}
	return nil
}

func checkScheme(
	scheme string,
	hosts []string,
) (
	err error,
) {
	if scheme == secureScheme {
		return nil
	}
	if !slices.Contains(hosts, fetch.AnyHost) {
		return fault.Invalid{Reason: "only https is allowed"}
	}
	if scheme != plainScheme {
		return fault.Invalid{Reason: "only http and https are allowed"}
	}
	return nil
}

func granted(
	host string,
	hosts []string,
) (
	ok bool,
) {
	if host == "" {
		return false
	}
	if slices.Contains(hosts, fetch.AnyHost) {
		return true
	}
	return slices.ContainsFunc(hosts, func(candidate string) bool {
		return strings.EqualFold(candidate, host)
	})
}
