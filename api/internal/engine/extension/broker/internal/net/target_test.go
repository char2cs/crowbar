package net

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestResolve(t *testing.T) {
	hosts := []string{"avatars.githubusercontent.com"}
	tests := []struct {
		name string
		raw  string
		err  error
	}{
		{name: "granted host", raw: "https://avatars.githubusercontent.com/u/1?s=40"},
		{name: "host case ignored", raw: "https://AVATARS.githubusercontent.com/u/1"},
		{name: "explicit port", raw: "https://avatars.githubusercontent.com:8443/u/1"},
		{name: "plain http", raw: "http://avatars.githubusercontent.com/u/1", err: fault.ErrInvalid},
		{name: "wildcard parent", raw: "https://githubusercontent.com/", err: fault.ErrInvalid},
		{name: "subdomain", raw: "https://x.avatars.githubusercontent.com/", err: fault.ErrInvalid},
		{name: "suffix lookalike", raw: "https://avatars.githubusercontent.com.evil.test/", err: fault.ErrInvalid},
		{name: "userinfo", raw: "https://user@avatars.githubusercontent.com/", err: fault.ErrInvalid},
		{name: "no host", raw: "https:///path", err: fault.ErrInvalid},
		{name: "malformed", raw: "https://[::1", err: fault.ErrInvalid},
		{name: "empty", raw: "", err: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolve(tt.raw, hosts)

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.err == nil, got != nil)
		})
	}
}

func TestResolveAnyAddress(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		err  error
	}{
		{name: "https to an unlisted host", raw: "https://a.test/x"},
		{name: "http to an unlisted host", raw: "http://a.test/x"},
		{name: "http to an address with a port", raw: "http://127.0.0.1:8080/x"},
		{name: "other scheme", raw: "ftp://a.test/x", err: fault.ErrInvalid},
		{name: "userinfo", raw: "http://user@a.test/", err: fault.ErrInvalid},
		{name: "no host", raw: "http:///path", err: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolve(tt.raw, []string{fetch.AnyHost})

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.err == nil, got != nil)
		})
	}
}
