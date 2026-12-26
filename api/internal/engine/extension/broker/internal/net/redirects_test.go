package net

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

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
			next := &http.Request{URL: mustParse(t, tt.next)}
			via := make([]*http.Request, tt.hops)

			err := redirects{hosts: hosts}.follow(next, via)

			require.ErrorIs(t, err, tt.err)
		})
	}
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
