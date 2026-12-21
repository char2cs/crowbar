package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

type testBookListCase struct {
	name         string
	capabilities []grant.Capability
	want         []grant.Capability
}

func TestBookList(t *testing.T) {
	tests := []testBookListCase{
		{"each capability once, sorted", []grant.Capability{grant.MCP, grant.Secret, grant.MCP, grant.FSRead}, []grant.Capability{grant.FSRead, grant.MCP, grant.Secret}},
		{"already sorted", []grant.Capability{grant.FSRead, grant.MCP}, []grant.Capability{grant.FSRead, grant.MCP}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testBookListCase) run(
	t *testing.T,
) {
	grants, _ := newGrants()

	require.NoError(t, grants.Registering.Register(context.Background(), gitID, grant.Ask{Capabilities: tt.capabilities}))

	listed, err := grants.Checking.List(context.Background(), gitID)
	require.NoError(t, err)
	var got []grant.Capability
	for _, item := range listed {
		got = append(got, item.Capability)
	}
	require.Equal(t, tt.want, got)
}
