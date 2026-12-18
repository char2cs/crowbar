package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/mcp"
)

func TestRelayListsToolsAndSkipsFramesThatAreNotItsAnswer(t *testing.T) {
	r := testkit.NewRig(t, testkit.BasicScript)
	session := r.Client.Create("crw_git")

	names, err := r.Gateway.ListTools(t.Context(), session, "crw_git")

	require.NoError(t, err)
	require.Equal(t, []string{"get_review_scope", "set_chat_title"}, names)
}

func TestRelayFailuresSurfaceAsErrMCPFailure(t *testing.T) {
	tests := []struct {
		name    string
		failing []string
	}{
		{name: "initialize refused", failing: []string{testkit.MethodInitialize}},
		{name: "tools list refused", failing: []string{testkit.MethodToolsList}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.NewRig(t, testkit.BasicScript)
			r.Relays.Failing = tc.failing
			session := r.Client.Create("crw_git")

			_, err := r.Gateway.ListTools(t.Context(), session, "crw_git")

			require.ErrorIs(t, err, mcp.ErrMCPFailure)
		})
	}
}
