package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestBookListsEachCapabilityOnceSorted(t *testing.T) {
	grants, _ := newGrants()
	ask := grant.Ask{Capabilities: []grant.Capability{grant.MCP, grant.Secret, grant.MCP, grant.FSRead}}

	require.NoError(t, grants.Register(context.Background(), gitID, ask))

	listed, err := grants.List(context.Background(), gitID)
	require.NoError(t, err)
	var got []grant.Capability
	for _, item := range listed {
		got = append(got, item.Capability)
	}
	require.Equal(t, []grant.Capability{grant.FSRead, grant.MCP, grant.Secret}, got)
}
