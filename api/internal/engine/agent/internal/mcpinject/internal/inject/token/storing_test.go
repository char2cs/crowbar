package token

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"

	"github.com/stretchr/testify/require"
)

func TestTokensVerify(t *testing.T) {
	tokens := NewStore()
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
		{name: "not injected", token: other, server: "crw_git", err: mcpspec.ErrNotFound},
		{name: "empty", err: mcpspec.ErrUnauthorized},
		{name: "no separator", token: "abc", server: "crw", err: mcpspec.ErrUnauthorized},
		{name: "unknown id", token: "ghost.secret", server: "crw", err: mcpspec.ErrUnauthorized},
		{name: "forged secret", token: "run2.forged", server: "crw", err: mcpspec.ErrUnauthorized},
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
	tokens := NewStore()
	first, err := tokens.Issue("relay", "runner", []string{"crw"})
	require.NoError(t, err)
	second, err := tokens.Issue("relay", "runner", []string{"crw"})
	require.NoError(t, err)

	_, err = tokens.Verify(first, "crw")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)
	_, err = tokens.Verify(second, "crw")
	require.NoError(t, err)

	tokens.RevokeOwner("runner")
	_, err = tokens.Verify(second, "crw")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)
}

func TestTokensEnsure(t *testing.T) {
	tokens := NewStore()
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
	require.ErrorIs(t, err, mcpspec.ErrNotFound)

	tokens.RevokeOwner("run1")
	revoked, err := tokens.Ensure("run1", "run1", []string{"crw"})
	require.NoError(t, err)
	require.NotEqual(t, first, revoked)
	_, err = tokens.Verify(first, "crw")
	require.ErrorIs(t, err, mcpspec.ErrUnauthorized)
}

func TestTokensVerifyID(t *testing.T) {
	tokens := NewStore()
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
		{name: "token of another runner", token: other, id: "run1", err: mcpspec.ErrUnauthorized},
		{name: "empty", id: "run1", err: mcpspec.ErrUnauthorized},
		{name: "forged secret", token: "run1.forged", id: "run1", err: mcpspec.ErrUnauthorized},
		{name: "unknown id", token: "ghost.secret", id: "ghost", err: mcpspec.ErrUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tokens.VerifyID(tc.token, tc.id), tc.err)
		})
	}
}

func TestTokensOfRetiredOwnersAreKeptOnlyForTheMostRecent(t *testing.T) {
	tokens := NewStore()
	minted := make([]string, 0, 500)
	for i := range 500 {
		id := fmt.Sprintf("run%d", i)
		token, err := tokens.Issue(id, id, []string{"crw"})
		require.NoError(t, err)
		tokens.Retire(id)
		tokens.Retire(id)
		minted = append(minted, token)
	}

	accepted := 0
	for _, token := range minted {
		if _, err := tokens.Verify(token, "crw"); err == nil {
			accepted++
		}
	}

	require.Equal(t, 64, accepted)
	_, err := tokens.Verify(minted[499], "crw")
	require.NoError(t, err, "a hook that arrives just after the runner ended is still its own")
}

func TestTokensOfALiveOwnerOutlastAnyNumberOfRetirements(t *testing.T) {
	tokens := NewStore()
	live, err := tokens.Issue("live", "live", []string{"crw"})
	require.NoError(t, err)
	for i := range 500 {
		tokens.Retire(fmt.Sprintf("run%d", i))
	}

	_, err = tokens.Verify(live, "crw")

	require.NoError(t, err)
}
