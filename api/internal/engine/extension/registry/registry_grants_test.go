package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func TestGrantsAreTheRegistrys(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	require.NoError(t, e.registry.Grants().Check(ctx, gitID, capWrite))
	require.ErrorIs(t, e.registry.Grants().Check(ctx, gitID, capMCP), verdict.ErrDenied)
	require.NoError(t, e.registry.Grants().Revoke(ctx, "git:"+string(capWrite), registryDecision()))
	require.ErrorIs(t, e.registry.Grants().Check(ctx, gitID, capWrite), verdict.ErrDenied)
}

func TestHostsAreTheApprovedNetGrants(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	hosts, err := e.registry.Hosts(ctx, gitID)
	require.NoError(t, err)
	assert.Equal(t, []string{"avatars.githubusercontent.com"}, hosts)

	require.NoError(t, e.registry.Grants().Revoke(ctx, "git:net:avatars.githubusercontent.com", registryDecision()))
	hosts, err = e.registry.Hosts(ctx, gitID)
	require.NoError(t, err)
	assert.Empty(t, hosts)

	none, err := e.registry.Hosts(ctx, "other")
	require.NoError(t, err)
	assert.Empty(t, none)
}
