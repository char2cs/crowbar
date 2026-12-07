package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestApproveAndRevoke(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
	approve := grant.Decision{Client: clientA, At: moment()}
	revoke := grant.Decision{Client: clientB, At: later()}

	require.NoError(t, grants.Approve(ctx, "git:process:git", approve))
	require.NoError(t, grants.Check(ctx, gitID, grant.Process("git")))

	require.NoError(t, grants.Revoke(ctx, "git:process:git", revoke))
	require.Error(t, grants.Check(ctx, gitID, grant.Process("git")))

	require.NoError(t, grants.Approve(ctx, "git:process:git", approve))
	require.NoError(t, grants.Check(ctx, gitID, grant.Process("git")))

	item := grantOf(t, grants, grant.Process("git"))
	require.Equal(t, grant.BasisApprove, item.Basis)
	require.Equal(t, approve, item.Decision)
}

func TestRevokeRecordsClientAndTime(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.RegisterBundled(ctx, gitID, gitAsk(), grant.Decision{At: moment()}))
	revoke := grant.Decision{Client: clientB, At: later()}

	require.NoError(t, grants.Revoke(ctx, "git:mcp", revoke))

	item := grantOf(t, grants, grant.MCP)
	require.Equal(t, grant.Revoked, item.State)
	require.Equal(t, revoke, item.Decision)
}

func TestDecideRefusals(t *testing.T) {
	tests := []struct {
		name string
		id   string
	}{
		{name: "malformed id", id: "nothing"},
		{name: "empty capability", id: "git:"},
		{name: "invalid extension id", id: "Git!:mcp"},
		{name: "unknown extension", id: "other:mcp"},
		{name: "capability not listed", id: "git:net:example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			grants, store := newGrants()
			require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
			before := len(store.items[gitID].Grants)

			require.ErrorIs(t, grants.Approve(ctx, tt.id, grant.Decision{}), grant.ErrUnknown)
			require.ErrorIs(t, grants.Revoke(ctx, tt.id, grant.Decision{}), grant.ErrUnknown)
			require.Len(t, store.items[gitID].Grants, before)
		})
	}
}
