package token

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/spec"

	"github.com/stretchr/testify/require"
)

func TestTokensVerify(t *testing.T) {
	tokens := NewTokens()
	token, err := tokens.Issue("run.1", "run.1", []string{"crw", "crw_git"})
	require.NoError(t, err)
	other, err := tokens.Issue("run2", "run2", []string{"crw"})
	require.NoError(t, err)

	cases := []struct {
		name   string
		token  string
		server string
		id     string
		err    error
	}{
		{name: "valid", token: token, server: "crw_git", id: "run.1"},
		{name: "not injected", token: other, server: "crw_git", err: spec.ErrNotFound},
		{name: "empty", err: spec.ErrUnauthorized},
		{name: "no separator", token: "abc", server: "crw", err: spec.ErrUnauthorized},
		{name: "unknown id", token: "ghost.secret", server: "crw", err: spec.ErrUnauthorized},
		{name: "forged secret", token: "run2.forged", server: "crw", err: spec.ErrUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id, err := tokens.Verify(tc.token, tc.server)
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.id, id)
		})
	}
}

func TestTokensReissueReplacesAndRevokeOwner(t *testing.T) {
	tokens := NewTokens()
	first, err := tokens.Issue("relay", "runner", []string{"crw"})
	require.NoError(t, err)
	second, err := tokens.Issue("relay", "runner", []string{"crw"})
	require.NoError(t, err)

	_, err = tokens.Verify(first, "crw")
	require.ErrorIs(t, err, spec.ErrUnauthorized)
	_, err = tokens.Verify(second, "crw")
	require.NoError(t, err)

	tokens.RevokeOwner("runner")
	_, err = tokens.Verify(second, "crw")
	require.ErrorIs(t, err, spec.ErrUnauthorized)
}

func TestTokensEnsure(t *testing.T) {
	tokens := NewTokens()
	first, err := tokens.Ensure("run1", "run1", []string{"crw"})
	require.NoError(t, err)
	second, err := tokens.Ensure("run1", "run1", []string{"crw_git"})
	require.NoError(t, err)

	require.Equal(t, first, second)
	for _, server := range []string{"crw", "crw_git"} {
		_, err = tokens.Verify(first, server)
		require.NoError(t, err)
	}
	_, err = tokens.Verify(first, "other")
	require.ErrorIs(t, err, spec.ErrNotFound)

	tokens.RevokeOwner("run1")
	revoked, err := tokens.Ensure("run1", "run1", []string{"crw"})
	require.NoError(t, err)
	require.NotEqual(t, first, revoked)
	_, err = tokens.Verify(first, "crw")
	require.ErrorIs(t, err, spec.ErrUnauthorized)
}

func TestTokensVerifyID(t *testing.T) {
	tokens := NewTokens()
	bare, err := tokens.Issue("run1", "run1", nil)
	require.NoError(t, err)
	other, err := tokens.Issue("run2", "run2", []string{"crw"})
	require.NoError(t, err)

	cases := []struct {
		name  string
		token string
		id    string
		err   error
	}{
		{name: "token without servers", token: bare, id: "run1"},
		{name: "token of another runner", token: other, id: "run1", err: spec.ErrUnauthorized},
		{name: "empty", id: "run1", err: spec.ErrUnauthorized},
		{name: "forged secret", token: "run1.forged", id: "run1", err: spec.ErrUnauthorized},
		{name: "unknown id", token: "ghost.secret", id: "ghost", err: spec.ErrUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tokens.VerifyID(tc.token, tc.id), tc.err)
		})
	}
}

var _ relay.RelayServers = (*relay.RelayBindings)(nil)
