package net

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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
		{name: "plain http", raw: "http://avatars.githubusercontent.com/u/1", err: model.ErrInvalid},
		{name: "wildcard parent", raw: "https://githubusercontent.com/", err: model.ErrInvalid},
		{name: "subdomain", raw: "https://x.avatars.githubusercontent.com/", err: model.ErrInvalid},
		{name: "suffix lookalike", raw: "https://avatars.githubusercontent.com.evil.test/", err: model.ErrInvalid},
		{name: "userinfo", raw: "https://user@avatars.githubusercontent.com/", err: model.ErrInvalid},
		{name: "no host", raw: "https:///path", err: model.ErrInvalid},
		{name: "malformed", raw: "https://[::1", err: model.ErrInvalid},
		{name: "empty", raw: "", err: model.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolve(tt.raw, hosts)

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.err == nil, got != nil)
		})
	}
}
