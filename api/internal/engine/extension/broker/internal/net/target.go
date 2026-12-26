package net

import (
	"net/url"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const secureScheme = "https"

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
	if target.Scheme != secureScheme {
		return fault.Invalid{Reason: "only https is allowed"}
	}
	if target.User != nil {
		return fault.Invalid{Reason: "credentials in url are not allowed"}
	}
	if !granted(target.Hostname(), hosts) {
		return fault.Invalid{Reason: "host is not granted"}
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
	return slices.ContainsFunc(hosts, func(candidate string) bool {
		return strings.EqualFold(candidate, host)
	})
}
