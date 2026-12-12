package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ toolset.Registry = (*registry.ToolServers)(nil)

type toolServersCase struct {
	name string
	changed
	enabled bool
	granted bool
	tools   int
}

func TestToolServersExtensions(t *testing.T) {
	tests := []toolServersCase{
		{name: "an enabled extension with every grant approved", enabled: true, granted: true, tools: 8},
		{name: "a grant revoked", changed: changed{revoked: true}, enabled: true, tools: 8},
		{name: "a disabled extension", changed: changed{disabled: true}, granted: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c toolServersCase) check(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	c.apply(ctx, t, e)

	servers, err := registry.NewToolServers(e.registry).Extensions(ctx)

	require.NoError(t, err)
	require.Len(t, servers, 1)
	assert.Equal(t, gitID.String(), servers[0].ID)
	assert.Equal(t, c.enabled, servers[0].Enabled)
	assert.Equal(t, c.granted, servers[0].Granted)
	assert.Len(t, servers[0].Tools, c.tools)
}

func TestToolServersCarryTheDefinitions(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	servers, err := registry.NewToolServers(e.registry).Extensions(ctx)

	require.NoError(t, err)
	assert.Equal(t, "branch_out", servers[0].Tools[0].Name)
	assert.JSONEq(t, baseSchema, string(servers[0].Tools[0].InputSchema))
}
