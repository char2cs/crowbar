package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestRegister(t *testing.T) {
	grants, _ := newGrants()
	ask := gitAsk()
	ask.Capabilities = append(ask.Capabilities, grant.Process("git"), grant.Use("crowbar:forge/hosting"))

	require.NoError(t, grants.Register(context.Background(), gitID, ask))

	require.Equal(t, map[grant.Capability]grant.State{
		grant.Process("git"):               grant.NeedsApproval,
		grant.FSReadWrite:                  grant.NeedsApproval,
		grant.AgentsStart:                  grant.NeedsApproval,
		grant.MCP:                          grant.NeedsApproval,
		grant.Use("crowbar:forge/hosting"): grant.NeedsApproval,
	}, states(t, grants))
}

func TestRegisterBundled(t *testing.T) {
	grants, _ := newGrants()
	decision := grant.Decision{At: moment()}

	require.NoError(t, grants.RegisterBundled(context.Background(), gitID, gitAsk(), decision))

	for _, capability := range gitAsk().Capabilities {
		item := grantOf(t, grants, capability)
		require.Equal(t, grant.Approved, item.State)
		require.Equal(t, grant.BasisInstall, item.Basis)
		require.Equal(t, decision, item.Decision)
	}
}

func TestRemove(t *testing.T) {
	grants, store := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	require.NoError(t, grants.Register(context.Background(), workflowsID, gitAsk()))

	require.NoError(t, grants.Remove(context.Background(), gitID))

	require.NotContains(t, store.items, gitID)
	require.Contains(t, store.items, workflowsID)
}
