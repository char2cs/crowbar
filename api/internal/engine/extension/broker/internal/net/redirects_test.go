package net

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestRedirectPolicy(t *testing.T) {
	hosts := []string{"a.test", "b.test"}
	tests := []struct {
		name string
		next string
		hops int
		err  error
	}{
		{name: "granted host", next: "https://b.test/x"},
		{name: "ungranted host", next: "https://c.test/x", err: fault.ErrInvalid},
		{name: "downgrade to http", next: "http://b.test/x", err: fault.ErrInvalid},
		{name: "hop limit", next: "https://b.test/x", hops: maxRedirects, err: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := &http.Request{URL: mustParse(t, tt.next), Header: http.Header{}}
			via := slices.Repeat([]*http.Request{{URL: mustParse(t, "https://a.test/")}}, max(tt.hops, 1))

			err := redirects{hosts: hosts}.follow(next, via)

			require.ErrorIs(t, err, tt.err)
		})
	}
}

func TestRedirectToAnotherHostDropsKeys(t *testing.T) {
	all := []string{"Accept", "Accept-Encoding", "Accept-Language", "Authorization", "Content-Type", "Cookie", "Range", "Referer", "User-Agent", "X-Api-Key"}
	harmless := []string{"Accept", "Accept-Encoding", "Accept-Language", "Content-Type", "Range", "User-Agent"}
	tests := []struct {
		name  string
		first string
		next  string
		want  []string
	}{
		{name: "same host", first: "https://a.test/x", next: "https://a.test/y", want: all},
		{name: "host case ignored", first: "https://a.test/x", next: "https://A.TEST/y", want: all},
		{name: "upgrade to https", first: "http://a.test/x", next: "https://a.test/y", want: all},
		{name: "another host", first: "https://a.test/x", next: "https://b.test/y", want: harmless},
		{name: "subdomain", first: "https://a.test/x", next: "https://x.a.test/y", want: harmless},
		{name: "another port", first: "https://a.test/x", next: "https://a.test:8443/y", want: harmless},
		{name: "downgrade to http", first: "https://a.test/x", next: "http://a.test/y", want: harmless},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := &http.Request{URL: mustParse(t, tt.next), Header: headersNamed(all)}
			via := []*http.Request{{URL: mustParse(t, tt.first)}}

			require.NoError(t, redirects{hosts: []string{fetch.AnyHost}}.follow(next, via))

			assert.ElementsMatch(t, tt.want, slices.Collect(maps.Keys(next.Header)))
		})
	}
}

func TestRedirectWithABody(t *testing.T) {
	tests := []struct {
		name  string
		first string
		next  string
		err   error
	}{
		{name: "same host", first: "https://a.test/x", next: "https://a.test/y"},
		{name: "upgrade to https", first: "http://a.test/x", next: "https://a.test/y"},
		{name: "another host", first: "https://a.test/x", next: "https://b.test/y", err: fault.ErrInvalid},
		{name: "another port", first: "https://a.test/x", next: "https://a.test:8443/y", err: fault.ErrInvalid},
		{name: "downgrade to http", first: "https://a.test/x", next: "http://a.test/y", err: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := &http.Request{URL: mustParse(t, tt.next), Header: http.Header{}, ContentLength: 1}
			via := []*http.Request{{URL: mustParse(t, tt.first)}}

			err := redirects{hosts: []string{fetch.AnyHost}}.follow(next, via)

			require.ErrorIs(t, err, tt.err)
		})
	}
}

func headersNamed(
	names []string,
) (
	header http.Header,
) {
	header = http.Header{}
	for _, name := range names {
		header.Set(name, "v")
	}
	return header
}

func mustParse(
	t *testing.T,
	raw string,
) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	require.NoError(t, err)
	return u
}
