package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func revokeAll(
	t *testing.T,
	grants *grant.Approvals,
	ids []string,
) {
	t.Helper()
	for _, id := range ids {
		require.NoError(t, grants.Revoke(context.Background(), id, grant.Decision{Client: clientA, At: moment()}))
	}
}

func TestTurnOn(t *testing.T) {
	forge := grant.Use("crowbar:forge/hosting")
	tests := []struct {
		name      string
		revoke    []string
		providers []string
		want      map[grant.Capability]grant.State
	}{
		{
			name: "approves every listed grant",
			want: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved,
				grant.MCP:            grant.Approved,
				forge:                grant.NeedsApproval,
			},
		},
		{
			name:      "approves a use grant whose provider is installed",
			providers: []string{"crowbar:forge/hosting"},
			want: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved,
				grant.MCP:            grant.Approved,
				forge:                grant.Approved,
			},
		},
		{
			name:   "a revoked grant stays revoked",
			revoke: []string{"git:mcp"},
			want: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved,
				grant.MCP:            grant.Revoked,
				forge:                grant.NeedsApproval,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			ask := grant.Ask{Capabilities: []grant.Capability{grant.Process("git"), grant.MCP, forge}}
			require.NoError(t, grants.Register(context.Background(), gitID, ask))
			revokeAll(t, grants, tt.revoke)

			err := grants.TurnOn(context.Background(), grant.Turn{
				Extension: gitID,
				Decision:  grant.Decision{Client: clientB, At: later()},
				Providers: tt.providers,
			})

			require.NoError(t, err)
			require.Equal(t, tt.want, states(t, grants))
		})
	}
}

func TestTurnOnRecordsClientAndTime(t *testing.T) {
	grants, _ := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))

	require.NoError(t, grants.TurnOn(context.Background(), grant.Turn{
		Extension: gitID,
		Decision:  grant.Decision{Client: clientB, At: later()},
	}))

	item := grantOf(t, grants, grant.MCP)
	require.Equal(t, grant.BasisTurnOn, item.Basis)
	require.Equal(t, grant.Decision{Client: clientB, At: later()}, item.Decision)
}

func TestTurnOnUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	err := grants.TurnOn(context.Background(), grant.Turn{Extension: gitID})

	require.ErrorIs(t, err, grant.ErrUnknown)
}
